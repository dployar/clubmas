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
	{Name: "2026_12_08_090000_create_audit_logs_table", Run: createAuditLogsTable},
	{Name: "2026_12_08_100000_create_merchants_table", Run: createMerchantsTable},
	{Name: "2026_12_08_100001_create_merchant_branches_table", Run: createMerchantBranchesTable},
	{Name: "2026_12_08_100002_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_08_100003_create_benefits_table", Run: createBenefitsTable},
	{Name: "2026_12_08_100004_create_benefit_branch_table", Run: createBenefitBranchTable},
	{Name: "2026_12_08_110000_create_organizations_table", Run: createOrganizationsTable},
	{Name: "2026_12_08_110001_create_benefit_programs_table", Run: createBenefitProgramsTable},
	{Name: "2026_12_08_110002_create_organization_memberships_table", Run: createOrganizationMembershipsTable},
	{Name: "2026_12_08_110003_create_enrollment_requests_table", Run: createEnrollmentRequestsTable},
	{Name: "2026_12_08_110004_add_organization_foreign_keys_to_invitations_table", Run: addOrganizationForeignKeysToInvitationsTable},
	{Name: "2026_12_08_120000_create_favorites_table", Run: createFavoritesTable},
	{Name: "2026_12_08_130000_create_coupons_table", Run: createCouponsTable},
	{Name: "2026_12_08_140000_create_redemptions_table", Run: createRedemptionsTable},
	{Name: "2026_12_08_150000_create_commercial_leads_table", Run: createCommercialLeadsTable},
	{Name: "2026_12_08_150001_create_site_settings_table", Run: createSiteSettingsTable},
	{Name: "2026_12_08_150002_add_role_to_invitations_table", Run: addRoleToInvitationsTable},
}
