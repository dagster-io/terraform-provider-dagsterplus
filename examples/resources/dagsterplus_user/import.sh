# Users are imported using the user ID assigned by Dagster+.
# The user ID can be found via the Dagster+ API (ListUsers query).
# Note: the `name` attribute is set by Dagster+ after the user accepts the invite
# and is not returned on import — add it to ignore_changes if needed.
terraform import dagsterplus_user.example <user_id>

# Existing grants are imported too, so declare them in config; grants missing
# from config are planned for removal. Blocks for several deployments are
# imported in alphabetical order of deployment name; use the same order in config.
# If you manage grants with the standalone dagsterplus_user_*_grant resources
# instead, keep them out of the plan with:
#   lifecycle {
#     ignore_changes = [organization_grant, all_branch_deployments_grant, deployment_grant, branch_deployments_grant]
#   }
