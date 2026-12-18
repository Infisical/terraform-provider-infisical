package resource

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type privilegeReadTransport func(*http.Request) (*http.Response, error)

func (transport privilegeReadTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestProjectIdentitySpecificPrivilegeReadHTTPError(t *testing.T) {
	ctx := context.Background()
	for _, version := range []struct {
		name       string
		requestURI string
		permission *projectIdentitySpecificPrivilegeResourceResourcePermissions
	}{
		{
			name:       "V1",
			requestURI: "/api/v1/additional-privilege/identity/my-privilege?projectSlug=my-project&identityId=identity-1",
			permission: &projectIdentitySpecificPrivilegeResourceResourcePermissions{
				Actions: types.ListNull(types.StringType),
				Subject: types.StringValue("secrets"),
			},
		},
		{
			name:       "V2",
			requestURI: "/api/v2/identity-project-additional-privilege/privilege-1",
		},
	} {
		for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
			t.Run(fmt.Sprintf("%s/%d", version.name, status), func(t *testing.T) {
				transport := privilegeReadTransport(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodGet || req.URL.RequestURI() != version.requestURI {
						t.Errorf("unexpected request: %s %s", req.Method, req.URL.RequestURI())
					}
					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Content-Type": {"application/json"}},
						Body: io.NopCloser(strings.NewReader(fmt.Sprintf(
							`{"statusCode":%d,"message":%q}`, status, http.StatusText(status),
						))),
					}, nil
				})
				r := &projectIdentitySpecificPrivilegeResourceResource{client: &infisical.Client{
					Config: infisical.Config{
						IsMachineIdentityAuth: true,
						HttpClient:            resty.New().SetBaseURL("https://infisical.test").SetTransport(transport),
					},
				}}
				var schemaResp resource.SchemaResponse
				r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
				state := tfsdk.State{Schema: schemaResp.Schema}
				diags := state.Set(ctx, &projectIdentitySpecificPrivilegeResourceResourceModel{
					ID:          types.StringValue("privilege-1"),
					Slug:        types.StringValue("my-privilege"),
					ProjectSlug: types.StringValue("my-project"),
					IdentityID:  types.StringValue("identity-1"),
					Permission:  version.permission,
				})
				if diags.HasError() {
					t.Fatal(diags)
				}

				resp := resource.ReadResponse{State: state}
				r.Read(ctx, resource.ReadRequest{State: state}, &resp)
				if status == http.StatusNotFound {
					if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
						t.Fatalf("404 should remove state without an error, got null=%t and diagnostics %v",
							resp.State.Raw.IsNull(), resp.Diagnostics)
					}
					return
				}

				if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(state.Raw) {
					t.Fatalf("403 should preserve state and report an error, got unchanged=%t and diagnostics %v",
						resp.State.Raw.Equal(state.Raw), resp.Diagnostics)
				}
			})
		}
	}
}
