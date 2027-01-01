package db

import (
	"database/sql"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

type WordStudyCount struct {
	Label   string  `json:"label"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

type WordStudyEquivalent struct {
	Language     string `json:"language"` // "hebrew" or "greek"
	Word         string `json:"word"`
	Lexeme       string `json:"lexeme,omitempty"`
	Gloss        string `json:"gloss,omitempty"`
	LexicalEntry string `json:"lexicalEntry,omitempty"`
	Count        int    `json:"count"`
}

type WordStudyBookCount struct {
	Book  int `json:"book"`
	Count int `json:"count"`
}

type WordStudyCandidate struct {
	ID       string `json:"id"`
	Language string `json:"language"` // "hebrew" or "greek"
	Lexeme   string `json:"lexeme"`
	Gloss    string `json:"gloss,omitempty"`
	Count    int    `json:"count"`
}

type WordStudyReport struct {
	Query           string                `json:"query"`
	Lang            string                `json:"lang,omitempty"` // "en", "tc", "sc"
	Language        string                `json:"language"`       // "hebrew" or "greek"
	Lexeme          string                `json:"lexeme"`
	Transliteration string                `json:"transliteration,omitempty"`
	Pronunciation   string                `json:"pronunciation,omitempty"`
	Gloss           string                `json:"gloss,omitempty"`
	ChineseGloss    string                `json:"chineseGloss,omitempty"`
	LexicalIDs      []string              `json:"lexicalIds,omitempty"`
	PrimaryID       string                `json:"primaryId,omitempty"`
	TotalCount      int                   `json:"totalCount"`
	OTCount         int                   `json:"otCount"`
	NTCount         int                   `json:"ntCount"`
	LXXCount        int                   `json:"lxxCount"`
	Translations    []WordStudyCount      `json:"translations"`
	Morphologies    []WordStudyCount      `json:"morphologies"`
	Books           []WordStudyBookCount  `json:"books"`
	Equivalents     []WordStudyEquivalent `json:"equivalents,omitempty"`
	Candidates      []WordStudyCandidate  `json:"candidates,omitempty"`
	Missing         bool                  `json:"missing,omitempty"`
}

func normalizeStudyLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "tc", "zh-tw", "zh_tw", "zh-hant":
		return "tc"
	case "sc", "zh-cn", "zh_cn", "zh-hans":
		return "sc"
	default:
		return "en"
	}
}

func hasCJKRunes(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func morphTableCols(conn *sql.DB) map[string]bool {
	cols := map[string]bool{}
	rows, err := conn.Query("PRAGMA table_info(morphology)")
	if err != nil {
		return cols
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			cols[name] = true
		}
	}
	return cols
}

func colExpr(cols map[string]bool, name string) string {
	if cols[name] {
		return fmt.Sprintf("COALESCE(%s,'')", name)
	}
	return "''"
}

func pickLocalizedRendering(lang, inter, gloss, interTC, glossTC, interSC, glossSC string) string {
	switch lang {
	case "tc":
		for _, v := range []string{interTC, glossTC, inter, gloss} {
			if r := cleanRendering(v); r != "" {
				return r
			}
		}
	case "sc":
		for _, v := range []string{interSC, glossSC, inter, gloss} {
			if r := cleanRendering(v); r != "" {
				return r
			}
		}
	default:
		for _, v := range []string{inter, gloss} {
			if r := cleanRendering(v); r != "" {
				return r
			}
		}
	}
	return ""
}

func cleanRendering(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.Trim(s, "‘’“”\"'.,;:!?()[]{}—–-")
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "+" {
		return ""
	}
	// Strip leading/trailing bracketed helper prefixes like "+[your] "
	s = strings.ReplaceAll(s, "+[", "[")
	return strings.TrimSpace(s)
}

func isLexicalCode(s string) bool {
	if len(s) < 2 {
		return false
	}
	up := strings.ToUpper(s)
	if strings.HasPrefix(up, "ABHL") || strings.HasPrefix(up, "ABGL") {
		rest := up[4:]
		if len(rest) == 0 || !unicode.IsDigit(rune(rest[0])) {
			return false
		}
		for _, r := range rest {
			if !unicode.IsDigit(r) && !unicode.IsLetter(r) {
				return false
			}
		}
		return true
	}
	c := rune(up[0])
	if c != 'H' && c != 'G' && c != 'E' && c != 'L' {
		return false
	}
	for _, r := range up[1:] {
		if !unicode.IsDigit(r) && !unicode.IsLetter(r) {
			return false
		}
	}
	return unicode.IsDigit(rune(up[1]))
}

// GetWordStudy builds a comprehensive original-language Word Study report using English defaults.
func GetWordStudy(morphPath, lxxPath, mapPath, rawQuery string) (WordStudyReport, error) {
	return GetWordStudyLang(morphPath, lxxPath, mapPath, rawQuery, "en")
}

// GetWordStudyLang builds a comprehensive trilingual Word Study report
// (translation breakdown, book distribution, morphology forms, MT<->LXX equivalents, and EN/ZH candidate lemmas)
// from morphology.sqlite, morphologyLXX.sqlite, and mapping_BHSA_LXX.sqlite.
func GetWordStudyLang(morphPath, lxxPath, mapPath, rawQuery, lang string) (WordStudyReport, error) {
	q := strings.TrimSpace(rawQuery)
	normLang := normalizeStudyLang(lang)
	rep := WordStudyReport{
		Query:        q,
		Lang:         normLang,
		Translations: []WordStudyCount{},
		Morphologies: []WordStudyCount{},
		Books:        []WordStudyBookCount{},
		Equivalents:  []WordStudyEquivalent{},
		Candidates:   []WordStudyCandidate{},
	}
	if q == "" {
		return rep, nil
	}
	if morphPath == "" {
		rep.Missing = true
		return rep, nil
	}
	if _, err := os.Stat(morphPath); err != nil {
		rep.Missing = true
		return rep, nil
	}

	// Resolve target lexical ID:
	// 1) Explicit lexical ID (ABHL/ABGL/H/G/E/L)
	// 2) Hebrew/Greek word via LookupOriginalWord
	// 3) English or Chinese word via candidate lemma lookup
	targetID := ""
	if isLexicalCode(q) {
		targetID = strings.ToUpper(q)
	} else if DetectOriginalLanguage(q) != "" {
		if orig, err := LookupOriginalWord(morphPath, lxxPath, q); err == nil && len(orig.Entries) > 0 {
			for _, id := range orig.Entries[0].LexicalIDs {
				if strings.HasPrefix(id, "ABHL") || strings.HasPrefix(id, "ABGL") || strings.HasPrefix(id, "H") || strings.HasPrefix(id, "G") {
					targetID = id
					break
				}
			}
			if targetID == "" && len(orig.Entries[0].LexicalIDs) > 0 {
				targetID = orig.Entries[0].LexicalIDs[0]
			}
			rep.Language = orig.Entries[0].Language
			rep.Lexeme = orig.Entries[0].Lexeme
		}
	} else {
		cands := lookupWordStudyCandidates(morphPath, lxxPath, q, normLang)
		rep.Candidates = cands
		if len(cands) > 0 {
			targetID = cands[0].ID
			rep.Language = cands[0].Language
			rep.Lexeme = cands[0].Lexeme
		}
	}
	if targetID == "" {
		return rep, nil
	}
	rep.PrimaryID = targetID
	if rep.Language == "" {
		if strings.HasPrefix(targetID, "H") || strings.HasPrefix(targetID, "E") || strings.HasPrefix(targetID, "ABHL") {
			rep.Language = "hebrew"
		} else {
			rep.Language = "greek"
		}
	}

	conn, err := OpenReadOnly(morphPath)
	if err != nil {
		return rep, err
	}
	mCols := morphTableCols(conn)

	transCounts := map[string]int{}
	morphCounts := map[string]int{}
	bookCounts := map[int]int{}
	lexIDSeen := map[string]bool{}
	var wordIDs []int

	whereMorph := "WHERE LexicalEntry = ?"
	morphArgs := []any{targetID}
	if (strings.HasPrefix(targetID, "H") || strings.HasPrefix(targetID, "G")) && mCols["eStrongContextSpecific"] {
		whereMorph = "WHERE LexicalEntry = ? OR eStrongContextSpecific = ?"
		morphArgs = []any{targetID, targetID}
	}
	morphSQL := fmt.Sprintf(
		`SELECT WordID, Book, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
		 FROM morphology
		 %s`,
		colExpr(mCols, "Lexeme"),
		colExpr(mCols, "Transliteration"),
		colExpr(mCols, "Pronunciation"),
		colExpr(mCols, "Gloss"),
		colExpr(mCols, "Interlinear"),
		colExpr(mCols, "Gloss_TC"),
		colExpr(mCols, "Interlinear_TC"),
		colExpr(mCols, "Gloss_SC"),
		colExpr(mCols, "Interlinear_SC"),
		colExpr(mCols, "Morphology"),
		colExpr(mCols, "LexicalEntry"),
		whereMorph,
	)
	rows, err := conn.Query(morphSQL, morphArgs...)
	if err == nil {
		for rows.Next() {
			var wordID, book int
			var lexeme, translit, pron, gloss, interlinear, glossTC, interTC, glossSC, interSC, morph, lexEntry string
			if err := rows.Scan(&wordID, &book, &lexeme, &translit, &pron, &gloss, &interlinear, &glossTC, &interTC, &glossSC, &interSC, &morph, &lexEntry); err != nil {
				continue
			}
			ids := parseLexicalIDs(lexEntry)
			if len(morphArgs) == 1 {
				matched := false
				for _, id := range ids {
					if strings.EqualFold(id, targetID) {
						matched = true
						break
					}
				}
				if !matched {
					continue
				}
			}
			rep.TotalCount++
			if book >= 1 && book <= 39 {
				rep.OTCount++
			} else if book >= 40 && book <= 66 {
				rep.NTCount++
			}
			bookCounts[book]++
			if len(wordIDs) < 2000 {
				wordIDs = append(wordIDs, wordID)
			}
			if rep.Lexeme == "" && strings.TrimSpace(lexeme) != "" {
				rep.Lexeme = strings.TrimSpace(lexeme)
			}
			if rep.Transliteration == "" && strings.TrimSpace(translit) != "" {
				rep.Transliteration = strings.TrimSpace(translit)
			}
			if rep.Pronunciation == "" && strings.TrimSpace(pron) != "" {
				rep.Pronunciation = strings.TrimSpace(pron)
			}
			if rep.Gloss == "" && strings.TrimSpace(gloss) != "" {
				rep.Gloss = strings.TrimSpace(gloss)
			}
			if rep.ChineseGloss == "" {
				zh := glossTC
				if normLang == "sc" && strings.TrimSpace(glossSC) != "" {
					zh = glossSC
				}
				if strings.TrimSpace(zh) == "" {
					zh = interTC
					if normLang == "sc" && strings.TrimSpace(interSC) != "" {
						zh = interSC
					}
				}
				if strings.TrimSpace(zh) != "" {
					rep.ChineseGloss = strings.TrimSpace(zh)
				}
			}
			for _, id := range ids {
				if !lexIDSeen[id] {
					lexIDSeen[id] = true
					rep.LexicalIDs = append(rep.LexicalIDs, id)
				}
			}
			if render := pickLocalizedRendering(normLang, interlinear, gloss, interTC, glossTC, interSC, glossSC); render != "" {
				key := render
				if normLang == "en" {
					key = strings.ToLower(render)
				}
				transCounts[key]++
			}
			if m := cleanMorphText(morph); m != "" {
				morphCounts[m]++
			}
		}
		rows.Close()
	}

	// Also query morphologyLXX.sqlite for Greek lemmas (main edition only to avoid double-counting alternate texts).
	var lxxWordIDs []int
	if rep.Language == "greek" && lxxPath != "" {
		if _, err := os.Stat(lxxPath); err == nil {
			if lxxConn, err := OpenReadOnly(lxxPath); err == nil {
				lCols := morphTableCols(lxxConn)
				sourceFilter := ""
				if lCols["Source"] {
					sourceFilter = ` AND (Source = 'main' OR Source IS NULL OR Source = '')`
				}
				whereLXX := "WHERE LexicalEntry = ?"
				lxxArgs := []any{targetID}
				if strings.HasPrefix(targetID, "G") && lCols["eStrongContextSpecific"] {
					whereLXX = "WHERE (LexicalEntry = ? OR eStrongContextSpecific = ?)"
					lxxArgs = []any{targetID, targetID}
				}
				lxxSQL := fmt.Sprintf(
					`SELECT WordID, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
					 FROM morphology
					 %s%s`,
					colExpr(lCols, "Lexeme"),
					colExpr(lCols, "Transliteration"),
					colExpr(lCols, "Pronunciation"),
					colExpr(lCols, "Gloss"),
					colExpr(lCols, "Interlinear"),
					colExpr(lCols, "Gloss_TC"),
					colExpr(lCols, "Interlinear_TC"),
					colExpr(lCols, "Gloss_SC"),
					colExpr(lCols, "Interlinear_SC"),
					colExpr(lCols, "Morphology"),
					colExpr(lCols, "LexicalEntry"),
					whereLXX,
					sourceFilter,
				)
				lrows, err := lxxConn.Query(lxxSQL, lxxArgs...)
				if err == nil {
					for lrows.Next() {
						var wid int
						var lexeme, translit, pron, gloss, interlinear, glossTC, interTC, glossSC, interSC, morph, lexEntry string
						if err := lrows.Scan(&wid, &lexeme, &translit, &pron, &gloss, &interlinear, &glossTC, &interTC, &glossSC, &interSC, &morph, &lexEntry); err != nil {
							continue
						}
						ids := parseLexicalIDs(lexEntry)
						if len(lxxArgs) == 1 {
							matched := false
							for _, id := range ids {
								if strings.EqualFold(id, targetID) {
									matched = true
									break
								}
							}
							if !matched {
								continue
							}
						}
						rep.LXXCount++
						if len(lxxWordIDs) < 2000 {
							lxxWordIDs = append(lxxWordIDs, wid)
						}
						if rep.Lexeme == "" && strings.TrimSpace(lexeme) != "" {
							rep.Lexeme = strings.TrimSpace(lexeme)
						}
						if rep.Transliteration == "" && strings.TrimSpace(translit) != "" {
							rep.Transliteration = strings.TrimSpace(translit)
						}
						if rep.Pronunciation == "" && strings.TrimSpace(pron) != "" {
							rep.Pronunciation = strings.TrimSpace(pron)
						}
						if rep.Gloss == "" {
							g := strings.TrimSpace(gloss)
							if g == "" {
								g = strings.TrimSpace(interlinear)
							}
							if g != "" {
								rep.Gloss = g
							}
						}
						if rep.ChineseGloss == "" {
							zh := glossTC
							if normLang == "sc" && strings.TrimSpace(glossSC) != "" {
								zh = glossSC
							}
							if strings.TrimSpace(zh) == "" {
								zh = interTC
								if normLang == "sc" && strings.TrimSpace(interSC) != "" {
									zh = interSC
								}
							}
							if strings.TrimSpace(zh) != "" {
								rep.ChineseGloss = strings.TrimSpace(zh)
							}
						}
						for _, id := range ids {
							if !lexIDSeen[id] {
								lexIDSeen[id] = true
								rep.LexicalIDs = append(rep.LexicalIDs, id)
							}
						}
						if rep.NTCount == 0 {
							if render := pickLocalizedRendering(normLang, interlinear, gloss, interTC, glossTC, interSC, glossSC); render != "" {
								key := render
								if normLang == "en" {
									key = strings.ToLower(render)
								}
								transCounts[key]++
							}
							if m := cleanMorphText(morph); m != "" {
								morphCounts[m]++
							}
						}
					}
					lrows.Close()
				}
			}
		}
	}

	// Build sorted Translation Breakdown (top 15)
	totalRender := 0
	for _, c := range transCounts {
		totalRender += c
	}
	rep.Translations = topWordStudyCounts(transCounts, totalRender, 15)

	// Build sorted Morphology Breakdown (top 10)
	totalMorph := 0
	for _, c := range morphCounts {
		totalMorph += c
	}
	rep.Morphologies = topWordStudyCounts(morphCounts, totalMorph, 10)

	// Build sorted Book Distribution
	for b, c := range bookCounts {
		if b > 0 && c > 0 {
			rep.Books = append(rep.Books, WordStudyBookCount{Book: b, Count: c})
		}
	}
	sort.Slice(rep.Books, func(i, j int) bool { return rep.Books[i].Book < rep.Books[j].Book })

	// Compute MT <-> LXX Equivalents via mapping_BHSA_LXX.sqlite
	if mapPath != "" {
		if _, err := os.Stat(mapPath); err == nil {
			if rep.Language == "hebrew" && len(wordIDs) > 0 {
				rep.Equivalents = queryMTToLXXEquivalents(mapPath, lxxPath, wordIDs, normLang)
			} else if rep.Language == "greek" && len(lxxWordIDs) > 0 {
				rep.Equivalents = queryLXXToMTEquivalents(mapPath, morphPath, lxxWordIDs, normLang)
			}
		}
	}

	return rep, nil
}

// lookupWordStudyCandidates resolves an English or Chinese word/phrase to candidate Hebrew/Greek lemmas.
func lookupWordStudyCandidates(morphPath, lxxPath, query, lang string) []WordStudyCandidate {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	isCJK := hasCJKRunes(q)
	lowerQ := strings.ToLower(q)

	type agg struct {
		id       string
		language string
		lexeme   string
		gloss    string
		count    int
		exact    bool
	}
	byID := map[string]*agg{}

	scanDB := func(dbPath string, onlyLXX bool) {
		if dbPath == "" {
			return
		}
		if _, err := os.Stat(dbPath); err != nil {
			return
		}
		conn, err := OpenReadOnly(dbPath)
		if err != nil {
			return
		}
		cols := morphTableCols(conn)
		sourceFilter := ""
		if onlyLXX && cols["Source"] {
			sourceFilter = ` AND (Source = 'main' OR Source IS NULL OR Source = '')`
		}

		var whereParts []string
		var args []any
		likePat := "%" + q + "%"
		if isCJK {
			for _, col := range []string{"Gloss_TC", "Interlinear_TC", "Gloss_SC", "Interlinear_SC"} {
				if cols[col] {
					whereParts = append(whereParts, fmt.Sprintf("%s LIKE ?", col))
					args = append(args, likePat)
				}
			}
		} else {
			for _, col := range []string{"Gloss", "Interlinear"} {
				if cols[col] {
					whereParts = append(whereParts, fmt.Sprintf("LOWER(%s) LIKE ?", col))
					args = append(args, "%"+lowerQ+"%")
				}
			}
		}
		if len(whereParts) == 0 {
			return
		}

		glossCol := colExpr(cols, "Gloss")
		if lang == "tc" && cols["Gloss_TC"] {
			glossCol = "COALESCE(NULLIF(Gloss_TC,''), COALESCE(Gloss,''))"
		} else if lang == "sc" && cols["Gloss_SC"] {
			glossCol = "COALESCE(NULLIF(Gloss_SC,''), COALESCE(Gloss,''))"
		}

		exactExpr := "0"
		if isCJK {
			var exParts []string
			for _, col := range []string{"Gloss_TC", "Interlinear_TC", "Gloss_SC", "Interlinear_SC"} {
				if cols[col] {
					exParts = append(exParts, fmt.Sprintf("%s = ?", col))
					args = append(args, q)
				}
			}
			if len(exParts) > 0 {
				exactExpr = "MAX(CASE WHEN " + strings.Join(exParts, " OR ") + " THEN 1 ELSE 0 END)"
			}
		} else {
			var exParts []string
			for _, col := range []string{"Gloss", "Interlinear"} {
				if cols[col] {
					exParts = append(exParts, fmt.Sprintf("LOWER(TRIM(%s)) = ?", col))
					args = append(args, lowerQ)
				}
			}
			if len(exParts) > 0 {
				exactExpr = "MAX(CASE WHEN " + strings.Join(exParts, " OR ") + " THEN 1 ELSE 0 END)"
			}
		}

		sqlStr := fmt.Sprintf(
			`SELECT LexicalEntry, COALESCE(Lexeme,''), %s, COUNT(*) AS cnt, %s AS is_exact
			 FROM morphology
			 WHERE (%s)%s
			 GROUP BY LexicalEntry
			 ORDER BY is_exact DESC, cnt DESC
			 LIMIT 20`,
			glossCol, exactExpr, strings.Join(whereParts, " OR "), sourceFilter,
		)
		// Reorder args: exactExpr placeholders appear in SELECT before WHERE placeholders.
		whereArgCount := len(whereParts)
		if len(args) > whereArgCount {
			reordered := append([]any{}, args[whereArgCount:]...)
			reordered = append(reordered, args[:whereArgCount]...)
			args = reordered
		}

		rows, err := conn.Query(sqlStr, args...)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var lexEntry, lexeme, g string
			var cnt, ex int
			if err := rows.Scan(&lexEntry, &lexeme, &g, &cnt, &ex); err != nil {
				continue
			}
			ids := parseLexicalIDs(lexEntry)
			if len(ids) == 0 {
				continue
			}
			id := strings.ToUpper(ids[0])
			langKind := "greek"
			if strings.HasPrefix(id, "ABHL") || strings.HasPrefix(id, "H") || strings.HasPrefix(id, "E") {
				langKind = "hebrew"
			}
			if cur, ok := byID[id]; ok {
				cur.count += cnt
				if ex > 0 {
					cur.exact = true
				}
				if cur.lexeme == "" && lexeme != "" {
					cur.lexeme = lexeme
				}
				if cur.gloss == "" && g != "" {
					cur.gloss = g
				}
			} else {
				byID[id] = &agg{
					id:       id,
					language: langKind,
					lexeme:   strings.TrimSpace(lexeme),
					gloss:    strings.TrimSpace(g),
					count:    cnt,
					exact:    ex > 0,
				}
			}
		}
	}

	scanDB(morphPath, false)
	if len(byID) < 10 {
		scanDB(lxxPath, true)
	}

	list := make([]*agg, 0, len(byID))
	for _, a := range byID {
		list = append(list, a)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].exact != list[j].exact {
			return list[i].exact
		}
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].id < list[j].id
	})
	if len(list) > 10 {
		list = list[:10]
	}
	out := make([]WordStudyCandidate, 0, len(list))
	for _, a := range list {
		out = append(out, WordStudyCandidate{
			ID:       a.id,
			Language: a.language,
			Lexeme:   a.lexeme,
			Gloss:    a.gloss,
			Count:    a.count,
		})
	}
	return out
}

func topWordStudyCounts(counts map[string]int, total, limit int) []WordStudyCount {
	out := make([]WordStudyCount, 0, len(counts))
	for k, c := range counts {
		pct := 0.0
		if total > 0 {
			pct = float64(c) * 100.0 / float64(total)
		}
		out = append(out, WordStudyCount{Label: k, Count: c, Percent: pct})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func queryMTToLXXEquivalents(mapPath, lxxPath string, hebWordIDs []int, lang string) []WordStudyEquivalent {
	mapConn, err := OpenReadOnly(mapPath)
	if err != nil {
		return nil
	}
	// Query in chunks of 400 IDs
	grkCounts := map[string]int{}
	grkSampleID := map[string]int{}
	for i := 0; i < len(hebWordIDs); i += 400 {
		end := i + 400
		if end > len(hebWordIDs) {
			end = len(hebWordIDs)
		}
		chunk := hebWordIDs[i:end]
		placeholders := strings.Repeat("?,", len(chunk))
		placeholders = placeholders[:len(placeholders)-1]
		args := make([]any, len(chunk))
		for j, id := range chunk {
			args[j] = id
		}
		q := fmt.Sprintf(`SELECT GreekWordID, COALESCE(GreekWord,'') FROM hebrew_to_greek_main WHERE Conf >= 50 AND HebrewWordID IN (%s)`, placeholders)
		rows, err := mapConn.Query(q, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var gwid int
			var gw string
			if err := rows.Scan(&gwid, &gw); err != nil {
				continue
			}
			key := NormalizeGreekKey(gw)
			if key == "" {
				continue
			}
			grkCounts[key]++
			if grkSampleID[key] == 0 && gwid > 0 {
				grkSampleID[key] = gwid
			}
		}
		rows.Close()
	}

	type kv struct {
		key   string
		count int
	}
	var pairs []kv
	for k, c := range grkCounts {
		pairs = append(pairs, kv{key: k, count: c})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].count > pairs[j].count })
	if len(pairs) > 12 {
		pairs = pairs[:12]
	}

	// Enrich with Lexeme/Gloss/LexicalEntry from morphologyLXX.sqlite
	lxxConn, _ := OpenReadOnly(lxxPath)
	var lCols map[string]bool
	if lxxConn != nil {
		lCols = morphTableCols(lxxConn)
	}
	out := make([]WordStudyEquivalent, 0, len(pairs))
	seenLex := map[string]int{}
	for _, p := range pairs {
		wid := grkSampleID[p.key]
		eq := WordStudyEquivalent{Language: "greek", Word: p.key, Count: p.count}
		if lxxConn != nil && wid > 0 {
			var w, lex, inter, gloss, interTC, glossTC, interSC, glossSC, lexEntry string
			qSQL := fmt.Sprintf(
				`SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s FROM morphology WHERE WordID = ? LIMIT 1`,
				colExpr(lCols, "Word"),
				colExpr(lCols, "Lexeme"),
				colExpr(lCols, "Interlinear"),
				colExpr(lCols, "Gloss"),
				colExpr(lCols, "Interlinear_TC"),
				colExpr(lCols, "Gloss_TC"),
				colExpr(lCols, "Interlinear_SC"),
				colExpr(lCols, "Gloss_SC"),
				colExpr(lCols, "LexicalEntry"),
			)
			if err := lxxConn.QueryRow(qSQL, wid).Scan(&w, &lex, &inter, &gloss, &interTC, &glossTC, &interSC, &glossSC, &lexEntry); err == nil {
				if w != "" {
					eq.Word = w
				}
				eq.Lexeme = lex
				eq.Gloss = pickLocalizedRendering(lang, inter, gloss, interTC, glossTC, interSC, glossSC)
				for _, id := range parseLexicalIDs(lexEntry) {
					if strings.HasPrefix(id, "G") || strings.HasPrefix(id, "L") || strings.HasPrefix(id, "ABGL") {
						eq.LexicalEntry = id
						break
					}
				}
			}
		}
		dedup := NormalizeGreekKey(eq.Lexeme)
		if dedup == "" {
			dedup = p.key
		}
		if idx, exists := seenLex[dedup]; exists {
			out[idx].Count += eq.Count
		} else {
			seenLex[dedup] = len(out)
			out = append(out, eq)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

func queryLXXToMTEquivalents(mapPath, morphPath string, grkWordIDs []int, lang string) []WordStudyEquivalent {
	mapConn, err := OpenReadOnly(mapPath)
	if err != nil {
		return nil
	}
	hebCounts := map[string]int{}
	hebSampleID := map[string]int{}
	for i := 0; i < len(grkWordIDs); i += 400 {
		end := i + 400
		if end > len(grkWordIDs) {
			end = len(grkWordIDs)
		}
		chunk := grkWordIDs[i:end]
		placeholders := strings.Repeat("?,", len(chunk))
		placeholders = placeholders[:len(placeholders)-1]
		args := make([]any, len(chunk))
		for j, id := range chunk {
			args[j] = id
		}
		q := fmt.Sprintf(`SELECT HebrewWordID, COALESCE(HebrewWord,'') FROM greek_main_to_hebrew WHERE Conf >= 50 AND GreekWordID IN (%s)`, placeholders)
		rows, err := mapConn.Query(q, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var hwid int
			var hw string
			if err := rows.Scan(&hwid, &hw); err != nil {
				continue
			}
			key := NormalizeHebrewConsonants(hw)
			if key == "" {
				continue
			}
			hebCounts[key]++
			if hebSampleID[key] == 0 && hwid > 0 {
				hebSampleID[key] = hwid
			}
		}
		rows.Close()
	}

	type kv struct {
		key   string
		count int
	}
	var pairs []kv
	for k, c := range hebCounts {
		pairs = append(pairs, kv{key: k, count: c})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].count > pairs[j].count })
	if len(pairs) > 12 {
		pairs = pairs[:12]
	}

	morphConn, _ := OpenReadOnly(morphPath)
	var mCols map[string]bool
	if morphConn != nil {
		mCols = morphTableCols(morphConn)
	}
	out := make([]WordStudyEquivalent, 0, len(pairs))
	seenLex := map[string]int{}
	for _, p := range pairs {
		wid := hebSampleID[p.key]
		eq := WordStudyEquivalent{Language: "hebrew", Word: p.key, Count: p.count}
		if morphConn != nil && wid > 0 {
			var w, lex, inter, gloss, interTC, glossTC, interSC, glossSC, lexEntry string
			qSQL := fmt.Sprintf(
				`SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s FROM morphology WHERE WordID = ? LIMIT 1`,
				colExpr(mCols, "Word"),
				colExpr(mCols, "Lexeme"),
				colExpr(mCols, "Interlinear"),
				colExpr(mCols, "Gloss"),
				colExpr(mCols, "Interlinear_TC"),
				colExpr(mCols, "Gloss_TC"),
				colExpr(mCols, "Interlinear_SC"),
				colExpr(mCols, "Gloss_SC"),
				colExpr(mCols, "LexicalEntry"),
			)
			if err := morphConn.QueryRow(qSQL, wid).Scan(&w, &lex, &inter, &gloss, &interTC, &glossTC, &interSC, &glossSC, &lexEntry); err == nil {
				if w != "" {
					eq.Word = StripHebrewCantillation(w)
				}
				eq.Lexeme = lex
				eq.Gloss = pickLocalizedRendering(lang, inter, gloss, interTC, glossTC, interSC, glossSC)
				for _, id := range parseLexicalIDs(lexEntry) {
					if strings.HasPrefix(id, "H") || strings.HasPrefix(id, "ABHL") {
						eq.LexicalEntry = id
						break
					}
				}
			}
		}
		dedup := NormalizeHebrewConsonants(eq.Lexeme)
		if dedup == "" {
			dedup = p.key
		}
		if idx, exists := seenLex[dedup]; exists {
			out[idx].Count += eq.Count
		} else {
			seenLex[dedup] = len(out)
			out = append(out, eq)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}
