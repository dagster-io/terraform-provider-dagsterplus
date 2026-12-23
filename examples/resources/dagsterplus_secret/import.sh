# Import a secret in the provider's default (prod) deployment by its server-assigned ID
terraform import dagsterplus_secret.api_key <secret-id>

# Import a secret in a specific deployment: <deployment>/<secret-id>
terraform import dagsterplus_secret.qa_db_user qa/<secret-id>

# Import stores the secret's value in state, because it cannot know whether your
# config uses secret_value or secret_value_wo. With secret_value_wo, the next
# apply removes it from the current state, and sends secret_value_wo to Dagster+.
#
# The same apply moves an existing secret from secret_value to secret_value_wo.
# Either way, older state versions and backups still contain the value, so
# rotate the secret afterwards: change secret_value_wo and secret_value_wo_version.
