package database

import (
	"strings"
	"testing"

	"gorm.io/gorm"
)

// An old type code in any column that stores one holds the server back until
// cmd/upgrade rewrites it, deleted rows included.
func TestPendingUpgrades_ReportsLegacyUtilityTypes(t *testing.T) {
	for _, tc := range UtilityTypeColumns {
		for old := range LegacyUtilityTypes {
			t.Run(tc[0]+"/"+old, func(t *testing.T) {
				db := newTestDB(t)
				if steps := PendingUpgrades(db); len(steps) != 0 {
					t.Fatalf("a fresh database reports %v", steps)
				}
				mustExecSQL(t, db, `INSERT INTO households (name) VALUES ('Home')`)
				mustExecSQL(t, db, `INSERT INTO users (email, password_hash, name) VALUES ('a@example.com', 'x', 'A')`)
				mustExecSQL(t, db, `INSERT INTO properties (household_id, user_id, name) VALUES (1, 1, 'Home')`)
				if tc[0] == "utilities" {
					mustExecSQL(t, db, `INSERT INTO utilities (user_id, property_id, type, provider, is_metered, deleted_at)
						VALUES (1, 1, ?, 'P', false, CURRENT_TIMESTAMP)`, old)
				} else {
					mustExecSQL(t, db, `INSERT INTO bill_templates (property_id, name, provider, utility_type) VALUES (1, 'T', 'P', ?)`, old)
				}
				steps := PendingUpgrades(db)
				if len(steps) != 1 || !strings.Contains(steps[0], "type codes") {
					t.Errorf("pending = %v, want the type codes step", steps)
				}
			})
		}
	}
}

func mustExecSQL(t *testing.T, db *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}
