package resources

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An in-place update leaves the computed account_id unknown in the proposed plan.
// The plan modifiers must restore it from state without requiring replacement.
func TestWorkspaceRoleAccountIDDoesNotForceReplacementOnUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var schemaResp resource.SchemaResponse
	NewWorkspaceRoleResource().Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	attribute, ok := schemaResp.Schema.Attributes["account_id"].(schema.StringAttribute)
	require.True(t, ok, "account_id should be a string attribute")

	// The modifiers only check whether the whole state and plan are null.
	raw := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, map[string]tftypes.Value{})
	accountID := types.StringValue(uuid.NewString())

	req := planmodifier.StringRequest{
		State:       tfsdk.State{Raw: raw},
		Plan:        tfsdk.Plan{Raw: raw},
		StateValue:  accountID,
		PlanValue:   types.StringUnknown(),
		ConfigValue: types.StringNull(),
	}

	requiresReplace := false

	// Apply the modifiers in order, as the framework does.
	for _, modifier := range attribute.PlanModifiers {
		resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
		modifier.PlanModifyString(ctx, req, resp)
		require.False(t, resp.Diagnostics.HasError(), "diags: %v", resp.Diagnostics)

		req.PlanValue = resp.PlanValue
		requiresReplace = requiresReplace || resp.RequiresReplace
	}

	assert.Equal(t, accountID, req.PlanValue)
	assert.False(t, requiresReplace)
}
