package database

import "testing"

// A table that no model declares any more is dropped on startup, not left
// behind for every install to carry.
func TestAutoMigrate_DropsRetiredTables(t *testing.T) {
	db := newTestDB(t)
	for _, table := range []string{"applied_migrations", "contract_templates"} {
		if err := db.Exec("CREATE TABLE " + table + " (id integer PRIMARY KEY)").Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"applied_migrations", "contract_templates"} {
		if db.Migrator().HasTable(table) {
			t.Errorf("%s survived the startup migration", table)
		}
	}
}
