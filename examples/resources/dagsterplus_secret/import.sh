# Import a secret in the provider's default (prod) deployment by its server-assigned ID
terraform import dagsterplus_secret.api_key <secret-id>

# Import a secret in a specific deployment: <deployment>/<secret-id>
terraform import dagsterplus_secret.qa_db_user qa/<secret-id>
