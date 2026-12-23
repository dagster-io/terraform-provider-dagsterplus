# Agent tokens are imported using the token ID assigned by Dagster+.
# The token ID can be found via the Dagster+ API (ListAgentTokens query).
# IMPORTANT: The token value (secret) is only available at creation time and
# cannot be recovered after import. The `token` attribute will be empty after
# import — plan accordingly (e.g. use ignore_changes or recreate the token).
terraform import dagsterplus_agent_token.example <token_id>

# Existing grants are imported too, so declare them in config; grants missing
# from config are planned for removal. If you manage grants with
# dagsterplus_agent_token_deployment_grant instead, keep them out of the plan with:
#   lifecycle {
#     ignore_changes = [deployment_grants]
#   }
