package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_15_023506_create_decks_table", Run: createDecksTable},
	{Name: "2026_12_15_023509_create_deck_versions_table", Run: createDeckVersionsTable},
	{Name: "2026_12_16_000559_create_cards_table", Run: createCardsTable},
}
