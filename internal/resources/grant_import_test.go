package resources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func apiGrant(grant, scope string, deploymentID int, customRoleID string) map[string]any {
	return map[string]any{"grant": grant, "deploymentScope": scope, "deploymentId": deploymentID, "customRoleId": customRoleID}
}

// newGrantServer mocks an API with user 42, service user "su-1" and agent token
// 5, all holding the given grants. An operation named in failOp returns a
// GraphQL error.
func newGrantServer(t *testing.T, grants map[string]any, failOp string) *client.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			OperationName string `json:"operationName"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if body.OperationName == failOp {
			_ = json.NewEncoder(w).Encode(map[string]any{"errors": []any{map[string]any{"message": "boom"}}})
			return
		}

		with := func(extra map[string]any) map[string]any {
			for k, v := range grants {
				extra[k] = v
			}
			return extra
		}
		serviceUser := with(map[string]any{
			"__typename":  "ServiceUserWithScopedPermissionGrants",
			"id":          "su-1",
			"serviceUser": map[string]any{"id": "su-1", "name": "bot"},
		})
		var data map[string]any
		switch body.OperationName {
		case "ListUsers":
			data = map[string]any{"usersOrError": map[string]any{
				"__typename": "DagsterCloudUsersWithScopedPermissionGrants",
				"users":      []any{with(map[string]any{"user": map[string]any{"userId": 42, "email": "alice@example.com"}})},
			}}
		case "GetServiceUser", "GetServiceUserGrants":
			data = map[string]any{"serviceUser": serviceUser}
		case "ListAgentTokens":
			data = map[string]any{"agentTokensOrError": map[string]any{
				"__typename": "DagsterCloudAgentTokens",
				"tokens":     []any{map[string]any{"id": 5, "description": "agent"}},
			}}
		case "GetAgentTokenGrants":
			data = map[string]any{"agentTokenOrError": map[string]any{
				"__typename": "DagsterCloudAgentToken", "id": 5, "permissions": grants,
			}}
		case "ListDeployments":
			data = map[string]any{"deployments": []any{
				map[string]any{"deploymentId": 1, "deploymentName": "prod"},
				map[string]any{"deploymentId": 2, "deploymentName": "data-eng"},
			}}
		default:
			t.Errorf("unexpected operation: %s", body.OperationName)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(srv.Close)
	return client.New("acc-org", "acc-token", srv.URL)
}

func importWithGrants(r resource.ResourceWithImportState, id string) *resource.ImportStateResponse {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	sch := schemaResp.Schema
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(ctx), nil)},
	}
	r.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return resp
}

// allGrants covers every scope, a custom role, and deployments listed out of
// alphabetical order.
func allGrants() map[string]any {
	return map[string]any{
		"organizationPermissionGrant":         apiGrant("ADMIN", "ORGANIZATION", 0, ""),
		"allBranchDeploymentsPermissionGrant": apiGrant("CUSTOM", "ALL_BRANCH_DEPLOYMENTS", 0, "role-1"),
		"perBaseBranchDeploymentsPermissionGrants": []any{
			apiGrant("LAUNCHER", "ALL_BRANCH_DEPLOYMENTS", 1, ""),
		},
		"deploymentPermissionGrants": []any{
			apiGrant("CUSTOM", "DEPLOYMENT", 1, "role-9"),
			apiGrant("EDITOR", "DEPLOYMENT", 2, ""),
		},
	}
}

var (
	wantOrg       = []orgGrantModel{{Grant: types.StringValue("ADMIN")}}
	wantAllBranch = []orgGrantModel{{CustomRoleID: types.StringValue("role-1")}}
	wantDep       = []deploymentGrantModel{
		{Deployment: types.StringValue("data-eng"), Grant: types.StringValue("EDITOR")},
		{Deployment: types.StringValue("prod"), CustomRoleID: types.StringValue("role-9")},
	}
	wantBranch = []branchDeploymentsGrantModel{{ParentDeployment: types.StringValue("prod"), Grant: types.StringValue("LAUNCHER")}}
)

func checkGrants(t *testing.T, org, allBranch []orgGrantModel, dep []deploymentGrantModel, branch []branchDeploymentsGrantModel) {
	t.Helper()
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"organization_grant", org, wantOrg},
		{"all_branch_deployments_grant", allBranch, wantAllBranch},
		{"deployment_grant", dep, wantDep},
		{"branch_deployments_grant", branch, wantBranch},
	} {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestUserResource_ImportState_Grants(t *testing.T) {
	resp := importWithGrants(&userResource{client: newGrantServer(t, allGrants(), "")}, "42")
	if len(resp.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var s userResourceModel
	resp.State.Get(context.Background(), &s)
	checkGrants(t, s.OrganizationGrant, s.AllBranchDeploymentsGrant, s.DeploymentGrant, s.BranchDeploymentsGrant)
}

func TestServiceUserResource_ImportState_Grants(t *testing.T) {
	resp := importWithGrants(&serviceUserResource{client: newGrantServer(t, allGrants(), "")}, "su-1")
	if len(resp.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var s serviceUserResourceModel
	resp.State.Get(context.Background(), &s)
	checkGrants(t, s.OrganizationGrant, s.AllBranchDeploymentsGrant, s.DeploymentGrant, s.BranchDeploymentsGrant)
}

func TestAgentTokenResource_ImportState_Grants(t *testing.T) {
	resp := importWithGrants(&agentTokenResource{client: newGrantServer(t, map[string]any{
		"deploymentPermissionGrants": []any{apiGrant("AGENT", "DEPLOYMENT", 1, ""), apiGrant("AGENT", "DEPLOYMENT", 2, "")},
	}, "")}, "5")
	if len(resp.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var s agentTokenResourceModel
	resp.State.Get(context.Background(), &s)
	var names []string
	s.DeploymentGrants.ElementsAs(context.Background(), &names, false)
	if !reflect.DeepEqual(names, []string{"data-eng", "prod"}) {
		t.Errorf("deployment_grants = %v", names)
	}
	if s.Name.ValueString() != "agent" || s.Organization.ValueBool() || s.AllBranchDeployments.ValueBool() {
		t.Errorf("unexpected state: %+v", s)
	}
}

func TestImportState_NoGrants(t *testing.T) {
	c := newGrantServer(t, map[string]any{}, "")

	var u userResourceModel
	resp := importWithGrants(&userResource{client: c}, "42")
	resp.State.Get(context.Background(), &u)
	if len(resp.Diagnostics) != 0 || len(u.OrganizationGrant)+len(u.AllBranchDeploymentsGrant)+len(u.DeploymentGrant)+len(u.BranchDeploymentsGrant) != 0 {
		t.Errorf("want no grants, got %+v, diagnostics %v", u, resp.Diagnostics)
	}

	var a agentTokenResourceModel
	resp = importWithGrants(&agentTokenResource{client: c}, "5")
	resp.State.Get(context.Background(), &a)
	if len(resp.Diagnostics) != 0 || !a.DeploymentGrants.IsNull() {
		t.Errorf("want null deployment_grants, got %v, diagnostics %v", a.DeploymentGrants, resp.Diagnostics)
	}
}

// A grant lookup failure must fail the import, not leave grants out silently.
func TestImportState_GrantLookupFailure(t *testing.T) {
	for _, op := range []string{"ListDeployments", "GetServiceUserGrants"} {
		t.Run(op, func(t *testing.T) {
			resp := importWithGrants(&serviceUserResource{client: newGrantServer(t, allGrants(), op)}, "su-1")
			if !resp.Diagnostics.HasError() {
				t.Error("expected an error")
			}
		})
	}
	t.Run("GetAgentTokenGrants", func(t *testing.T) {
		resp := importWithGrants(&agentTokenResource{client: newGrantServer(t, allGrants(), "GetAgentTokenGrants")}, "5")
		if !resp.Diagnostics.HasError() {
			t.Error("expected an error")
		}
	})
	t.Run("unknown agent token", func(t *testing.T) {
		resp := importWithGrants(&agentTokenResource{client: newGrantServer(t, allGrants(), "")}, "6")
		if !resp.Diagnostics.HasError() {
			t.Error("expected an error")
		}
	})
}

func TestImportState_GrantWarnings(t *testing.T) {
	withLocations := apiGrant("VIEWER", "DEPLOYMENT", 1, "")
	withLocations["locationGrants"] = []any{map[string]any{"locationName": "etl", "grant": "EDITOR"}}
	resp := importWithGrants(&serviceUserResource{client: newGrantServer(t, map[string]any{
		"deploymentPermissionGrants": []any{withLocations, apiGrant("VIEWER", "DEPLOYMENT", 99, "")},
	}, "")}, "su-1")

	if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 2 {
		t.Fatalf("want two warnings, got: %v", resp.Diagnostics)
	}
	var details string
	for _, d := range resp.Diagnostics {
		details += d.Detail()
	}
	for _, want := range []string{"99", "dagsterplus_service_user_deployment_grant"} {
		if !strings.Contains(details, want) {
			t.Errorf("warnings %q do not mention %q", details, want)
		}
	}
	var s serviceUserResourceModel
	resp.State.Get(context.Background(), &s)
	if len(s.DeploymentGrant) != 1 || s.DeploymentGrant[0].Deployment.ValueString() != "prod" {
		t.Errorf("deployment_grant = %v, want only prod", s.DeploymentGrant)
	}
}
