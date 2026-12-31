package database

import (
	"log"

	"gorm.io/gorm"

	"github.com/sgiraz/homelog/internal/models"
)

// searchIndexVersion must be incremented whenever the hooks change the shape
// of indexed data (new synonyms, new fields, changed tokenizer). On boot, if
// the stored version is lower than this constant, the index is cleared and
// repopulated from scratch so existing installs see the fix.
//
// History:
//
//	1 — initial
//	2 — add Italian synonyms for Utility.Type; fix Project backfill
//	3 — add user_id column to scope property_id=0 rows to their creator
//	4 — force DROP+recreate to fix installs where v3 ran before the migration fix
//	5 — add household_id column: expenses belong to a household, not always a home
//	6 — reindex services: rent and mortgage get English type codes
//	7 — index service labels and search terms from every server catalogue
//	8 — keep service search terms in a keywords column, out of titles and snippets
const searchIndexVersion = 8

// createSearchIndexTable issues the CREATE VIRTUAL TABLE statement. It is
// called both on fresh installs (IF NOT EXISTS) and after a DROP during
// version upgrades (plain CREATE).
func createSearchIndexTable(db *gorm.DB, ifNotExists bool) error {
	qualifier := ""
	if ifNotExists {
		qualifier = "IF NOT EXISTS"
	}
	return db.Exec(`
		CREATE VIRTUAL TABLE ` + qualifier + ` search_index USING fts5(
			entity_type UNINDEXED,
			entity_id UNINDEXED,
			property_id UNINDEXED,
			household_id UNINDEXED,
			user_id UNINDEXED,
			title,
			body,
			keywords,
			tokenize = 'unicode61 remove_diacritics 2'
		)
	`).Error
}

// initSearchIndex provisions the unified FTS5 table used by global search.
// One virtual table, four indexable entity types (expense, bill, project,
// utility). property_id, household_id and user_id let the handler scope
// results to the current user without touching tokenised columns.
//
// Schema changes (new UNINDEXED columns, changed tokenizer) require a DROP +
// recreate because SQLite FTS5 virtual tables do not support ALTER TABLE ADD
// COLUMN. Bumping searchIndexVersion triggers this at next boot.
//
// It also maintains a single-row `search_index_meta` table that tracks the
// current index version, so hook changes can trigger a rebuild.
func initSearchIndex(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS search_index_meta (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			version INTEGER NOT NULL DEFAULT 0
		)
	`).Error; err != nil {
		return err
	}
	db.Exec(`INSERT OR IGNORE INTO search_index_meta (id, version) VALUES (1, 0)`)

	var current int
	db.Raw(`SELECT version FROM search_index_meta WHERE id = 1`).Scan(&current)

	if current < searchIndexVersion {
		log.Printf("🔄 Search index version %d → %d: rebuilding...", current, searchIndexVersion)
		// DROP + recreate so schema changes (e.g. new UNINDEXED columns) take
		// effect. A plain DELETE FROM would leave the old column layout intact
		// and cause subsequent INSERTs to fail silently.
		if err := db.Exec(`DROP TABLE IF EXISTS search_index`).Error; err != nil {
			return err
		}
		if err := createSearchIndexTable(db, false); err != nil {
			return err
		}
		if err := db.Exec(`UPDATE search_index_meta SET version = ? WHERE id = 1`, searchIndexVersion).Error; err != nil {
			return err
		}
	} else {
		// Fresh install or table already at current version.
		if err := createSearchIndexTable(db, true); err != nil {
			return err
		}
	}
	return nil
}

// backfillSearchIndex populates the FTS table from existing rows by invoking
// each model's AfterSave hook directly. Using the hooks keeps a single source
// of truth: whatever logic the hook applies at write time (joins, field
// shaping, language-aware labels) is exactly what gets written during the
// backfill.
//
// Per-entity guard: runs the backfill for any entity type missing from the
// index. This auto-heals installs where an earlier backfill partially failed
// (e.g. a SQL column reference against a field that did not exist).
func backfillSearchIndex(db *gorm.DB) {
	hasRows := func(t string) bool {
		var c int64
		db.Raw("SELECT count(*) FROM search_index WHERE entity_type = ?", t).Scan(&c)
		return c > 0
	}

	logged := false
	logOnce := func() {
		if !logged {
			log.Println("🔄 Backfilling search index...")
			logged = true
		}
	}

	// backfillEntity runs AfterSave for every row of a given entity type and
	// logs (but does not abort on) individual hook failures so a single bad
	// row cannot silently leave an entity type unindexed.
	backfillEntity := func(kind string, n int, hook func(i int) error) {
		var failed int
		for i := range n {
			if err := hook(i); err != nil {
				log.Printf("⚠️  search index backfill: %s[%d] hook error: %v", kind, i, err)
				failed++
			}
		}
		if failed > 0 {
			log.Printf("⚠️  search index backfill: %s completed with %d/%d errors", kind, failed, n)
		}
	}

	if !hasRows("expense") {
		logOnce()
		var rows []models.Expense
		db.Find(&rows)
		backfillEntity("expense", len(rows), func(i int) error { return rows[i].AfterSave(db) })
	}
	if !hasRows("bill") {
		logOnce()
		var rows []models.Bill
		db.Find(&rows)
		backfillEntity("bill", len(rows), func(i int) error { return rows[i].AfterSave(db) })
	}
	if !hasRows("project") {
		logOnce()
		var rows []models.Project
		db.Find(&rows)
		backfillEntity("project", len(rows), func(i int) error { return rows[i].AfterSave(db) })
	}
	if !hasRows("utility") {
		logOnce()
		var rows []models.Utility
		db.Find(&rows)
		backfillEntity("utility", len(rows), func(i int) error { return rows[i].AfterSave(db) })
	}

	if logged {
		log.Println("✅ Search index backfill completed")
	}
}
