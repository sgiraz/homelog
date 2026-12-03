package database

import (
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/sgiraz/homelog/internal/models"
)

// emptyFields names every string field of v left empty, by its JSON path.
func emptyFields(v reflect.Value, path string) []string {
	switch v.Kind() {
	case reflect.String:
		if v.String() == "" {
			return []string{path}
		}
	case reflect.Struct:
		var out []string
		for i := range v.NumField() {
			out = append(out, emptyFields(v.Field(i), path+"."+v.Type().Field(i).Tag.Get("json"))...)
		}
		return out
	}
	return nil
}

// Every demo catalogue is complete, in a language the app supports, and bills
// in an ISO currency. A missing key would seed an empty name; an unknown one
// is a typo that leaves the real key empty.
func TestDemoCatalogues(t *testing.T) {
	langs := DemoLanguages()
	if !slices.Contains(langs, models.DefaultLanguage) {
		t.Fatalf("no demo catalogue for %s, the fallback language", models.DefaultLanguage)
	}
	iso := regexp.MustCompile(`^[A-Z]{3}$`)
	for _, lang := range langs {
		if !models.SupportedLanguages[lang] {
			t.Errorf("demo/%s.json: %s is not a supported language", lang, lang)
		}
		c, err := loadDemoCatalogue(lang)
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		for _, f := range emptyFields(reflect.ValueOf(c), lang) {
			t.Errorf("demo/%s.json: %s is empty", lang, f)
		}
		if !iso.MatchString(c.Currency) {
			t.Errorf("demo/%s.json: currency %q is not an ISO 4217 code", lang, c.Currency)
		}
	}
}

func TestDemoLanguage(t *testing.T) {
	for requested, want := range map[string]string{
		"":      models.DefaultLanguage,
		"it":    "it",
		"it-IT": "it",
		"DE":    "de",
		"fr":    models.DefaultLanguage, // no catalogue: never mistaken for the fallback silently
		"xx":    models.DefaultLanguage,
	} {
		t.Setenv("DEMO_LANGUAGE", requested)
		if got := demoLanguage(); got != want {
			t.Errorf("DEMO_LANGUAGE=%q → %q, want %q", requested, got, want)
		}
	}
}

// The demo is seeded in every language it has a catalogue for, and the demo
// account reads it in that language and currency.
func TestResetDemoData_SeedsEachLanguage(t *testing.T) {
	for _, lang := range DemoLanguages() {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("DEMO_LANGUAGE", lang)
			db := newTestDB(t)
			if err := ResetDemoData(db); err != nil {
				t.Fatalf("ResetDemoData: %v", err)
			}
			c, err := loadDemoCatalogue(lang)
			if err != nil {
				t.Fatal(err)
			}
			var user models.User
			db.Where("email = ?", DemoEmail).First(&user)
			if user.Name != c.AccountName {
				t.Errorf("account name = %q, want %q", user.Name, c.AccountName)
			}
			var settings models.UserSettings
			db.Where("user_id = ?", user.ID).First(&settings)
			if settings.Language != lang || settings.Currency != c.Currency {
				t.Errorf("settings = %s/%s, want %s/%s", settings.Language, settings.Currency, lang, c.Currency)
			}
			var members []string
			db.Model(&models.HouseholdMember{}).Order("id").Pluck("name", &members)
			want := []string{c.Members.Account, c.Members.Partner, c.Members.Child}
			if !slices.Equal(members, want) {
				t.Errorf("members = %v, want %v", members, want)
			}
		})
	}
}
