package db

import (
	"os"
	"path/filepath"
	"strings"
)

// LookupConcordance looks up an English or Chinese word/phrase in
// <dataDir>/concordance/ABT*.concordance, skipping the "info" row.
// lang may be "en"/"eng", "tc", or "sc".
func LookupConcordance(dataDir, lang, word string) string {
	word = strings.TrimSpace(word)
	if word == "" || strings.EqualFold(word, "info") || dataDir == "" {
		return ""
	}
	var candidates []string
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "tc", "zh-hant", "zh_hant", "traditional":
		candidates = []string{"ABT-TC.concordance", "ABT-SC.concordance"}
	case "sc", "zh-hans", "zh_hans", "simplified":
		candidates = []string{"ABT-SC.concordance", "ABT-TC.concordance"}
	default:
		candidates = []string{"ABT.concordance"}
	}
	for _, name := range candidates {
		fp := filepath.Join(dataDir, "concordance", name)
		if _, err := os.Stat(fp); err != nil {
			continue
		}
		conn, err := OpenReadOnly(fp)
		if err != nil {
			continue
		}
		var def string
		err = conn.QueryRow(
			`SELECT Definition FROM Lexicon WHERE lower(Topic) = lower(?) AND lower(Topic) != 'info' LIMIT 1`,
			word,
		).Scan(&def)
		if err == nil && strings.TrimSpace(def) != "" {
			return def
		}
	}
	return ""
}
