package resources

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/prefecthq/terraform-provider-prefect/internal/api"
	"github.com/prefecthq/terraform-provider-prefect/internal/provider/customtypes"
)

type fakeTeamAccessClient struct {
	api.PrefectClient
	api.TeamAccessClient

	upsertErr  error
	readCalled bool
	readResp   *api.TeamAccess
}

//nolint:ireturn // required by api.PrefectClient
func (f *fakeTeamAccessClient) TeamAccess(_ uuid.UUID, _ uuid.UUID) (api.TeamAccessClient, error) {
	return f, nil
}

func (f *fakeTeamAccessClient) Upsert(_ context.Context, _ string, _ uuid.UUID) error {
	return f.upsertErr
}

func (f *fakeTeamAccessClient) Read(_ context.Context, _, _, _ uuid.UUID) (*api.TeamAccess, error) {
	f.readCalled = true

	return f.readResp, nil
}

func newTeamAccessUpdateTest(t *testing.T, client *fakeTeamAccessClient) (*TeamAccessResource, tfsdk.Plan, tfsdk.State) {
	t.Helper()

	r := &TeamAccessResource{client: client}

	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), "schema: %v", schemaResp.Diagnostics)

	model := TeamAccessResourceModel{
		ID:            customtypes.NewUUIDNull(),
		TeamID:        customtypes.NewUUIDValue(uuid.New()),
		MemberID:      customtypes.NewUUIDValue(uuid.New()),
		MemberActorID: customtypes.NewUUIDValue(uuid.New()),
		MemberType:    types.StringValue("user"),
		AccountID:     customtypes.NewUUIDNull(),
	}

	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	diags := plan.Set(context.Background(), &model)
	require.False(t, diags.HasError(), "plan: %v", diags)

	state := tfsdk.State{Schema: schemaResp.Schema}

	return r, plan, state
}

func TestTeamAccessUpdateUpsertErrorReturnsBeforeRead(t *testing.T) {
	t.Parallel()

	client := &fakeTeamAccessClient{
		upsertErr: errors.New("upsert failed"),
		readResp: &api.TeamAccess{
			BaseModel:     api.BaseModel{ID: uuid.New()},
			TeamID:        uuid.New(),
			MemberID:      uuid.New(),
			MemberActorID: uuid.New(),
			MemberType:    "user",
		},
	}
	r, plan, state := newTeamAccessUpdateTest(t, client)

	resp := &resource.UpdateResponse{State: state}
	r.Update(context.Background(), resource.UpdateRequest{Plan: plan}, resp)

	assert.True(t, resp.Diagnostics.HasError())
	assert.False(t, client.readCalled, "expected Update to return before calling Read on Upsert error")
	assert.True(t, resp.State.Raw.IsNull(), "expected state not to be overwritten on Upsert error")
}

func TestTeamAccessUpdateSuccess(t *testing.T) {
	t.Parallel()

	teamID := uuid.New()
	memberID := uuid.New()
	memberActorID := uuid.New()
	client := &fakeTeamAccessClient{
		readResp: &api.TeamAccess{
			BaseModel:     api.BaseModel{ID: uuid.New()},
			TeamID:        teamID,
			MemberID:      memberID,
			MemberActorID: memberActorID,
			MemberType:    "user",
		},
	}
	r, plan, state := newTeamAccessUpdateTest(t, client)

	resp := &resource.UpdateResponse{State: state}
	r.Update(context.Background(), resource.UpdateRequest{Plan: plan}, resp)

	require.False(t, resp.Diagnostics.HasError(), "diags: %v", resp.Diagnostics)
	assert.True(t, client.readCalled)
	assert.False(t, resp.State.Raw.IsNull())
}

type fakeWorkPoolAccessClient struct {
	api.PrefectClient
	api.WorkPoolAccessClient

	setErr error
}

//nolint:ireturn // required by api.PrefectClient
func (f *fakeWorkPoolAccessClient) WorkPoolAccess(_ uuid.UUID, _ uuid.UUID) (api.WorkPoolAccessClient, error) {
	return f, nil
}

func (f *fakeWorkPoolAccessClient) Set(_ context.Context, _ string, _ api.WorkPoolAccessSet) error {
	return f.setErr
}

func TestWorkPoolAccessCreateSetErrorReturnsBeforeSettingState(t *testing.T) {
	t.Parallel()

	r := &WorkPoolAccessResource{client: &fakeWorkPoolAccessClient{setErr: errors.New("set failed")}}

	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), "schema: %v", schemaResp.Diagnostics)

	model := WorkPoolAccessResourceModel{
		AccountID:      customtypes.NewUUIDNull(),
		WorkspaceID:    customtypes.NewUUIDNull(),
		WorkPoolName:   types.StringValue("my-pool"),
		ManageActorIDs: types.ListNull(types.StringType),
		RunActorIDs:    types.ListNull(types.StringType),
		ViewActorIDs:   types.ListNull(types.StringType),
		ManageTeamIDs:  types.ListNull(types.StringType),
		RunTeamIDs:     types.ListNull(types.StringType),
		ViewTeamIDs:    types.ListNull(types.StringType),
	}

	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	diags := plan.Set(context.Background(), &model)
	require.False(t, diags.HasError(), "plan: %v", diags)

	resp := &resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(context.Background(), resource.CreateRequest{Plan: plan}, resp)

	assert.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull(), "expected state not to be set on Create error")
}

type fakeAccountMembershipsClient struct {
	api.PrefectClient
	api.AccountMembershipsClient

	deleteErr error
}

//nolint:ireturn // required by api.PrefectClient
func (f *fakeAccountMembershipsClient) AccountMemberships(_ uuid.UUID) (api.AccountMembershipsClient, error) {
	return f, nil
}

func (f *fakeAccountMembershipsClient) Delete(_ context.Context, _ uuid.UUID) error {
	return f.deleteErr
}

func TestAccountMemberDeleteErrorReturnsBeforeSettingState(t *testing.T) {
	t.Parallel()

	r := &AccountMemberResource{client: &fakeAccountMembershipsClient{deleteErr: errors.New("delete failed")}}

	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), "schema: %v", schemaResp.Diagnostics)

	model := AccountMemberResourceModel{
		ID:              customtypes.NewUUIDValue(uuid.New()),
		ActorID:         customtypes.NewUUIDValue(uuid.New()),
		UserID:          customtypes.NewUUIDValue(uuid.New()),
		FirstName:       types.StringValue("Jane"),
		LastName:        types.StringValue("Doe"),
		Handle:          types.StringValue("janedoe"),
		Email:           types.StringValue("jane@example.com"),
		AccountRoleID:   customtypes.NewUUIDValue(uuid.New()),
		AccountRoleName: types.StringValue("Admin"),
		AccountID:       customtypes.NewUUIDNull(),
	}

	reqState := tfsdk.State{Schema: schemaResp.Schema}
	diags := reqState.Set(context.Background(), &model)
	require.False(t, diags.HasError(), "state: %v", diags)

	resp := &resource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Delete(context.Background(), resource.DeleteRequest{State: reqState}, resp)

	assert.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull(), "expected state not to be written on Delete error")
}
