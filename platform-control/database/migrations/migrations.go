package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_000000_add_identity_columns_to_users_table", Run: addIdentityColumnsToUsersTable},
	{Name: "2026_12_06_000001_create_tenants_table", Run: createTenantsTable},
	{Name: "2026_12_06_000002_create_applications_table", Run: createApplicationsTable},
	{Name: "2026_12_06_000003_create_environments_table", Run: createEnvironmentsTable},
	{Name: "2026_12_06_000004_create_group_mappings_table", Run: createGroupMappingsTable},
	{Name: "2026_12_06_000005_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "2026_12_06_000006_create_deployments_table", Run: createDeploymentsTable},
	{Name: "2026_12_06_000007_add_latest_revision_to_environments_table", Run: addLatestRevisionToEnvironmentsTable},
	{Name: "2026_12_06_000008_create_secret_versions_table", Run: createSecretVersionsTable},
	{Name: "2026_12_06_000009_add_secrets_generation_to_environments_table", Run: addSecretsGenerationToEnvironmentsTable},
	{Name: "2026_12_06_000010_create_environment_resources_table", Run: createEnvironmentResourcesTable},
	{Name: "2026_12_06_000011_create_notification_channels_table", Run: createNotificationChannelsTable},
	{Name: "2026_12_06_000012_create_alert_rules_table", Run: createAlertRulesTable},
	{Name: "2026_12_06_000013_create_alert_routes_table", Run: createAlertRoutesTable},
	{Name: "2026_12_06_000014_create_command_runs_table", Run: createCommandRunsTable},
	{Name: "2026_12_06_000015_add_cluster_settings_to_environments_table", Run: addClusterSettingsToEnvironmentsTable},
}
