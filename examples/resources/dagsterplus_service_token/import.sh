# Import a service token as <service-user-id>/<token-id>.
# Note: the token value is only available at creation time, so the `token`
# attribute is empty after import.
terraform import dagsterplus_service_token.ci_token <service-user-id>/<token-id>

# Importing by <token-id> alone still works, but leaves service_user_id empty,
# so the next plan replaces (and revokes) the token. Prefer the format above.
