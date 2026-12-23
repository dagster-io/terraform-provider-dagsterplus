# Import a service user by its server-assigned ID
terraform import dagsterplus_service_user.ci_bot <service-user-id>

# Existing grants are imported too, so declare them in config; grants missing
# from config are planned for removal. Blocks for several deployments are
# imported in alphabetical order of deployment name; use the same order in config.
# If you manage grants with the standalone dagsterplus_service_user_*_grant resources
# instead, keep them out of the plan with:
#   lifecycle {
#     ignore_changes = [organization_grant, all_branch_deployments_grant, deployment_grant, branch_deployments_grant]
#   }
