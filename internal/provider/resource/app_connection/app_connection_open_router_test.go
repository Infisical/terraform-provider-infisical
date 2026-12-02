package resource

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func openRouterConnectionModel(t *testing.T, method string, apiKey types.String) AppConnectionBaseResourceModel {
	t.Helper()
	credentials, diags := types.ObjectValue(map[string]attr.Type{"api_key": types.StringType}, map[string]attr.Value{"api_key": apiKey})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return AppConnectionBaseResourceModel{Method: types.StringValue(method), Credentials: credentials}
}

func TestOpenRouterConnectionCredentialsPayload(t *testing.T) {
	ctx := context.Background()
	r, ok := NewAppConnectionOpenRouterResource().(*AppConnectionBaseResource)
	if !ok {
		t.Fatal("expected a *AppConnectionBaseResource")
	}

	payload, diags := r.ReadCredentialsForCreateFromPlan(ctx, openRouterConnectionModel(t, "api-key", types.StringValue("sk-or-v1-management")))
	if diags.HasError() {
		t.Fatal(diags)
	}
	if want := map[string]any{"apiKey": "sk-or-v1-management"}; !reflect.DeepEqual(payload, want) {
		t.Errorf("create payload = %v, want %v", payload, want)
	}

	// An unknown key in the plan falls back to the one in state.
	state := openRouterConnectionModel(t, "api-key", types.StringValue("sk-or-v1-from-state"))
	payload, diags = r.ReadCredentialsForUpdateFromPlan(ctx, openRouterConnectionModel(t, "api-key", types.StringUnknown()), state)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if want := map[string]any{"apiKey": "sk-or-v1-from-state"}; !reflect.DeepEqual(payload, want) {
		t.Errorf("update payload with an unknown key = %v, want %v", payload, want)
	}

	if _, diags := r.ReadCredentialsForCreateFromPlan(ctx, openRouterConnectionModel(t, "oauth", types.StringValue("sk-or-v1-management"))); !diags.HasError() {
		t.Error("expected an error for a method other than api-key")
	}
}
