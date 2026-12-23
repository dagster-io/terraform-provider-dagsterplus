# Import a user token as <user_id>/<token_id>.
# Both IDs can be found via the Dagster+ API (ListUsers and ListUserTokens queries).
# Note: the token value is only available at creation time, so the `token`
# attribute is empty after import.
terraform import dagsterplus_user_token.example <user_id>/<token_id>

# Importing by <token_id> alone still works, but leaves user_id and name empty,
# so the next plan replaces the token. Prefer the format above.
