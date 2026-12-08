package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_07_000000_create_roles_tables", Run: createRolesTables},
	{Name: "2026_12_07_000001_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_08_000000_add_is_superadmin_to_users_table", Run: addIsSuperadminToUsersTable},
	{Name: "2026_12_08_000001_create_invitations_table", Run: createInvitationsTable},
}
