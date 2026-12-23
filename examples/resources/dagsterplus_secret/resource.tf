# Secret available to all full deployments
resource "dagsterplus_secret" "api_key" {
  secret_name          = "MY_API_KEY"
  secret_value         = "super-secret-api-key-value"
  full_deployment_scope = true
}

# Secret scoped to specific code locations
resource "dagsterplus_secret" "db_password" {
  secret_name    = "DB_PASSWORD"
  secret_value   = "my-database-password"
  location_names = ["data-pipeline", "analytics"]
}

# Secret in a specific (non-prod) deployment. Without `deployment`, secrets are
# created in the organization's prod deployment.
resource "dagsterplus_secret" "qa_db_user" {
  deployment            = "qa"
  secret_name           = "DB_USER"
  secret_value          = "qa-db-user"
  full_deployment_scope = true
}

# Write-only value: never stored in Terraform plan or state. Requires Terraform
# 1.11 or later. Change secret_value_wo_version to send a new value.
variable "warehouse_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "dagsterplus_secret" "warehouse_password" {
  secret_name             = "WAREHOUSE_PASSWORD"
  secret_value_wo         = var.warehouse_password
  secret_value_wo_version = 1
  full_deployment_scope   = true
}
