package pkg

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

// CaseInsensitiveEqualityModifier keeps the state value when the config differs from it only in case.
type CaseInsensitiveEqualityModifier struct{}

func (m CaseInsensitiveEqualityModifier) Description(_ context.Context) string {
	return "Keeps the prior value when the configured value differs from it only in case."
}

func (m CaseInsensitiveEqualityModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m CaseInsensitiveEqualityModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if strings.EqualFold(req.ConfigValue.ValueString(), req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}
