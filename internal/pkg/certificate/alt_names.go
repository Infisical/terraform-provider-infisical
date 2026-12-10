package certificate

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

func ParseAltNames(ctx context.Context, altNames interface{}) types.List {
	if altNames == nil {
		return types.ListNull(types.StringType)
	}

	var altNamesStrings []string

	switch v := altNames.(type) {
	case []interface{}:
		for _, item := range v {
			switch itemVal := item.(type) {
			case string:
				altNamesStrings = append(altNamesStrings, itemVal)
			case map[string]interface{}:
				if value, ok := itemVal["value"].(string); ok {
					altNamesStrings = append(altNamesStrings, value)
				}
			}
		}
	case []string:
		altNamesStrings = v
	case string:
		if strings.Contains(v, ",") {
			for _, part := range strings.Split(v, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					altNamesStrings = append(altNamesStrings, trimmed)
				}
			}
		} else if v != "" {
			altNamesStrings = []string{v}
		}
	}

	if len(altNamesStrings) == 0 {
		return types.ListNull(types.StringType)
	}

	altNamesList, diags := types.ListValueFrom(ctx, types.StringType, altNamesStrings)
	if diags.HasError() {
		tflog.Warn(ctx, "Failed to parse alt names list", map[string]interface{}{
			"error": diags.Errors(),
		})
		return types.ListNull(types.StringType)
	}
	return altNamesList
}
