package terraform

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Note: types.Bool.ValueBoolPointer() cannot be used for this, because it
// returns a pointer to false (not nil) for unknown values.
func BoolPtrIfKnown(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	value := v.ValueBool()
	return &value
}
