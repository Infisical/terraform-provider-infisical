package certificate

import (
	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	MetadataAttrTypes = map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
	MetadataElementType = types.ObjectType{AttrTypes: MetadataAttrTypes}
)

func MetadataToSet(metadata []infisical.MetaEntry) types.Set {
	elements := make([]attr.Value, 0, len(metadata))
	seen := make(map[infisical.MetaEntry]bool, len(metadata))
	for _, entry := range metadata {
		if seen[entry] {
			continue
		}
		seen[entry] = true
		elements = append(elements, types.ObjectValueMust(MetadataAttrTypes, map[string]attr.Value{
			"key":   types.StringValue(entry.Key),
			"value": types.StringValue(entry.Value),
		}))
	}
	return types.SetValueMust(MetadataElementType, elements)
}
