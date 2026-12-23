package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &secretResource{}
var _ resource.ResourceWithImportState = &secretResource{}

func NewSecretResource() resource.Resource {
	return &secretResource{}
}

type secretResource struct {
	client *client.Client
}

type SecretResourceModel struct {
	ID                            types.String `tfsdk:"id"`
	Deployment                    types.String `tfsdk:"deployment"`
	SecretName                    types.String `tfsdk:"secret_name"`
	SecretValue                   types.String `tfsdk:"secret_value"`
	SecretValueWO                 types.String `tfsdk:"secret_value_wo"`
	SecretValueWOVersion          types.Int64  `tfsdk:"secret_value_wo_version"`
	FullDeploymentScope           types.Bool   `tfsdk:"full_deployment_scope"`
	AllBranchDeploymentsScope     types.Bool   `tfsdk:"all_branch_deployments_scope"`
	SpecificBranchDeploymentScope types.String `tfsdk:"specific_branch_deployment_scope"`
	LocalDeploymentScope          types.Bool   `tfsdk:"local_deployment_scope"`
	LocationNames                 types.List   `tfsdk:"location_names"`
}

func (r *secretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (r *secretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Dagster+ environment secret.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The secret ID assigned by Dagster+.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"deployment": schema.StringAttribute{
				Description: "The name of the deployment the secret belongs to (e.g. `prod`, `qa`). " +
					"If omitted, the secret is managed through the provider's default endpoint, which " +
					"is the organization's `prod` deployment. Changing this forces a new resource.",
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[^/]+$`), "must not contain '/'"),
				},
			},
			"secret_name": schema.StringAttribute{
				Description: "The name of the secret (e.g. MY_API_KEY).",
				Required:    true,
			},
			"secret_value": schema.StringAttribute{
				Description: "The value of the secret. It is stored in Terraform state; use `secret_value_wo` to avoid that. " +
					"Exactly one of `secret_value` or `secret_value_wo` must be set.",
				Optional:  true,
				Sensitive: true,
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("secret_value_wo")),
				},
			},
			"secret_value_wo": schema.StringAttribute{
				Description: "The value of the secret, as a write-only argument that is never stored in Terraform plan or state. " +
					"Requires Terraform 1.11 or later. Terraform cannot detect changes to it, so change " +
					"`secret_value_wo_version` to send a new value. Exactly one of `secret_value` or `secret_value_wo` must be set.",
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
			},
			"secret_value_wo_version": schema.Int64Attribute{
				Description: "A version number for `secret_value_wo`. Change it to update the secret with the current `secret_value_wo`.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("secret_value_wo")),
				},
			},
			"full_deployment_scope": schema.BoolAttribute{
				Description: "Whether the secret is available to the full deployment.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"all_branch_deployments_scope": schema.BoolAttribute{
				Description: "Whether the secret is available to all branch deployments.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"specific_branch_deployment_scope": schema.StringAttribute{
				Description: "A specific branch deployment name to scope the secret to.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"local_deployment_scope": schema.BoolAttribute{
				Description: "Whether the secret is available to local deployments.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"location_names": schema.ListAttribute{
				Description: "Code location names the secret is scoped to. Empty means all locations.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (r *secretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = c
}

func (r *secretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SecretResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	secret := secretFromModel(ctx, plan)
	if plan.SecretValue.IsNull() {
		secret.SecretValue = writeOnlySecretValue(ctx, req.Config, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	s, err := r.client.CreateSecret(ctx, plan.Deployment.ValueString(), secret)
	if err != nil {
		resp.Diagnostics.AddError("Error creating secret", err.Error())
		return
	}

	state, diags := SecretToModel(ctx, s)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.keepLocalFields(plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *secretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SecretResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	s, err := r.client.GetSecretByID(ctx, state.Deployment.ValueString(), state.ID.ValueString())
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading secret", err.Error())
		return
	}

	newState, diags := SecretToModel(ctx, s)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	newState.keepLocalFields(state)
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *secretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SecretResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state SecretResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	secret := secretFromModel(ctx, plan)
	secret.ID = state.ID.ValueString()
	if plan.SecretValue.IsNull() {
		if state.SecretValue.IsNull() && plan.SecretValueWOVersion.Equal(state.SecretValueWOVersion) {
			// Only other attributes changed. The API needs a value on every
			// update, so send back the current one: the configured write-only
			// value may differ (e.g. an ephemeral random password) and must only
			// be applied when its version changes.
			current, err := r.client.GetSecretByID(ctx, state.Deployment.ValueString(), secret.ID)
			if err != nil {
				resp.Diagnostics.AddError("Error reading current secret value", err.Error())
				return
			}
			secret.SecretValue = current.SecretValue
		} else {
			secret.SecretValue = writeOnlySecretValue(ctx, req.Config, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	s, err := r.client.UpdateSecret(ctx, state.Deployment.ValueString(), secret)
	if err != nil {
		resp.Diagnostics.AddError("Error updating secret", err.Error())
		return
	}

	newState, diags := SecretToModel(ctx, s)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	newState.keepLocalFields(plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *secretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SecretResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteSecret(ctx, state.Deployment.ValueString(), state.ID.ValueString()); err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "PythonError") {
			return
		}
		resp.Diagnostics.AddError("Error deleting secret", err.Error())
	}
}

// keepLocalFields copies the fields the API does not return from src (the plan
// or prior state). It also drops the secret value returned by the API when src
// has none, which means the secret uses secret_value_wo.
func (m *SecretResourceModel) keepLocalFields(src SecretResourceModel) {
	m.Deployment = src.Deployment
	m.SecretValueWOVersion = src.SecretValueWOVersion
	if src.SecretValue.IsNull() {
		m.SecretValue = types.StringNull()
	}
}

// writeOnlySecretValue reads secret_value_wo, which is only available in config.
func writeOnlySecretValue(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics) string {
	var value types.String
	diags.Append(config.GetAttribute(ctx, path.Root("secret_value_wo"), &value)...)
	if !diags.HasError() && value.IsNull() {
		diags.AddAttributeError(path.Root("secret_value_wo"), "Missing secret value",
			"secret_value_wo is null. Set exactly one of secret_value or secret_value_wo.")
	}
	return value.ValueString()
}

// ImportState writes secret_value to state, because it cannot know whether the
// config uses secret_value or secret_value_wo. With secret_value_wo, the next
// apply removes it.
//
// ImportState accepts either "<secret_id>" (secret in the provider's default
// deployment) or "<deployment>/<secret_id>".
func (r *secretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	deployment, secretID, err := parseSecretImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}

	s, err := r.client.GetSecretByID(ctx, deployment, secretID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing secret", err.Error())
		return
	}

	state, diags := SecretToModel(ctx, s)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if deployment != "" {
		state.Deployment = types.StringValue(deployment)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// parseSecretImportID splits an import ID of the form "<secret_id>" or
// "<deployment>/<secret_id>".
func parseSecretImportID(id string) (deployment, secretID string, err error) {
	parts := strings.Split(id, "/")
	switch {
	case len(parts) == 1 && parts[0] != "":
		return "", parts[0], nil
	case len(parts) == 2 && parts[0] != "" && parts[1] != "":
		return parts[0], parts[1], nil
	default:
		return "", "", fmt.Errorf("expected \"<secret_id>\" or \"<deployment>/<secret_id>\", got %q", id)
	}
}

func secretFromModel(ctx context.Context, m SecretResourceModel) client.Secret {
	var locationNames []string
	if !m.LocationNames.IsNull() && !m.LocationNames.IsUnknown() {
		m.LocationNames.ElementsAs(ctx, &locationNames, false)
	}
	return client.Secret{
		SecretName:                    m.SecretName.ValueString(),
		SecretValue:                   m.SecretValue.ValueString(),
		FullDeploymentScope:           m.FullDeploymentScope.ValueBool(),
		AllBranchDeploymentsScope:     m.AllBranchDeploymentsScope.ValueBool(),
		SpecificBranchDeploymentScope: m.SpecificBranchDeploymentScope.ValueString(),
		LocalDeploymentScope:          m.LocalDeploymentScope.ValueBool(),
		LocationNames:                 locationNames,
	}
}

func SecretToModel(ctx context.Context, s *client.Secret) (SecretResourceModel, diag.Diagnostics) {
	locs, diags := types.ListValueFrom(ctx, types.StringType, s.LocationNames)
	return SecretResourceModel{
		ID:                            types.StringValue(s.ID),
		SecretName:                    types.StringValue(s.SecretName),
		SecretValue:                   types.StringValue(s.SecretValue),
		FullDeploymentScope:           types.BoolValue(s.FullDeploymentScope),
		AllBranchDeploymentsScope:     types.BoolValue(s.AllBranchDeploymentsScope),
		SpecificBranchDeploymentScope: types.StringValue(s.SpecificBranchDeploymentScope),
		LocalDeploymentScope:          types.BoolValue(s.LocalDeploymentScope),
		LocationNames:                 locs,
	}, diags
}
