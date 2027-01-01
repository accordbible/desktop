package db

import (
	"fmt"
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	interTokenRe      = regexp.MustCompile(`\{\{([IT]):((?:wh|wl|w)\d+)\}\}`)
	hideWglossRe      = regexp.MustCompile(`(?:<br\s*/?>)?<wgloss>\{\{I:(?:wh|wl|w)\d+\}\}</wgloss>`)
	hideWtransRe      = regexp.MustCompile(`(?:<br\s*/?>)?<wtrans>\{\{T:(?:wh|wl|w)\d+\}\}</wtrans>`)
	hideVerseGlossRe  = regexp.MustCompile(`<gloss>\{\{I:(?:wh|wl|w)\d+\}\}</gloss>`)
)

func normalizeInterlinearLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "tc", "zh-tw", "zh_tw", "zh-hant":
		return "tc"
	case "sc", "zh-cn", "zh_cn", "zh-hans":
		return "sc"
	case "off", "none", "hide":
		return "off"
	default:
		return "en"
	}
}

func pickInterlinearUpper(lang, inter, gloss, interTC, glossTC, interSC, glossSC string) string {
	switch lang {
	case "tc":
		for _, v := range []string{interTC, glossTC, inter, gloss} {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
	case "sc":
		for _, v := range []string{interSC, glossSC, inter, gloss} {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
	default:
		for _, v := range []string{inter, gloss} {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
	}
	return "-"
}

func pickInterlinearLower(lang, trans, transTC, transSC string) string {
	var v string
	switch lang {
	case "tc":
		v = strings.TrimSpace(transTC)
	case "sc":
		v = strings.TrimSpace(transSC)
	default:
		v = strings.TrimSpace(trans)
	}
	if v == "" {
		return "-"
	}
	return v
}

type interPair struct {
	inter string
	trans string
}

// InjectInterlinearChapter fills {{I:wh1}}/{{T:wh1}} (or w1 / wl1) placeholders
// in AHGB-Int, ARLXX-Int, and ARLXX-Int-a chapter HTML from morphology.sqlite / morphologyLXX.sqlite.
func InjectInterlinearChapter(rawHTML, bible, morphPath, lxxPath string, b, c int, interLang, transLang string) string {
	if !strings.Contains(rawHTML, "{{I:") && !strings.Contains(rawHTML, "{{T:") {
		return rawHTML
	}
	iLang := normalizeInterlinearLang(interLang)
	tLang := normalizeInterlinearLang(transLang)

	out := rawHTML
	if iLang == "off" {
		out = hideWglossRe.ReplaceAllString(out, "")
		out = hideVerseGlossRe.ReplaceAllString(out, "")
	}
	if tLang == "off" {
		out = hideWtransRe.ReplaceAllString(out, "")
	}
	if iLang == "off" && tLang == "off" {
		return out
	}

	isLXX := bible == "ARLXX-Int" || bible == "ARLXX-Int-a" || LXXBible(bible)
	dbPath := morphPath
	prefix := "w"
	source := ""
	if isLXX {
		dbPath = lxxPath
		prefix = "wl"
		if bible == "ARLXX-Int-a" || LXXAlternate(bible) {
			source = "alternate"
		} else {
			source = "main"
		}
	} else if b < 40 {
		prefix = "wh"
	}

	lookup := loadChapterInterlinearMap(dbPath, b, c, prefix, source, iLang, tLang)
	return replaceInterlinearTokens(out, lookup)
}

func loadChapterInterlinearMap(dbPath string, b, c int, prefix, source, iLang, tLang string) map[string]interPair {
	out := map[string]interPair{}
	if dbPath == "" || b < 1 {
		return out
	}
	if _, err := os.Stat(dbPath); err != nil {
		return out
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	cols := morphTableCols(conn)

	where := "WHERE Book = ? AND Chapter = ?"
	args := []any{b, c}
	if source != "" && cols["Source"] {
		where += " AND Source = ?"
		args = append(args, source)
	}
	q := fmt.Sprintf(
		`SELECT WordID, %s, %s, %s, %s, %s, %s, %s, %s, %s FROM morphology %s`,
		colExpr(cols, "Interlinear"),
		colExpr(cols, "Gloss"),
		colExpr(cols, "Translation"),
		colExpr(cols, "Interlinear_TC"),
		colExpr(cols, "Gloss_TC"),
		colExpr(cols, "Translation_TC"),
		colExpr(cols, "Interlinear_SC"),
		colExpr(cols, "Gloss_SC"),
		colExpr(cols, "Translation_SC"),
		where,
	)
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var wid int
		var inter, gloss, trans, interTC, glossTC, transTC, interSC, glossSC, transSC string
		if err := rows.Scan(&wid, &inter, &gloss, &trans, &interTC, &glossTC, &transTC, &interSC, &glossSC, &transSC); err != nil {
			continue
		}
		key := fmt.Sprintf("%s%d", prefix, wid)
		out[key] = interPair{
			inter: pickInterlinearUpper(iLang, inter, gloss, interTC, glossTC, interSC, glossSC),
			trans: pickInterlinearLower(tLang, trans, transTC, transSC),
		}
	}
	return out
}

// InjectInterlinearText resolves {{I:...}} / {{T:...}} placeholders across arbitrary
// multi-book HTML (e.g. Verses search results or verse comparison).
func InjectInterlinearText(rawHTML, bible, morphPath, lxxPath, interLang, transLang string) string {
	if !strings.Contains(rawHTML, "{{I:") && !strings.Contains(rawHTML, "{{T:") {
		return rawHTML
	}
	iLang := normalizeInterlinearLang(interLang)
	tLang := normalizeInterlinearLang(transLang)

	out := rawHTML
	if iLang == "off" {
		out = hideWglossRe.ReplaceAllString(out, "")
		out = hideVerseGlossRe.ReplaceAllString(out, "")
	}
	if tLang == "off" {
		out = hideWtransRe.ReplaceAllString(out, "")
	}
	if iLang == "off" && tLang == "off" {
		return out
	}

	matches := interTokenRe.FindAllStringSubmatch(out, -1)
	if len(matches) == 0 {
		return out
	}
	var otIDs, ntIDs, lxxIDs []int
	seen := map[string]bool{}
	for _, m := range matches {
		tag := m[2]
		if seen[tag] {
			continue
		}
		seen[tag] = true
		switch {
		case strings.HasPrefix(tag, "wh"):
			if n, err := strconv.Atoi(tag[2:]); err == nil && n > 0 {
				otIDs = append(otIDs, n)
			}
		case strings.HasPrefix(tag, "wl"):
			if n, err := strconv.Atoi(tag[2:]); err == nil && n > 0 {
				lxxIDs = append(lxxIDs, n)
			}
		case strings.HasPrefix(tag, "w"):
			if n, err := strconv.Atoi(tag[1:]); err == nil && n > 0 {
				ntIDs = append(ntIDs, n)
			}
		}
	}

	lookup := map[string]interPair{}
	if len(otIDs) > 0 {
		loadIDsInterlinearMap(lookup, morphPath, otIDs, "wh", "Book < 40", iLang, tLang)
	}
	if len(ntIDs) > 0 {
		loadIDsInterlinearMap(lookup, morphPath, ntIDs, "w", "Book >= 40", iLang, tLang)
	}
	if len(lxxIDs) > 0 {
		cond := "Source = 'main'"
		if bible == "ARLXX-Int-a" || LXXAlternate(bible) {
			cond = "Source = 'alternate'"
		}
		loadIDsInterlinearMap(lookup, lxxPath, lxxIDs, "wl", cond, iLang, tLang)
	}
	return replaceInterlinearTokens(out, lookup)
}

// InjectInterlinearVerses resolves placeholders inside a slice of VerseRow.
func InjectInterlinearVerses(verses []VerseRow, bible, morphPath, lxxPath, interLang, transLang string) []VerseRow {
	for i := range verses {
		if strings.Contains(verses[i].Text, "{{I:") || strings.Contains(verses[i].Text, "{{T:") {
			verses[i].Text = InjectInterlinearText(verses[i].Text, bible, morphPath, lxxPath, interLang, transLang)
		}
	}
	return verses
}

// InjectInterlinearSearchResults resolves placeholders inside SearchVerseResult rows.
func InjectInterlinearSearchResults(verses []SearchVerseResult, morphPath, lxxPath, interLang, transLang string) []SearchVerseResult {
	for i := range verses {
		if strings.Contains(verses[i].Content, "{{I:") || strings.Contains(verses[i].Content, "{{T:") {
			verses[i].Content = InjectInterlinearText(verses[i].Content, verses[i].Bible, morphPath, lxxPath, interLang, transLang)
		}
	}
	return verses
}

func loadIDsInterlinearMap(dst map[string]interPair, dbPath string, ids []int, prefix, extraCond, iLang, tLang string) {
	if dbPath == "" || len(ids) == 0 {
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
	if strings.Contains(extraCond, "Source") && !cols["Source"] {
		extraCond = ""
	}
	for i := 0; i < len(ids); i += 400 {
		end := i + 400
		if end > len(ids) {
			end = len(ids)
		}
		chunk := ids[i:end]
		ph := strings.Repeat("?,", len(chunk))
		ph = ph[:len(ph)-1]
		args := make([]any, len(chunk))
		for j, id := range chunk {
			args[j] = id
		}
		where := fmt.Sprintf("WHERE WordID IN (%s)", ph)
		if extraCond != "" {
			where += " AND " + extraCond
		}
		q := fmt.Sprintf(
			`SELECT WordID, %s, %s, %s, %s, %s, %s, %s, %s, %s FROM morphology %s`,
			colExpr(cols, "Interlinear"),
			colExpr(cols, "Gloss"),
			colExpr(cols, "Translation"),
			colExpr(cols, "Interlinear_TC"),
			colExpr(cols, "Gloss_TC"),
			colExpr(cols, "Translation_TC"),
			colExpr(cols, "Interlinear_SC"),
			colExpr(cols, "Gloss_SC"),
			colExpr(cols, "Translation_SC"),
			where,
		)
		rows, err := conn.Query(q, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var wid int
			var inter, gloss, trans, interTC, glossTC, transTC, interSC, glossSC, transSC string
			if err := rows.Scan(&wid, &inter, &gloss, &trans, &interTC, &glossTC, &transTC, &interSC, &glossSC, &transSC); err != nil {
				continue
			}
			key := fmt.Sprintf("%s%d", prefix, wid)
			dst[key] = interPair{
				inter: pickInterlinearUpper(iLang, inter, gloss, interTC, glossTC, interSC, glossSC),
				trans: pickInterlinearLower(tLang, trans, transTC, transSC),
			}
		}
		rows.Close()
	}
}

func replaceInterlinearTokens(raw string, lookup map[string]interPair) string {
	return interTokenRe.ReplaceAllStringFunc(raw, func(tok string) string {
		m := interTokenRe.FindStringSubmatch(tok)
		if len(m) != 3 {
			return tok
		}
		p, ok := lookup[m[2]]
		if !ok {
			return "-"
		}
		if m[1] == "I" {
			return html.EscapeString(p.inter)
		}
		return html.EscapeString(p.trans)
	})
}
