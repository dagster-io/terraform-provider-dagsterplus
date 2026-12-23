# Changelog

All notable changes to this provider will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). This project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- `dagsterplus_secret`: new optional `deployment` attribute that selects which deployment the secret is created in. Previously every secret was created in the organization's `prod` deployment, whatever the scope settings said, unless you set up a separate provider block per deployment with `base_url`. Changing `deployment` destroys the secret and creates it in the new deployment. Existing configurations without `deployment` are unaffected. **Migrating from a per-deployment provider:** if you manage secrets in a non-prod deployment through a provider block whose `base_url` points at that deployment, adding `deployment` to those secrets makes Terraform plan to destroy and recreate them. To avoid that, remove each secret from state and import it with the new ID format: note the secret's `id` from `terraform state show dagsterplus_secret.<name>`, run `terraform state rm dagsterplus_secret.<name>`, set `deployment` (and switch the resource to your org-level provider), then run `terraform import dagsterplus_secret.<name> <deployment>/<secret_id>`. The next `terraform plan` should show no changes. ([#24](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/24))
- `dagsterplus_secret`: import accepts `<deployment>/<secret_id>` for secrets outside the default deployment. The existing `<secret_id>` format still works. ([#24](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/24))
- `dagsterplus_secret` data source: new optional `deployment` attribute to look up a secret in a specific deployment. ([#24](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/24))

### Changed
- Acceptance test runs in CI now wait for each other instead of running at the same time, since they share one Dagster+ organization and could make each other fail.
- `dagsterplus_user`, `dagsterplus_service_user`, `dagsterplus_agent_token`: `terraform import` now reads the existing grants into state, as `dagsterplus_team` already does. Previously the first plan after import showed existing grants as additions, and grants missing from config were never reported. Resources already in state are unaffected. **When importing:** grants that exist in Dagster+ but are not declared in config now show as removals in the plan, and applying removes them. If you manage grants with the standalone grant resources (e.g. `dagsterplus_user_deployment_grant`), add `lifecycle { ignore_changes = [...] }` for the grant attributes on the imported resource; see the import section of each resource's docs. `deployment_grant` and `branch_deployments_grant` blocks are imported in alphabetical order of deployment name. Location grants cannot be held in these blocks and are reported as a warning. ([#61](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/61))
- `dagsterplus_agent_token`: importing a token ID that does not exist, or whose grants cannot be read, now fails with an error naming the cause. ([#61](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/61))

## [0.1.13] - 2026-12-02

### Fixed
- `dagsterplus_user`: an invite that Dagster+ answers with an error no longer leaves the user untracked. `addUserToOrganization` can create the user and still return a `PythonError`; `Create` then failed without writing state or applying grants, and every later apply failed with "user with email … is already registered", so the user could only be recovered with `terraform import`. When the invite errors, `Create` now looks the user up by email and, if it exists, adopts it, applies the configured grants, and reports the API error as a warning. If the user does not exist, the error is reported as before. ([#53](https://github.com/dagster-io/terraform-provider-dagsterplus/pull/53))
- `dagsterplus_user`: invite errors now include the message returned by Dagster+ (`PythonError`, `UnauthorizedError`, `UserLimitError`) instead of only the Go type name, e.g. `AddUser: unexpected result type *schema.AddUserAddUserToOrganizationPythonError`. ([#53](https://github.com/dagster-io/terraform-provider-dagsterplus/pull/53))

### Changed
- Pin third-party GitHub Actions used in CI and the release workflow to commit SHAs. The action versions are unchanged. ([#57](https://github.com/dagster-io/terraform-provider-dagsterplus/pull/57))

## [0.1.12] - 2026-11-11

### Breaking Changes
- `dagsterplus_deployment`: when `agent_type` is omitted, the provider no longer forces `SERVERLESS` — it omits the agent type from `createDeployment` so the organization's default applies. In organizations whose default is `SERVERLESS` (any org with Serverless enabled) behavior is unchanged; in an organization whose default is `HYBRID`, deployments created without `agent_type` now come up `HYBRID` instead of `SERVERLESS`. Existing deployments already in state are unaffected — only newly created deployments follow the org default. **Migration:** if you rely on *newly created* deployments being Serverless, set `agent_type = "SERVERLESS"` explicitly on the `dagsterplus_deployment` blocks that create them. **Do not blanket-add `agent_type` to every existing block** — on a deployment that already exists, setting `agent_type` to anything other than its current value switches its agent type in place on the next apply, changing where that deployment's code runs. Run `terraform plan` and check for `~ agent_type` lines before applying; any deployment you want left alone should keep `agent_type` omitted. ([#47](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/47))

### Added
- `dagsterplus_deployment`: new optional `agent_type` attribute (`HYBRID` or `SERVERLESS`) that selects which kind of agent serves the deployment, so hybrid-only organizations no longer have to click **Switch to hybrid** in the UI after every apply that creates a deployment. Changing `agent_type` on an existing deployment switches it **in place** via the `updateDeploymentAgentType` mutation (the same action as the UI button) — the deployment is not destroyed and recreated. ([#47](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/47))
- `dagsterplus_deployment`, `dagsterplus_deployment` / `dagsterplus_deployments` data sources: new computed `agent_type` attribute reporting the deployment's current agent type.
- `dagsterplus_deployment`: create failures now surface the API's error message (e.g. duplicate deployment name, deployment limit reached, unauthorized) instead of an opaque `unexpected result type` message.

### Fixed
- `dagsterplus_alert_policy`: the `check_execution_failed`, `freshness_passing`, `freshness_warning` and `freshness_failure` values of `asset.specific_events` now map to the event types the Dagster+ API accepts (`ASSET_CHECK_EXECUTION_FAILURE`, `ASSET_FRESHNESS_PASS`, `ASSET_FRESHNESS_WARN`, `ASSET_FRESHNESS_FAIL`). Before, the provider sent stale names (`ASSET_CHECK_EXECUTION_FAILED`, `ASSET_NOT_OVERDUE`, `ASSET_OVERDUE_WARN`, `ASSET_OVERDUE`), so creating such a policy failed with `not in enum type AlertPolicyEventType`. Reading or importing an existing policy also dropped these events, so plans never converged. The values you write in config are unchanged, so no migration is needed. ([#52](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/52))
- `dagsterplus_alert_policy` and the alert policy data sources: when the API returns an asset event type the provider does not recognize, reading the policy now shows a warning instead of silently dropping the event, which used to appear as unexplained drift.

### Changed
- `dagsterplus_deployment` / `dagsterplus_deployments` data sources: corrected the `type` attribute description, which claimed the values were `SERVERLESS`/`HYBRID`/`BRANCH`. The API returns the deployment type (`PRODUCTION` or `BRANCH`); the agent type is reported by the new `agent_type` attribute. Description only — no schema or value change.
- Build with Go 1.26.10 and update golang.org/x/crypto to v0.58.0 and google.golang.org/grpc to v1.85.0, which fix security vulnerabilities in the Go standard library and those modules (including GHSA-hrxh-6v49-42gf in grpc).
- Lint with golangci-lint v2, since golangci-lint v1 cannot lint modules that target Go 1.25 or newer.

## [0.1.11] - 2026-08-13

### Added
- `dagsterplus_alert_policy`: new `agent_downtime` policy type, covering the last alert policy type available in the Dagster+ UI that the provider could not manage. Set `policy_type = "agent_downtime"` to alert when a Hybrid agent stops heartbeating. These policies always apply to every agent in the deployment and take no target, so no configuration block is required. An optional `agent_downtime` block with a required `renotify_interval_minutes` (>= 1) re-sends the notification while the agent remains unavailable; omit the block entirely if you do not want one. Note that only Hybrid deployments run agents — the API accepts this policy type on a Serverless deployment, but it will never fire there. `agent_downtime` is a new value added to the `policy_type` enum, so existing configs are unaffected. ([#49](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/49))
- `dagsterplus_alert_policy` / `dagsterplus_alert_policies` data sources: both now expose the `agent_downtime` block.

## [0.1.10] - 2026-07-23

### Fixed
- `dagsterplus_agent_token`: a grant failure during `Create` no longer leaks an untracked token. The token was created in Dagster+ before its grants were applied, but Terraform state was only written after all grants succeeded — so any grant failure (a transient API error, an unauthorized token, a deleted deployment referenced in `deployment_grants`) left a real token with no state entry, and the next `apply` created another token. Create now persists state as soon as the token exists remotely, before applying grants, so a subsequent apply reconciles the existing token instead of leaking a new one. ([#44](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/44))

## [0.1.9] - 2026-07-16

### Breaking Changes
- `dagsterplus_agent_token`: removed the `branch_deployments_grants` attribute. Setting it always failed at apply with an `Internal Server Error` (`PythonError`) — the Dagster+ API does not support scoping an agent token to the branch deployments of a single parent deployment. Agent tokens support only three grant scopes: the organization (`organization`), specific full deployments (`deployment_grants`), and all branch deployments (`all_branch_deployments`). **Migration:** remove any `branch_deployments_grants = [...]` lines from your `dagsterplus_agent_token` blocks; to grant an agent across branch deployments, set `all_branch_deployments = true`. ([#42](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/42))

## [0.1.8] - 2026-07-09

### Breaking Changes
- `dagsterplus_agent_token`: removed the `branch_deployments_grants` attribute. Setting it always failed at apply with an `Internal Server Error` (`PythonError`) — the Dagster+ API does not support scoping an agent token to the branch deployments of a single parent deployment. Agent tokens support only three grant scopes: the organization (`organization`), specific full deployments (`deployment_grants`), and all branch deployments (`all_branch_deployments`). **Migration:** remove any `branch_deployments_grants = [...]` lines from your `dagsterplus_agent_token` blocks; to grant an agent across branch deployments, set `all_branch_deployments = true`. ([#42](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/42))

### Added
- `dagsterplus_concurrency_pool` resource for managing per-pool concurrency limits (0-1000) within a deployment. A pool is a named concurrency key shared by the assets/ops assigned to it via `pool=` in Dagster code. Supports import via `{deployment}/{name}`; on destroy the explicit limit is removed and the pool reverts to the deployment's default pool limit.
- `dagsterplus_alert_policy`: the `notification_service` block now supports a generic `webhook` notification type, mirroring the webhook channel available in the Dagster+ UI (e.g. for IncidentIO). Set `type = "webhook"` and configure `webhook_url` (the endpoint), `headers` (a `map(string)` of arbitrary request headers such as authentication tokens — marked sensitive), and `body_template` (a templated request body). This is distinct from the Teams-specific `microsoft_teams` type. Note that the webhook URL's domain must be allowlisted for your organization (a support-gated setting), and `body_template` tokens must be lowercase identifiers (e.g. `{{alert_summary}}`) or environment variables (e.g. `{{env.MY_SECRET}}`). Existing configs are unaffected; `webhook` is a new value added to the notification `type` enum. ([#40](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/40))

## [0.1.7] - 2026-06-25

### Fixed
- All `team`/`user`/`service_user` grant resources and inline grant blocks (across the `organization`, `deployment`, `all_branch_deployments`, and `branch_deployments` scopes, plus per-location grants) now require exactly one of `grant` or `custom_role_id` to be set. Previously both were marked `Optional`, so a config that set neither (e.g. only `location_grants`) passed validation but sent an empty grant to the API, failing apply with an opaque `Value '' does not exist in 'PermissionGrant' enum` error. The requirement is now enforced at plan time with a clear validation message. Configs that already set one of the two attributes are unaffected. ([#37](https://github.com/dagster-io/terraform-provider-dagsterplus/issues/37))

## [0.1.6] - 2026-06-09

### Notes
- Migration note for `dagsterplus_agent_token`: the new `organization` attribute defaults to `true` and is now actively reconciled. If you previously removed a token's organization-scoped grant **outside Terraform** (e.g. via a `graphql_mutation` resource), Terraform will re-add it on the next apply — set `organization = false` in your config to keep the grant removed. Tokens that still hold their default organization grant are unaffected.

### Added
- Permission grants for `dagsterplus_agent_token`. Agent tokens only ever carry the `AGENT` permission, so grants are expressed as inline attributes on the token resource rather than nested blocks: `organization` (bool, default `true`), `all_branch_deployments` (bool, default `false`), `deployment_grants` (set of deployment names), and `branch_deployments_grants` (set of parent deployment names). Setting `organization = false` removes the organization-scoped grant that Dagster+ creates automatically with every new token.
- `dagsterplus_agent_token_deployment_grant` — standalone resource granting an agent token the `AGENT` permission on a single deployment, for composing grants in a separate module/lifecycle from the token (e.g. `for_each` over deployments). Imported via `{agent_token_id}/{deployment}`.
- Full matrix of permission-grant resources for `team`, `user`, and `service_user` principals across four scopes (`organization`, `deployment`, `all_branch_deployments`, `branch_deployments`). Each scope is available both as an inline block on the parent resource and as a standalone `{principal}_{scope}_grant` resource for out-of-band lifecycle management.
- `branch_deployments_grant { parent_deployment = … }` — new scope expressing grants that apply to all branch deployments of a specific parent (full) deployment. Symmetric with `deployment_grant { deployment = … }`.

### Changed
- Attribute documentation now lists the full set of valid values for every enum attribute, so users can discover them from the registry docs without trial-and-error. Affected attributes: `dagsterplus_role` `permissions` (the complete 30-value permission list) and `role_type`; the `grant` permission level (`VIEWER`/`LAUNCHER`/`EDITOR`/`ADMIN`) and organization `grant` (`ADMIN`) on all `team`/`user`/`service_user` grant resources and inline blocks; `dagsterplus_external_asset_connection` `connection_type`; and `dagsterplus_alert_policy` `policy_type`, budget/insight-metric `operator`, and notification `type`. Validator behavior is unchanged — the accepted values are identical to previous releases.

## [0.1.5] - 2026-05-01

### Added
- `pkg/provider` package exporting a top-level `New` constructor to support the Pulumi Terraform bridge.

## [0.1.4] - 2026-04-28

### Breaking Changes
- `dagsterplus_code_location`: `working_directory`, `executable_path`, `attribute`, and `agent_queue` are no longer `Computed`. These fields were previously `Optional+Computed`, meaning Terraform would persist whatever the API returned even if the field was omitted from config. They are now `Optional`-only and will be `null` in state when not set. Users with existing state that has these fields populated from a prior computed read should set the values explicitly in their config (or run `terraform state rm` and re-import) to avoid a persistent plan diff.

### Fixed
- Code location fields no longer incorrectly show as unknown after creation; optional fields now preserve state correctly.
- Provider now strips trailing slashes from `base_url` to prevent request failures when the URL is supplied with a trailing `/`.
- HTTP 500 responses containing a `PythonError` body are now handled gracefully instead of causing an opaque client error.
- `dagsterplus_user` resource no longer removes itself from state when the invited user is in a pending-invite state; state is preserved and refreshed once the invite is accepted.

### Changed
- Acceptance tests now run in CI against the live API on every pull request.

## [0.1.3] - 2026-04-14

### Added
- `container_context` support on `dagsterplus_code_location_from_document`, allowing container image and environment configuration.

### Fixed
- `dagsterplus_code_location_from_document` now accepts camelCase keys in the document (snake_case keys were removed as a simplification).
- Improved error handling: `InvalidLocationError` responses now surface the full message and error list.

## [0.1.2] - 2026-04-02

### Changed
- Provider documentation now includes a complete index template and improved formatting on the Terraform Registry.

## [0.1.1] - 2026-04-02

### Added
- Automated documentation generation via `tfplugindocs` in CI (docs are now auto-committed on changes to provider code or examples).

## [0.1.0] - 2026-04-02

### Added
- Initial public release.
- **21 resources:** `dagsterplus_deployment`, `dagsterplus_code_location`, `dagsterplus_team`, `dagsterplus_user`, `dagsterplus_alert_policy`, `dagsterplus_agent_token`, `dagsterplus_user_token`, `dagsterplus_role`, `dagsterplus_scim_settings`, `dagsterplus_atlan_integration`, `dagsterplus_github_integration`, `dagsterplus_secret`, `dagsterplus_deployment_settings`, `dagsterplus_service_user`, `dagsterplus_service_token`, `dagsterplus_organization_settings`, `dagsterplus_custom_metric`, `dagsterplus_external_asset_connection`, `dagsterplus_team_membership`, `dagsterplus_team_deployment_grant`, `dagsterplus_code_location_from_document`.
- **20 data sources** for all major resource types.
- Import support for all resources.
- Migration guide from `datarootsio/dagster` provider.
- Full CI pipeline (build, vet, format, unit tests, module tidy, generated code check).
- GoReleaser-based release pipeline with GPG-signed checksums.

[Unreleased]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.13...HEAD
[0.1.13]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.12...v0.1.13
[0.1.12]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.11...v0.1.12
[0.1.11]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/dagster-io/terraform-provider-dagsterplus/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/dagster-io/terraform-provider-dagsterplus/releases/tag/v0.1.0
