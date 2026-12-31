package database

import (
	"testing"

	"github.com/sgiraz/homelog/internal/i18n"
	"github.com/sgiraz/homelog/internal/models"
)

func TestUtilitySearchAcrossLanguages(t *testing.T) {
	db := newTestDB(t)
	user := models.User{Name: "Owner"}
	create(t, db, &user)
	home := models.Property{UserID: user.ID, Household: &models.Household{Name: "Home"}, Name: "Home"}
	create(t, db, &home)

	check := func(u models.Utility, term string, want int) {
		t.Helper()
		var got int
		if err := db.Raw(`SELECT count(*) FROM search_index
			WHERE entity_type = 'utility' AND entity_id = ? AND search_index MATCH ?`, u.ID, term).Scan(&got).Error; err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: searching for %q matched %d rows, want %d", u.Type, term, got, want)
		}
	}

	for kind := range models.MeteredByType {
		u := models.Utility{UserID: user.ID, PropertyID: home.ID, Type: kind, Provider: "Provider"}
		create(t, db, &u)
		for _, lang := range i18n.Languages() {
			check(u, i18n.UtilityType(lang, kind), 1)
		}
	}

	u := models.Utility{UserID: user.ID, PropertyID: home.ID, Type: "electricity", Provider: "Provider"}
	create(t, db, &u)
	check(u, "elettrica", 1)
	check(u, "power", 1)
	u.Type = "waste"
	if err := db.Save(&u).Error; err != nil {
		t.Fatal(err)
	}
	check(u, "Strom", 0)
	check(u, "TARI", 1)
	check(u, "Müll", 1)
	check(u, "Abfall", 1)

	// A v6 index already contains utility rows, so a backfill alone would skip them.
	if err := db.Exec("UPDATE search_index SET keywords = 'rifiuti tari' WHERE entity_type = 'utility' AND entity_id = ?", u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE search_index_meta SET version = 6 WHERE id = 1").Error; err != nil {
		t.Fatal(err)
	}
	check(u, "Müll", 0)
	if err := AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	check(u, "Müll", 1)
	check(u, "TARI", 1)
}
