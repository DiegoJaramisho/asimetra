package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_03_14_100000_create_portfolio_tables", Run: createPortfolioTables},
	{Name: "2026_03_14_120000_redesign_portfolio_sections", Run: redesignPortfolioSections},
}
