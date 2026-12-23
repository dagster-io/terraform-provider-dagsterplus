# Teams are imported using the team ID assigned by Dagster+.
# The team ID can be found in the Dagster+ UI or via the API.
terraform import dagsterplus_team.example <team_id>

# Existing members are imported too, in ascending order of user ID. Declare them
# as member blocks in the same order; members missing from config are planned
# for removal. If you manage members with dagsterplus_team_membership instead,
# keep them out of the plan with:
#   lifecycle {
#     ignore_changes = [member]
#   }
