package db

import (
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"

	"github.com/accordbible/desktop/internal/parser"
)

// ListABELocations returns all mapped biblical places from abe_index.sqlite
// using standardized v7 names for the requested UI language.
func ListABELocations(dataDir, lang string) []LocationPin {
	out := []LocationPin{}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	rows, err := conn.Query(`SELECT abe_id, name_en, name_tc, name_sc, lat, lng FROM locations`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, en, tc, sc string
		var lat, lng float64
		if err := rows.Scan(&id, &en, &tc, &sc, &lat, &lng); err == nil {
			out = append(out, LocationPin{
				ID:   id,
				Name: pickLangCol(lang, en, tc, sc),
				Lat:  lat,
				Lng:  lng,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// FetchABELocationPoints resolves ABE* or legacy BL* location IDs to coordinates from abe_index.sqlite.
func FetchABELocationPoints(dataDir, lang string, paths []string) []LocationPin {
	out := []LocationPin{}
	if len(paths) == 0 {
		return out
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	seen := map[string]bool{}
	for _, raw := range paths {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if id == "" {
			continue
		}
		if !abeIDRe.MatchString(id) {
			var mapped string
			if err := conn.QueryRow(`SELECT abe_id FROM legacy_map WHERE legacy_id = ? LIMIT 1`, id).Scan(&mapped); err == nil && mapped != "" {
				id = mapped
			}
		}
		if id == "" || seen[id] {
			continue
		}
		var en, tc, sc string
		var lat, lng float64
		if err := conn.QueryRow(`SELECT name_en, name_tc, name_sc, lat, lng FROM locations WHERE abe_id = ? LIMIT 1`, id).Scan(&en, &tc, &sc, &lat, &lng); err == nil {
			seen[id] = true
			out = append(out, LocationPin{
				ID:   id,
				Name: pickLangCol(lang, en, tc, sc),
				Lat:  lat,
				Lng:  lng,
			})
		}
	}
	return out
}

// ABELocationIDsForRefs collects unique mapped ABE location IDs indexed for the given passages.
func ABELocationIDsForRefs(dataDir string, refs []parser.VerseRef) []string {
	out := []string{}
	if len(refs) == 0 {
		return out
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	seen := map[string]bool{}
	scan := func(where string, args ...any) {
		rows, err := conn.Query(
			`SELECT vi.abe_id FROM verse_index vi JOIN locations l ON vi.abe_id = l.abe_id WHERE `+where+` ORDER BY vi.book, vi.chapter, vi.verse, vi.abe_id`,
			args...,
		)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err == nil && id != "" && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	for _, r := range refs {
		if r.Book <= 0 || r.Chapter <= 0 {
			continue
		}
		endC, endV := r.EndChapter, r.EndVerse
		if endC == 0 {
			endC = r.Chapter
		}
		if endV == 0 {
			endV = r.Verse
		}
		if endC == r.Chapter {
			if r.Verse <= 0 {
				scan(`vi.book=? AND vi.chapter=?`, r.Book, r.Chapter)
			} else if endV > r.Verse {
				scan(`vi.book=? AND vi.chapter=? AND vi.verse>=? AND vi.verse<=?`, r.Book, r.Chapter, r.Verse, endV)
			} else {
				scan(`vi.book=? AND vi.chapter=? AND vi.verse=?`, r.Book, r.Chapter, r.Verse)
			}
			continue
		}
		if r.EndVerse == 0 {
			scan(`vi.book=? AND vi.chapter=? AND vi.verse>=?`, r.Book, r.Chapter, r.Verse)
			for c := r.Chapter + 1; c <= endC; c++ {
				scan(`vi.book=? AND vi.chapter=?`, r.Book, c)
			}
			continue
		}
		scan(`vi.book=? AND vi.chapter=? AND vi.verse>=?`, r.Book, r.Chapter, r.Verse)
		for c := r.Chapter + 1; c < endC; c++ {
			scan(`vi.book=? AND vi.chapter=?`, r.Book, c)
		}
		scan(`vi.book=? AND vi.chapter=? AND vi.verse<=?`, r.Book, endC, endV)
	}
	return out
}

// SearchABELocations finds mapped places by ABE/BL ID, comma-separated names, or substring/alias match.
func SearchABELocations(dataDir, lang, query string) []LocationPin {
	query = strings.TrimSpace(query)
	if query == "" {
		return []LocationPin{}
	}
	// Direct ABE* or BL* ID list
	upper := strings.ToUpper(query)
	if (strings.Contains(upper, "ABE") || strings.Contains(upper, "BL")) && !strings.Contains(query, ":") {
		var ids []string
		for _, part := range strings.FieldsFunc(query, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
			tok := strings.ToUpper(strings.TrimSpace(part))
			if abeIDRe.MatchString(tok) || placeRefRe.MatchString(tok) {
				ids = append(ids, tok)
			}
		}
		if len(ids) > 0 {
			return FetchABELocationPoints(dataDir, lang, ids)
		}
	}

	all := ListABELocations(dataDir, lang)
	parts := strings.Split(query, ",")
	if len(parts) <= 1 {
		lq := strings.ToLower(query)
		out := []LocationPin{}
		for _, p := range all {
			if strings.Contains(strings.ToLower(p.Name), lq) || strings.EqualFold(p.ID, query) {
				out = append(out, p)
				if len(out) >= 40 {
					break
				}
			}
		}
		if len(out) == 0 {
			// Fallback to alias search in abe_index.sqlite
			conn, err := OpenReadOnly(ABEIndexPath(dataDir))
			if err == nil {
				nk := normABEKey(query)
				rows, err := conn.Query(
					`SELECT DISTINCT l.abe_id, l.name_en, l.name_tc, l.name_sc, l.lat, l.lng
					 FROM aliases a JOIN locations l ON a.abe_id = l.abe_id
					 WHERE a.norm_key LIKE ? LIMIT 40`,
					"%"+nk+"%",
				)
				if err == nil {
					defer rows.Close()
					for rows.Next() {
						var id, en, tc, sc string
						var lat, lng float64
						if rows.Scan(&id, &en, &tc, &sc, &lat, &lng) == nil {
							out = append(out, LocationPin{ID: id, Name: pickLangCol(lang, en, tc, sc), Lat: lat, Lng: lng})
						}
					}
				}
			}
		}
		return out
	}

	out := []LocationPin{}
	seen := map[string]bool{}
	for _, raw := range parts {
		part := strings.TrimSpace(raw)
		if part == "" {
			continue
		}
		lp := strings.ToLower(part)
		var exact, prefix, substr *LocationPin
		for i := range all {
			ln := strings.ToLower(all[i].Name)
			if ln == lp || strings.EqualFold(all[i].ID, part) {
				exact = &all[i]
				break
			}
			if prefix == nil && strings.HasPrefix(ln, lp) {
				prefix = &all[i]
			}
			if substr == nil && strings.Contains(ln, lp) {
				substr = &all[i]
			}
		}
		pick := exact
		if pick == nil {
			pick = prefix
		}
		if pick == nil {
			pick = substr
		}
		if pick != nil && !seen[pick.ID] {
			seen[pick.ID] = true
			out = append(out, *pick)
		}
	}
	return out
}

// ListABEPeople returns all distinct biblical individuals from abe_index.sqlite with v7 names and ABE IDs.
func ListABEPeople(dataDir, lang string) []FamilyPerson {
	out := []FamilyPerson{}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	rows, err := conn.Query(`SELECT person_id, abe_id, name_en, name_tc, name_sc, sex FROM people`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var p FamilyPerson
		var en, tc, sc string
		if err := rows.Scan(&p.ID, &p.AbeID, &en, &tc, &sc, &p.Sex); err == nil {
			p.Name = pickLangCol(lang, en, tc, sc)
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// FetchABEScopePeopleGraph returns the people & relationships graph for a book or chapter from abe_index.sqlite.
func FetchABEScopePeopleGraph(dataDir, lang string, book, chapter int) ScopePeopleGraph {
	out := ScopePeopleGraph{People: []ScopePerson{}, Edges: []ScopeEdge{}}
	if book < 1 {
		return out
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	q := `SELECT DISTINCT p.person_id, p.abe_id, p.name_en, p.name_tc, p.name_sc, p.sex
	      FROM people_occurrences po JOIN people p ON po.person_id = p.person_id
	      WHERE po.book = ?`
	args := []any{book}
	if chapter > 0 {
		q += ` AND po.chapter = ?`
		args = append(args, chapter)
	}
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	seenPeople := map[int]bool{}
	for rows.Next() {
		var id int
		var abeID, en, tc, sc, sex string
		if err := rows.Scan(&id, &abeID, &en, &tc, &sc, &sex); err != nil || id == 0 || seenPeople[id] {
			continue
		}
		seenPeople[id] = true
		out.People = append(out.People, ScopePerson{
			ID:    id,
			AbeID: abeID,
			Name:  displayPersonName(pickLangCol(lang, en, tc, sc)),
			Sex:   sex,
		})
	}
	rows.Close()
	sort.Slice(out.People, func(i, j int) bool { return out.People[i].Name < out.People[j].Name })
	if len(out.People) < 2 {
		return out
	}
	ids := make([]any, 0, len(out.People))
	holders := make([]string, 0, len(out.People))
	for _, person := range out.People {
		ids = append(ids, person.ID)
		holders = append(holders, "?")
	}
	inList := strings.Join(holders, ",")
	edgeQuery := fmt.Sprintf(
		`SELECT person_id, related_person_id, relationship_en, relationship_tc, relationship_sc
		 FROM people_relationships WHERE person_id IN (%s) AND related_person_id IN (%s)`,
		inList, inList,
	)
	edgeArgs := append(append([]any{}, ids...), ids...)
	edgeRows, err := conn.Query(edgeQuery, edgeArgs...)
	if err != nil {
		return out
	}
	defer edgeRows.Close()
	type edgeKey struct {
		a, b int
		rel  string
	}
	seenEdges := map[edgeKey]bool{}
	for edgeRows.Next() {
		var from, to int
		var ren, rtc, rsc string
		if err := edgeRows.Scan(&from, &to, &ren, &rtc, &rsc); err != nil || from == 0 || to == 0 || from == to {
			continue
		}
		a, b := from, to
		if a > b {
			a, b = b, a
		}
		rel := strings.TrimSpace(pickLangCol(lang, ren, rtc, rsc))
		key := edgeKey{a, b, rel}
		if seenEdges[key] {
			continue
		}
		seenEdges[key] = true
		out.Edges = append(out.Edges, ScopeEdge{From: from, To: to, Relationship: rel})
	}
	sort.Slice(out.Edges, func(i, j int) bool {
		if out.Edges[i].Relationship == out.Edges[j].Relationship {
			return out.Edges[i].From < out.Edges[j].From
		}
		return out.Edges[i].Relationship < out.Edges[j].Relationship
	})
	return out
}

// FetchABEFamilyGraph returns parents, spouses, children, and siblings for a person from abe_index.sqlite.
func FetchABEFamilyGraph(dataDir, lang string, personID int) FamilyGraph {
	g := FamilyGraph{
		ID:      personID,
		Parents: []FamilyPerson{}, Spouses: []FamilyPerson{}, Children: []FamilyPerson{},
		Siblings: []FamilyPerson{}, SiblingsSameFather: []FamilyPerson{}, SiblingsSameMother: []FamilyPerson{},
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil || personID <= 0 {
		return g
	}
	var abeID, en, tc, sc, sex string
	if err := conn.QueryRow(`SELECT abe_id, name_en, name_tc, name_sc, sex FROM people WHERE person_id = ? LIMIT 1`, personID).Scan(&abeID, &en, &tc, &sc, &sex); err == nil {
		g.AbeID = abeID
		g.Name = pickLangCol(lang, en, tc, sc)
		g.Sex = sex
	}
	rows, err := conn.Query(
		`SELECT r.related_person_id, r.relationship_en, r.relationship_tc, r.relationship_sc,
		        COALESCE(p.abe_id, ''), COALESCE(p.name_en, ''), COALESCE(p.name_tc, ''), COALESCE(p.name_sc, ''), COALESCE(p.sex, '')
		 FROM people_relationships r
		 LEFT JOIN people p ON r.related_person_id = p.person_id
		 WHERE r.person_id = ?
		 ORDER BY r.rel_order, p.name_en`,
		personID,
	)
	if err != nil {
		return g
	}
	defer rows.Close()
	category := map[string]string{
		"son": "parents", "daughter": "parents",
		"father": "children", "mother": "children",
		"husband": "spouses", "wife": "spouses", "wife / concubine": "spouses", "spouse": "spouses",
		"brother": "siblings", "sister": "siblings",
		"half-brother [same father]": "siblings_same_father", "half-sister [same father]": "siblings_same_father",
		"half-brother [same mother]": "siblings_same_mother", "half-sister [same mother]": "siblings_same_mother",
	}
	seen := map[string]map[int]bool{}
	for _, k := range []string{"parents", "spouses", "children", "siblings", "siblings_same_father", "siblings_same_mother"} {
		seen[k] = map[int]bool{}
	}
	for rows.Next() {
		var id int
		var ren, rtc, rsc, rAbe, pen, ptc, psc, psex string
		if err := rows.Scan(&id, &ren, &rtc, &rsc, &rAbe, &pen, &ptc, &psc, &psex); err != nil {
			continue
		}
		bucket := category[strings.ToLower(strings.TrimSpace(ren))]
		if bucket == "" || seen[bucket][id] {
			continue
		}
		seen[bucket][id] = true
		person := FamilyPerson{
			ID:    id,
			AbeID: rAbe,
			Name:  pickLangCol(lang, pen, ptc, psc),
			Sex:   psex,
			Role:  pickLangCol(lang, ren, rtc, rsc),
		}
		switch bucket {
		case "parents":
			g.Parents = append(g.Parents, person)
		case "spouses":
			g.Spouses = append(g.Spouses, person)
		case "children":
			g.Children = append(g.Children, person)
		case "siblings":
			g.Siblings = append(g.Siblings, person)
		case "siblings_same_father":
			g.SiblingsSameFather = append(g.SiblingsSameFather, person)
		case "siblings_same_mother":
			g.SiblingsSameMother = append(g.SiblingsSameMother, person)
		}
	}
	return g
}

// FetchABEPeopleRelationships searches people relationships by name from abe_index.sqlite.
func FetchABEPeopleRelationships(dataDir, nameQuery, lang string) []PeopleRelation {
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return nil
	}
	like := "%" + strings.TrimSpace(nameQuery) + "%"
	rows, err := conn.Query(
		`SELECT r.person_id, p.name_en, p.name_tc, p.name_sc, p.sex,
		        r.related_person_id, r.relationship_en, r.relationship_tc, r.relationship_sc, r.rel_order
		 FROM people_relationships r
		 JOIN people p ON r.person_id = p.person_id
		 WHERE p.name_en LIKE ? OR p.name_tc LIKE ? OR p.name_sc LIKE ?
		 ORDER BY r.rel_order LIMIT 100`,
		like, like, like,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PeopleRelation
	for rows.Next() {
		var r PeopleRelation
		var pen, ptc, psc, ren, rtc, rsc string
		if err := rows.Scan(&r.PersonID, &pen, &ptc, &psc, &r.Sex, &r.RelatedPersonID, &ren, &rtc, &rsc, &r.RelationshipOrder); err == nil {
			r.Name = pickLangCol(lang, pen, ptc, psc)
			r.Relationship = pickLangCol(lang, ren, rtc, rsc)
			out = append(out, r)
		}
	}
	return out
}

// ABEIndexEntryRefs resolves an ABE*, BP*, or BL* study ID to verse coordinates from abe_index.sqlite.
func ABEIndexEntryRefs(dataDir, query string, limit int) (refs [][3]int, ok bool, limited bool) {
	q := strings.ToUpper(strings.TrimSpace(query))
	if q == "" {
		return nil, false, false
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return nil, false, false
	}
	var sqlQ string
	var args []any
	switch {
	case personRefRe.MatchString(q):
		pid, _ := strconv.Atoi(q[2:])
		sqlQ = `SELECT DISTINCT book, chapter, verse FROM people_occurrences WHERE person_id = ? ORDER BY book, chapter, verse`
		args = []any{pid}
		ok = true
	case abeIDRe.MatchString(q):
		sqlQ = `SELECT DISTINCT book, chapter, verse FROM verse_index WHERE abe_id = ? ORDER BY book, chapter, verse`
		args = []any{q}
		ok = true
	case placeRefRe.MatchString(q):
		var abeID string
		_ = conn.QueryRow(`SELECT abe_id FROM legacy_map WHERE legacy_id = ? LIMIT 1`, q).Scan(&abeID)
		if abeID == "" {
			return [][3]int{}, true, false
		}
		sqlQ = `SELECT DISTINCT book, chapter, verse FROM verse_index WHERE abe_id = ? ORDER BY book, chapter, verse`
		args = []any{abeID}
		ok = true
	default:
		return nil, false, false
	}
	if limit > 0 {
		sqlQ += ` LIMIT ?`
		args = append(args, limit+1)
	}
	rows, err := conn.Query(sqlQ, args...)
	if err != nil {
		return [][3]int{}, true, false
	}
	defer rows.Close()
	for rows.Next() {
		var b, c, v int
		if err := rows.Scan(&b, &c, &v); err == nil && b > 0 && c > 0 && v > 0 {
			refs = append(refs, [3]int{b, c, v})
		}
	}
	if refs == nil {
		refs = [][3]int{}
	}
	if limit > 0 && len(refs) > limit {
		refs = refs[:limit]
		limited = true
	}
	return refs, true, limited
}

func abeEntriesToChips(entries []ABEEntry) []StudyChip {
	out := make([]StudyChip, 0, len(entries))
	for _, e := range entries {
		out = append(out, StudyChip{ID: e.ID, Label: e.Headword})
	}
	return out
}

func abeScopeKey(section string) string {
	switch strings.ToLower(strings.TrimSpace(section)) {
	case "people", "exlbp":
		return "people"
	case "locations", "exlbl":
		return "locations"
	default:
		return "topics"
	}
}

// FetchABEScopeChips returns scope chips for a book (chapter <= 0) or chapter from abe_index.sqlite.
func FetchABEScopeChips(dataDir, lang string, book, chapter int) map[string][]StudyChip {
	byGroup := FindABEByScope(dataDir, lang, book, chapter, 0)
	return map[string][]StudyChip{
		"people":    abeEntriesToChips(byGroup["people"]),
		"locations": abeEntriesToChips(byGroup["locations"]),
		"topics":    abeEntriesToChips(byGroup["topics"]),
	}
}

// FetchABEScopeSection returns one section of scope chips from abe_index.sqlite.
func FetchABEScopeSection(dataDir, lang string, book, chapter int, section string) []StudyChip {
	byGroup := FindABEByScope(dataDir, lang, book, chapter, 0)
	return abeEntriesToChips(byGroup[abeScopeKey(section)])
}

// FetchABEVerseIndexSection returns one section of verse-level index chips from abe_index.sqlite.
func FetchABEVerseIndexSection(dataDir, lang string, b, c, v int, section string) []StudyChip {
	byGroup := FindABEByScope(dataDir, lang, b, c, v)
	return abeEntriesToChips(byGroup[abeScopeKey(section)])
}

func abeEntriesToHTML(entries []ABEEntry) string {
	if len(entries) == 0 {
		return ""
	}
	parts := make([]string, 0, len(entries))
	for _, e := range entries {
		parts = append(parts, fmt.Sprintf(`<ref onclick="encyclopedia('ABE','%s')">%s</ref>`, html.EscapeString(e.ID), html.EscapeString(e.Headword)))
	}
	return strings.Join(parts, " &middot; ")
}

// FetchABEIndexes returns verse-level HTML links grouped by people/locations/topics from abe_index.sqlite.
func FetchABEIndexes(dataDir string, b, c, v int, lang string) map[string]string {
	byGroup := FindABEByScope(dataDir, lang, b, c, v)
	out := map[string]string{}
	for _, k := range []string{"people", "locations", "topics"} {
		if h := abeEntriesToHTML(byGroup[k]); h != "" {
			out[k] = h
		}
	}
	return out
}

// FetchABEIndexSection returns one verse-level HTML section from abe_index.sqlite.
func FetchABEIndexSection(dataDir, lang string, b, c, v int, section string) string {
	byGroup := FindABEByScope(dataDir, lang, b, c, v)
	return abeEntriesToHTML(byGroup[abeScopeKey(section)])
}
