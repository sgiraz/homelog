package database

import "gorm.io/gorm"

// LegacyUtilityTypes maps the service type codes older databases stored to the
// current ones. cmd/upgrade rewrites them; the server refuses to start while
// any is left.
var LegacyUtilityTypes = map[string]string{
	"affitto": "rent",
	"mutuo":   "mortgage",
}

// UtilityTypeColumns are the columns that store a service type code.
var UtilityTypeColumns = [][2]string{
	{"utilities", "type"},
	{"bill_templates", "utility_type"},
}

func hasLegacyUtilityTypes(db *gorm.DB) bool {
	legacy := make([]string, 0, len(LegacyUtilityTypes))
	for old := range LegacyUtilityTypes {
		legacy = append(legacy, old)
	}
	for _, tc := range UtilityTypeColumns {
		if !db.Migrator().HasTable(tc[0]) {
			continue
		}
		var n int64
		db.Table(tc[0]).Where(tc[1]+" IN ?", legacy).Count(&n)
		if n > 0 {
			return true
		}
	}
	return false
}
