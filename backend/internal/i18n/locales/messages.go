// Package locales loads the server catalogues without depending on models.
// Both localized messages and the search index use these translations.
package locales

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed *.json
var localeFiles embed.FS

// Messages maps languages to message IDs and their translations.
// The embedded catalogues are shared by all callers and must be treated as read-only.
var Messages = loadMessages()

func loadMessages() map[string]map[string]string {
	entries, err := fs.Glob(localeFiles, "*.json")
	if err != nil {
		panic(fmt.Sprintf("i18n: %v", err))
	}
	out := make(map[string]map[string]string, len(entries))
	for _, path := range entries {
		lang := strings.TrimSuffix(path, ".json")
		raw, err := localeFiles.ReadFile(path)
		if err != nil {
			panic(fmt.Sprintf("i18n %s: %v", path, err))
		}
		var byID map[string]string
		if err := json.Unmarshal(raw, &byID); err != nil {
			panic(fmt.Sprintf("i18n %s: %v", path, err))
		}
		out[lang] = byID
	}
	if len(out["en"]) == 0 {
		panic("i18n: no English messages embedded — there is nothing to fall back to")
	}
	return out
}
