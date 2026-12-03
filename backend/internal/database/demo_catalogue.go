package database

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/sgiraz/homelog/internal/models"
)

// The demo's authored sample content — names, providers, descriptions — lives
// in demo/<lang>.json, one household per language with native names
// rather than translated ones. demo.go keeps the structure: amounts, dates and
// relationships are the same in every language.
//
// It is not under locales/: scripts/sync-category-names.mjs regenerates that
// directory from scratch.
//
//go:embed demo/*.json
var demoFiles embed.FS

type demoUtility struct {
	Provider     string `json:"provider"`
	CustomerCode string `json:"customer_code"`
	ServiceCode  string `json:"service_code"`
}

type demoProject struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// demoCatalogue is one language's demo household. Every field must be set:
// TestDemoCatalogues fails on a missing or unknown key.
type demoCatalogue struct {
	Currency    string `json:"currency"`
	AccountName string `json:"account_name"`
	Address     string `json:"address"`
	Members     struct {
		Account string `json:"account"`
		Partner string `json:"partner"`
		Child   string `json:"child"`
	} `json:"members"`
	Utilities struct {
		Electricity demoUtility `json:"electricity"`
		Gas         demoUtility `json:"gas"`
		Water       demoUtility `json:"water"`
		Internet    demoUtility `json:"internet"`
	} `json:"utilities"`
	Communication struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	} `json:"communication"`
	Projects struct {
		Bathroom demoProject `json:"bathroom"`
		Holiday  demoProject `json:"holiday"`
	} `json:"projects"`
	Expenses struct {
		WeeklyGroceries string `json:"weekly_groceries"`
		DinnerOut       string `json:"dinner_out"`
		Fuel            string `json:"fuel"`
		Streaming       string `json:"streaming"`
		SchoolSupplies  string `json:"school_supplies"`
		Plumber         string `json:"plumber"`
		Supermarket     string `json:"supermarket"`
		Tiles           string `json:"tiles"`
		LabourDeposit   string `json:"labour_deposit"`
		HotelDeposit    string `json:"hotel_deposit"`
		HouseDeposit    string `json:"house_deposit"`
	} `json:"expenses"`
	Settlements struct {
		GroceriesShare    string `json:"groceries_share"`
		DepositInstalment string `json:"deposit_instalment"`
	} `json:"settlements"`
}

// DemoLanguages lists the languages the demo can be seeded in, sorted.
func DemoLanguages() []string {
	paths, _ := fs.Glob(demoFiles, "demo/*.json")
	langs := make([]string, 0, len(paths))
	for _, p := range paths {
		langs = append(langs, strings.TrimSuffix(strings.TrimPrefix(p, "demo/"), ".json"))
	}
	sort.Strings(langs)
	return langs
}

func loadDemoCatalogue(lang string) (demoCatalogue, error) {
	var c demoCatalogue
	raw, err := demoFiles.ReadFile("demo/" + lang + ".json")
	if err != nil {
		return c, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("demo/%s.json: %w", lang, err)
	}
	return c, nil
}

// demoLanguage is the language the demo is seeded in: DEMO_LANGUAGE when the
// demo has a catalogue for it, models.DefaultLanguage otherwise.
func demoLanguage() string {
	requested := os.Getenv("DEMO_LANGUAGE")
	if requested == "" {
		return models.DefaultLanguage
	}
	lang := models.NormalizeLanguage(requested)
	for _, l := range DemoLanguages() {
		if l == lang && strings.HasPrefix(strings.ToLower(requested), lang) {
			return lang
		}
	}
	log.Printf("⚠️  DEMO_LANGUAGE=%q has no demo dataset (available: %s): seeding %s",
		requested, strings.Join(DemoLanguages(), ", "), models.DefaultLanguage)
	return models.DefaultLanguage
}
