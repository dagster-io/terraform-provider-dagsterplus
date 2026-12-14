data "dagsterplus_secret" "my_api_key" {
  secret_name = "MY_API_KEY"
}

output "secret_id" {
  value = data.dagsterplus_secret.my_api_key.id
}

# Look up a secret in a specific deployment (defaults to prod when omitted)
data "dagsterplus_secret" "qa_db_user" {
  deployment  = "qa"
  secret_name = "DB_USER"
}
