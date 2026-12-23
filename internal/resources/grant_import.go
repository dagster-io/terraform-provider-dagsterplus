package resources

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// importedGrant is a deployment-scoped grant read from the API during import,
// common to users, service users and agent tokens.
type importedGrant struct {
	DeploymentID   int64
	Grant          string
	CustomRoleID   string
	LocationGrants []client.LocationGrant
}

// namedGrant is an importedGrant whose deployment ID was resolved to a name.
type namedGrant struct {
	importedGrant
	Deployment string
}

// resolveImportedGrants resolves deployment IDs to names and sorts by name, so
// import gives the same block order every time. Grants on deployments that no
// longer exist are skipped with a warning, since they cannot be expressed in
// config.
func resolveImportedGrants(ctx context.Context, c *client.Client, grants []importedGrant, diags *diag.Diagnostics) []namedGrant {
	if len(grants) == 0 {
		return nil
	}
	deployments, err := c.ListDeployments(ctx)
	if err != nil {
		diags.AddError("Error resolving deployments", err.Error())
		return nil
	}
	names := make(map[int64]string, len(deployments))
	for _, d := range deployments {
		names[d.IntID] = d.Name
	}

	var result []namedGrant
	for _, g := range grants {
		name, ok := names[g.DeploymentID]
		if !ok {
			diags.AddWarning("Skipped grant on unknown deployment",
				fmt.Sprintf("A grant refers to deployment ID %d, which was not found. The grant was not imported.", g.DeploymentID))
			continue
		}
		result = append(result, namedGrant{importedGrant: g, Deployment: name})
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Deployment < result[j].Deployment })
	return result
}

// toDeploymentGrantModels converts resolved grants to deployment_grant blocks.
// The blocks cannot hold location grants, so those are reported as a warning;
// standaloneResource names the resource that can manage them.
func toDeploymentGrantModels(grants []namedGrant, standaloneResource string, diags *diag.Diagnostics) []deploymentGrantModel {
	var result []deploymentGrantModel
	for _, g := range grants {
		if len(g.LocationGrants) > 0 {
			diags.AddWarning("Location grants not imported",
				fmt.Sprintf("The grant on deployment %q includes location grants, which deployment_grant blocks do not support. "+
					"Use %s to manage them.", g.Deployment, standaloneResource))
		}
		if g.Grant == "" {
			continue
		}
		grantVal, customRoleIDVal := grantFieldsFromAPI(g.Grant, g.CustomRoleID)
		result = append(result, deploymentGrantModel{
			Deployment:   types.StringValue(g.Deployment),
			Grant:        grantVal,
			CustomRoleID: customRoleIDVal,
		})
	}
	return result
}

// toBranchDeploymentsGrantModels converts resolved grants to
// branch_deployments_grant blocks.
func toBranchDeploymentsGrantModels(grants []namedGrant) []branchDeploymentsGrantModel {
	var result []branchDeploymentsGrantModel
	for _, g := range grants {
		grantVal, customRoleIDVal := grantFieldsFromAPI(g.Grant, g.CustomRoleID)
		result = append(result, branchDeploymentsGrantModel{
			ParentDeployment: types.StringValue(g.Deployment),
			Grant:            grantVal,
			CustomRoleID:     customRoleIDVal,
		})
	}
	return result
}

// grantExists interprets the error from a client Get*Grant call: a missing
// grant is not a failure, anything else is added to diags.
func grantExists(err error, diags *diag.Diagnostics) bool {
	if err == nil {
		return true
	}
	if !strings.Contains(err.Error(), "not found") {
		diags.AddError("Error reading grant", err.Error())
	}
	return false
}
