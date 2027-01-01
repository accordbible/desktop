package db

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/accordbible/desktop/internal/parser"
)

type ABEEntry struct {
	ID              string `json:"id"`
	Headword        string `json:"headword"`
	HeadwordEN      string `json:"headword_en"`
	Category        string `json:"category"`
	CategoryEN      string `json:"category_en"`
	IndexGroup      string `json:"index_group"` // "people" | "locations" | "topics"
	Tier            int    `json:"tier"`
	Lexeme          string `json:"lexeme"`
	Transliteration string `json:"transliteration"`
	Strongs         string `json:"strongs"`
	Meaning         string `json:"meaning"`
	FirstOcc        string `json:"first_occ"`
	Occurrences     int    `json:"occurrences"`
	Lat             string `json:"lat"`
	Lng             string `json:"lng"`
	RelCount        int    `json:"rel_count"`
	Passages        string `json:"passages"`
	PersonIDs       string `json:"person_ids"`
	ExlblIDs        string `json:"exlbl_ids"`
}

type ABEArticle struct {
	Entry ABEEntry `json:"entry"`
	HTML  string   `json:"html"`
	Lang  string   `json:"lang"`
}

type ABECategoryCount struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

var (
	abeNormRe = regexp.MustCompile(`[\s_\-–—'’` + "`" + `".,;:()\[\]/]+`)
	abeIDRe   = regexp.MustCompile(`(?i)^ABE\d{5}$`)
)

func normABEKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = abeNormRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func ABEIndexPath(dataDir string) string {
	return filepath.Join(dataDir, "encyclopedia", "abe_index.sqlite")
}

func ABEDataPath(dataDir, lang string) (string, string) {
	l := normVisualLang(lang)
	name := "ABE.data"
	switch l {
	case "tc":
		name = "ABE-TC.data"
	case "sc":
		name = "ABE-SC.data"
	}
	fp := filepath.Join(dataDir, "encyclopedia", name)
	if _, err := os.Stat(fp); err == nil {
		return fp, l
	}
	fallback := filepath.Join(dataDir, "encyclopedia", "ABE.data")
	if _, err := os.Stat(fallback); err == nil {
		return fallback, "en"
	}
	return "", l
}

func scanABEEntry(scan func(dest ...any) error, uiLang string) (ABEEntry, error) {
	var e ABEEntry
	var hwEN, hwTC, hwSC, catEN, catTC, catSC, meanEN, meanTC, meanSC, passEN, passTC, passSC string
	err := scan(
		&e.ID,
		&hwEN, &hwTC, &hwSC,
		&catEN, &catTC, &catSC,
		&e.IndexGroup, &e.Tier,
		&e.Lexeme, &e.Transliteration, &e.Strongs,
		&meanEN, &meanTC, &meanSC,
		&e.FirstOcc, &e.Occurrences,
		&e.Lat, &e.Lng, &e.RelCount,
		&passEN, &passTC, &passSC,
		&e.PersonIDs, &e.ExlblIDs,
	)
	if err != nil {
		return e, err
	}
	e.HeadwordEN = hwEN
	e.Headword = pickLangCol(uiLang, hwEN, hwTC, hwSC)
	e.CategoryEN = catEN
	e.Category = pickLangCol(uiLang, catEN, catTC, catSC)
	e.Meaning = pickLangCol(uiLang, meanEN, meanTC, meanSC)
	e.Passages = pickLangCol(uiLang, passEN, passTC, passSC)
	return e, nil
}

const abeEntryCols = `e.id, e.headword_en, e.headword_tc, e.headword_sc,
	e.category_en, e.category_tc, e.category_sc,
	e.index_group, e.tier,
	e.lexeme, e.transliteration, e.strongs,
	e.meaning_en, e.meaning_tc, e.meaning_sc,
	e.first_occ, e.occurrences,
	e.lat, e.lng, e.rel_count,
	e.passages_en, e.passages_tc, e.passages_sc,
	e.person_ids, e.exlbl_ids`

func ListABECategories(dataDir, uiLang string) []ABECategoryCount {
	out := []ABECategoryCount{}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	rows, err := conn.Query(
		`SELECT category_en, category_tc, category_sc, COUNT(*) AS cnt
		 FROM entries GROUP BY category_en ORDER BY cnt DESC`,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var en, tc, sc string
		var cnt int
		if err := rows.Scan(&en, &tc, &sc, &cnt); err == nil {
			out = append(out, ABECategoryCount{
				Key:   en,
				Label: pickLangCol(uiLang, en, tc, sc),
				Count: cnt,
			})
		}
	}
	return out
}

func ResolveABEID(dataDir, query string) string {
	q := strings.TrimSpace(query)
	if q == "" {
		return ""
	}
	// Strip legacy "TABLE:::Key" prefix if present (e.g. "ABE-TC:::亞伯拉罕" or "ISB:::Abraham")
	if idx := strings.Index(q, ":::"); idx >= 0 {
		q = strings.TrimSpace(q[idx+3:])
	}
	if abeIDRe.MatchString(q) {
		return strings.ToUpper(q)
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return ""
	}
	// 1. Legacy ID crosswalk (BL*, BP*, H*, G*)
	upper := strings.ToUpper(q)
	var id string
	if err := conn.QueryRow(`SELECT abe_id FROM legacy_map WHERE legacy_id = ? LIMIT 1`, upper).Scan(&id); err == nil && id != "" {
		return id
	}
	// 2. Exact normalized headword / alias match
	nk := normABEKey(q)
	if nk != "" {
		if err := conn.QueryRow(
			`SELECT a.abe_id FROM aliases a JOIN entries e ON a.abe_id = e.id
			 WHERE a.norm_key = ? ORDER BY a.is_alias ASC, e.tier ASC, e.occurrences DESC LIMIT 1`,
			nk,
		).Scan(&id); err == nil && id != "" {
			return id
		}
	}
	return ""
}

func SearchABE(dataDir, uiLang, query, category string, flagshipOnly bool, offset, limit int) []ABEEntry {
	out := []ABEEntry{}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	if limit <= 0 || limit > 250 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	q := strings.TrimSpace(query)
	if idx := strings.Index(q, ":::"); idx >= 0 {
		q = strings.TrimSpace(q[idx+3:])
	}
	cat := strings.TrimSpace(category)

	if q == "" {
		sqlQ := `SELECT ` + abeEntryCols + ` FROM entries e WHERE 1=1`
		var args []any
		if cat != "" {
			sqlQ += ` AND e.category_en = ?`
			args = append(args, cat)
		}
		if flagshipOnly {
			sqlQ += ` AND e.tier = 1`
		}
		sqlQ += ` ORDER BY e.tier ASC, e.occurrences DESC, e.sort_order ASC LIMIT ? OFFSET ?`
		args = append(args, limit, offset)
		rows, err := conn.Query(sqlQ, args...)
		if err != nil {
			return out
		}
		defer rows.Close()
		for rows.Next() {
			if e, err := scanABEEntry(rows.Scan, uiLang); err == nil {
				out = append(out, e)
			}
		}
		return out
	}

	// Direct ID or legacy ID lookup first
	if abeIDRe.MatchString(q) {
		rows, err := conn.Query(`SELECT `+abeEntryCols+` FROM entries e WHERE e.id = ? LIMIT 1`, strings.ToUpper(q))
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				if e, err := scanABEEntry(rows.Scan, uiLang); err == nil {
					out = append(out, e)
				}
			}
		}
		return out
	}

	upper := strings.ToUpper(q)
	if strings.HasPrefix(upper, "ABHL") || strings.HasPrefix(upper, "ABGL") || strings.HasPrefix(upper, "BL") || strings.HasPrefix(upper, "BP") || strings.HasPrefix(upper, "H") || strings.HasPrefix(upper, "G") {
		rows, err := conn.Query(
			`SELECT DISTINCT `+abeEntryCols+` FROM legacy_map lm JOIN entries e ON lm.abe_id = e.id
			 WHERE lm.legacy_id = ? ORDER BY e.tier ASC, e.occurrences DESC LIMIT ?`,
			upper, limit,
		)
		if err == nil {
			for rows.Next() {
				if e, err := scanABEEntry(rows.Scan, uiLang); err == nil {
					out = append(out, e)
				}
			}
			rows.Close()
			if len(out) > 0 {
				return out
			}
		}
	}

	nk := normABEKey(q)
	likePrefix := nk + "%"
	likeSub := "%" + nk + "%"
	likeRaw := "%" + q + "%"

	sqlQ := `SELECT ` + abeEntryCols + `,
	         MIN(CASE
	             WHEN a.norm_key = ? AND a.is_alias = 0 THEN 0
	             WHEN a.norm_key = ? THEN 1
	             WHEN a.norm_key LIKE ? AND a.is_alias = 0 THEN 2
	             WHEN a.norm_key LIKE ? THEN 3
	             ELSE 4
	         END) AS rank
	         FROM entries e
	         LEFT JOIN aliases a ON a.abe_id = e.id
	         WHERE (a.norm_key LIKE ? OR e.headword_en LIKE ? OR e.headword_tc LIKE ? OR e.headword_sc LIKE ? OR e.meaning_en LIKE ? OR e.meaning_tc LIKE ?)`
	args := []any{nk, nk, likePrefix, likePrefix, likeSub, likeRaw, likeRaw, likeRaw, likeRaw, likeRaw}
	if cat != "" {
		sqlQ += ` AND e.category_en = ?`
		args = append(args, cat)
	}
	if flagshipOnly {
		sqlQ += ` AND e.tier = 1`
	}
	sqlQ += ` GROUP BY e.id ORDER BY rank ASC, e.tier ASC, e.occurrences DESC, e.sort_order ASC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := conn.Query(sqlQ, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var e ABEEntry
		var hwEN, hwTC, hwSC, catEN, catTC, catSC, meanEN, meanTC, meanSC, passEN, passTC, passSC string
		var rank int
		if err := rows.Scan(
			&e.ID,
			&hwEN, &hwTC, &hwSC,
			&catEN, &catTC, &catSC,
			&e.IndexGroup, &e.Tier,
			&e.Lexeme, &e.Transliteration, &e.Strongs,
			&meanEN, &meanTC, &meanSC,
			&e.FirstOcc, &e.Occurrences,
			&e.Lat, &e.Lng, &e.RelCount,
			&passEN, &passTC, &passSC,
			&e.PersonIDs, &e.ExlblIDs,
			&rank,
		); err == nil {
			e.HeadwordEN = hwEN
			e.Headword = pickLangCol(uiLang, hwEN, hwTC, hwSC)
			e.CategoryEN = catEN
			e.Category = pickLangCol(uiLang, catEN, catTC, catSC)
			e.Meaning = pickLangCol(uiLang, meanEN, meanTC, meanSC)
			e.Passages = pickLangCol(uiLang, passEN, passTC, passSC)
			out = append(out, e)
		}
	}
	return out
}

func FetchABEArticle(dataDir, uiLang, articleLang, idOrQuery string) *ABEArticle {
	id := ResolveABEID(dataDir, idOrQuery)
	if id == "" {
		hits := SearchABE(dataDir, uiLang, idOrQuery, "", false, 0, 1)
		if len(hits) == 0 {
			return nil
		}
		id = hits[0].ID
	}
	idxConn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return nil
	}
	row := idxConn.QueryRow(`SELECT `+abeEntryCols+` FROM entries e WHERE e.id = ? LIMIT 1`, id)
	entry, err := scanABEEntry(row.Scan, uiLang)
	if err != nil {
		return nil
	}
	if articleLang == "" {
		articleLang = uiLang
	}
	dataPath, resolvedLang := ABEDataPath(dataDir, articleLang)
	if dataPath == "" {
		return nil
	}
	dataConn, err := OpenReadOnly(dataPath)
	if err != nil {
		return nil
	}
	var html string
	if err := dataConn.QueryRow(`SELECT content FROM ABE WHERE path = ? LIMIT 1`, id).Scan(&html); err != nil {
		return nil
	}
	html = linkABEContent(html, resolvedLang)
	return &ABEArticle{
		Entry: entry,
		HTML:  html,
		Lang:  resolvedLang,
	}
}

func linkABEContent(html, resolvedLang string) string {
	pLang := "eng"
	if resolvedLang == "tc" || resolvedLang == "sc" {
		pLang = resolvedLang
	}
	html = parser.NewVerseParser(pLang).ParseText(html)
	html = linkCitationContinuations(html)
	html = rewriteLinkEvents(html)
	return html
}

// FindABEByScope returns Encyclopedia entries touching a verse (v > 0), chapter (c > 0), or book (b > 0),
// grouped cleanly into "people", "locations", and "topics" (Tier 1 Flagship first).
func FindABEByScope(dataDir, uiLang string, b, c, v int) map[string][]ABEEntry {
	out := map[string][]ABEEntry{
		"people":    {},
		"locations": {},
		"topics":    {},
	}
	if b <= 0 {
		return out
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	where := "vi.book = ?"
	args := []any{b}
	limit := 180
	if c > 0 {
		where += " AND vi.chapter = ?"
		args = append(args, c)
		limit = 250
	}
	if v > 0 {
		where += " AND vi.verse = ?"
		args = append(args, v)
		limit = 250
	}
	rows, err := conn.Query(
		`SELECT DISTINCT `+abeEntryCols+`
		 FROM verse_index vi JOIN entries e ON vi.abe_id = e.id
		 WHERE `+where+`
		 ORDER BY e.tier ASC, e.occurrences DESC, e.sort_order ASC
		 LIMIT ?`,
		append(args, limit)...,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		if e, err := scanABEEntry(rows.Scan, uiLang); err == nil {
			grp := e.IndexGroup
			if grp != "people" && grp != "locations" {
				grp = "topics"
			}
			out[grp] = append(out[grp], e)
		}
	}
	return out
}
