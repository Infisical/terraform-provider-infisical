package resource

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func newTestSecretRotationResource(t *testing.T, constructor func() resource.Resource, handler http.Handler) (*SecretRotationBaseResource, schema.Schema) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	r, ok := constructor().(*SecretRotationBaseResource)
	if !ok {
		t.Fatal("expected a *SecretRotationBaseResource")
	}
	r.client = &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}

	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return r, resp.Schema
}

// The base resource's Read and Delete serve every rotation, so check them with more than one variant.
func TestSecretRotationReadAndDeleteOfMissingRotation(t *testing.T) {
	ctx := context.Background()
	constructors := map[string]func() resource.Resource{
		"datadog_api_key": NewSecretRotationDatadogApiKeyResource,
		"litellm_api_key": NewSecretRotationLiteLLMApiKeyResource,
	}

	for name, constructor := range constructors {
		t.Run(name, func(t *testing.T) {
			requests := 0
			r, s := newTestSecretRotationResource(t, constructor, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"Secret rotation not found"}`))
			}))

			stateWithID := func(id string) tfsdk.State {
				state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
				if diags := state.SetAttribute(ctx, path.Root("id"), id); diags.HasError() {
					t.Fatal(diags)
				}
				return state
			}

			readResp := resource.ReadResponse{State: stateWithID("")}
			r.Read(ctx, resource.ReadRequest{State: stateWithID("")}, &readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatal(readResp.Diagnostics)
			}
			if !readResp.State.Raw.IsNull() {
				t.Error("expected a read without an ID to remove the resource from state")
			}
			if requests != 0 {
				t.Errorf("expected a read without an ID to make no request, made %d", requests)
			}

			readResp = resource.ReadResponse{State: stateWithID("missing")}
			r.Read(ctx, resource.ReadRequest{State: stateWithID("missing")}, &readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatal(readResp.Diagnostics)
			}
			if !readResp.State.Raw.IsNull() {
				t.Error("expected a 404 on read to remove the resource from state")
			}

			deleteResp := resource.DeleteResponse{State: stateWithID("missing")}
			r.Delete(ctx, resource.DeleteRequest{State: stateWithID("missing")}, &deleteResp)
			if deleteResp.Diagnostics.HasError() {
				t.Errorf("expected a 404 on delete to count as deleted, got %v", deleteResp.Diagnostics)
			}
		})
	}
}
