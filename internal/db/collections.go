package db

import (
	"encoding/json"
	"strings"
)

type StreamMeta struct {
	Idx   int    `json:"idx"`
	Label string `json:"label"`
}

type HarmonyItem struct {
	ID             string `json:"id"`
	Corpus         string `json:"corpus"`
	Order          int    `json:"order"`
	Era            string `json:"era"`
	EraEN          string `json:"era_en"`
	ParallelType   string `json:"parallel_type"`
	ParallelTypeEN string `json:"parallel_type_en"`
	Topic          string `json:"topic"`
	TopicEN        string `json:"topic_en"`
	IsUnique       bool   `json:"is_unique"`
	StreamCount    int    `json:"stream_count"`
	Col1           string `json:"col1"`
	Col2           string `json:"col2"`
	Col3           string `json:"col3"`
	Col4           string `json:"col4"`
	Extra          string `json:"extra"`
	Refs           string `json:"refs"`
}

type ParallelItem struct {
	ID             string       `json:"id"`
	SortOrder      int          `json:"sort_order"`
	Category       string       `json:"category"`
	CategoryEN     string       `json:"category_en"`
	ParallelType   string       `json:"parallel_type"`
	ParallelTypeEN string       `json:"parallel_type_en"`
	Topic          string       `json:"topic"`
	TopicEN        string       `json:"topic_en"`
	StreamCount    int          `json:"stream_count"`
	BookCount      int          `json:"book_count"`
	Refs           string       `json:"refs"`
	Streams        []StreamMeta `json:"streams"`
}

type PromiseItem struct {
	ID         string `json:"id"`
	SortOrder  int    `json:"sort_order"`
	Category   string `json:"category"`
	CategoryEN string `json:"category_en"`
	Topic      string `json:"topic"`
	TopicEN    string `json:"topic_en"`
	VerseCount int    `json:"verse_count"`
	BookCount  int    `json:"book_count"`
	Passages   string `json:"passages"`
}

type CollectionStream struct {
	Idx    int                 `json:"idx"`
	Label  string              `json:"label"`
	Ref    string              `json:"ref"`
	Verses []SearchVerseResult `json:"verses"`
}

type HarmonyDetail struct {
	Item      HarmonyItem         `json:"item"`
	Streams   []CollectionStream  `json:"streams"`
	AllVerses []SearchVerseResult `json:"verses"`
}

type ParallelDetail struct {
	Item          ParallelItem        `json:"item"`
	Streams       []CollectionStream  `json:"streams"`
	AllVerses     []SearchVerseResult `json:"verses"`
	BookCounts    map[int]int         `json:"book_counts"`
	ChapterCounts map[string]int      `json:"chapter_counts"`
}

type PromiseDetail struct {
	Item          PromiseItem         `json:"item"`
	Verses        []SearchVerseResult `json:"verses"`
	BookCounts    map[int]int         `json:"book_counts"`
	ChapterCounts map[string]int      `json:"chapter_counts"`
	LimitReached  bool                `json:"limit_reached"`
}

type VerseCollectionHit struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Corpus   string `json:"corpus,omitempty"`
	Topic    string `json:"topic"`
	Category string `json:"category"`
	Refs     string `json:"refs"`
	Order    int    `json:"order"`
}

func pickLangCol(uiLang, en, tc, sc string) string {
	switch strings.ToLower(strings.TrimSpace(uiLang)) {
	case "tc":
		if tc != "" {
			return tc
		}
	case "sc":
		if sc != "" {
			return sc
		}
	}
	return en
}

func gospelColumnLabel(idx int, uiLang string) string {
	switch strings.ToLower(strings.TrimSpace(uiLang)) {
	case "tc":
		labels := []string{"馬太福音", "馬可福音", "路加福音", "約翰福音", "其他新約"}
		if idx >= 0 && idx < len(labels) {
			return labels[idx]
		}
	case "sc":
		labels := []string{"马太福音", "马可福音", "路加福音", "约翰福音", "其他新约"}
		if idx >= 0 && idx < len(labels) {
			return labels[idx]
		}
	default:
		labels := []string{"Matthew", "Mark", "Luke", "John", "Other NT"}
		if idx >= 0 && idx < len(labels) {
			return labels[idx]
		}
	}
	return ""
}

func otColumnLabel(idx int, uiLang string) string {
	switch strings.ToLower(strings.TrimSpace(uiLang)) {
	case "tc":
		labels := []string{"撒母耳記／列王紀", "歷代志", "其他平行經文"}
		if idx >= 0 && idx < len(labels) {
			return labels[idx]
		}
	case "sc":
		labels := []string{"撒母耳记／列王纪", "历代志", "其他平行经文"}
		if idx >= 0 && idx < len(labels) {
			return labels[idx]
		}
	default:
		labels := []string{"Samuel–Kings", "Chronicles", "Other Passages"}
		if idx >= 0 && idx < len(labels) {
			return labels[idx]
		}
	}
	return ""
}

func ListHarmony(dbPath, corpus, uiLang, query string) []HarmonyItem {
	out := []HarmonyItem{}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	corpus = strings.ToLower(strings.TrimSpace(corpus))
	if corpus != "ot" && corpus != "gospel" {
		corpus = "gospel"
	}
	q := `SELECT id, corpus, harmony_order, era_en, era_tc, era_sc, parallel_type, parallel_type_tc, parallel_type_sc,
	      topic_en, topic_tc, topic_sc, is_unique, stream_count, col1, col2, col3, col4, extra, refs
	      FROM harmony WHERE corpus = ?`
	args := []any{corpus}
	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + query + "%"
		q += ` AND (id LIKE ? OR topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR era_en LIKE ? OR era_tc LIKE ? OR era_sc LIKE ? OR refs LIKE ?)`
		args = append(args, like, like, like, like, like, like, like, like)
	}
	q += ` ORDER BY harmony_order`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it HarmonyItem
		var eraEN, eraTC, eraSC, ptEN, ptTC, ptSC, topEN, topTC, topSC string
		var isUnique int
		if err := rows.Scan(
			&it.ID, &it.Corpus, &it.Order,
			&eraEN, &eraTC, &eraSC,
			&ptEN, &ptTC, &ptSC,
			&topEN, &topTC, &topSC,
			&isUnique, &it.StreamCount,
			&it.Col1, &it.Col2, &it.Col3, &it.Col4, &it.Extra, &it.Refs,
		); err != nil {
			continue
		}
		it.EraEN = eraEN
		it.Era = pickLangCol(uiLang, eraEN, eraTC, eraSC)
		it.ParallelTypeEN = ptEN
		it.ParallelType = pickLangCol(uiLang, ptEN, ptTC, ptSC)
		it.TopicEN = topEN
		it.Topic = pickLangCol(uiLang, topEN, topTC, topSC)
		it.IsUnique = isUnique != 0
		out = append(out, it)
	}
	return out
}

func FetchHarmonyDetail(dbPath, biblePath, bible, uiLang, id string) *HarmonyDetail {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var it HarmonyItem
	var eraEN, eraTC, eraSC, ptEN, ptTC, ptSC, topEN, topTC, topSC string
	var isUnique int
	err = conn.QueryRow(
		`SELECT id, corpus, harmony_order, era_en, era_tc, era_sc, parallel_type, parallel_type_tc, parallel_type_sc,
		 topic_en, topic_tc, topic_sc, is_unique, stream_count, col1, col2, col3, col4, extra, refs
		 FROM harmony WHERE id = ? LIMIT 1`,
		strings.TrimSpace(id),
	).Scan(
		&it.ID, &it.Corpus, &it.Order,
		&eraEN, &eraTC, &eraSC,
		&ptEN, &ptTC, &ptSC,
		&topEN, &topTC, &topSC,
		&isUnique, &it.StreamCount,
		&it.Col1, &it.Col2, &it.Col3, &it.Col4, &it.Extra, &it.Refs,
	)
	if err != nil {
		return nil
	}
	it.EraEN = eraEN
	it.Era = pickLangCol(uiLang, eraEN, eraTC, eraSC)
	it.ParallelTypeEN = ptEN
	it.ParallelType = pickLangCol(uiLang, ptEN, ptTC, ptSC)
	it.TopicEN = topEN
	it.Topic = pickLangCol(uiLang, topEN, topTC, topSC)
	it.IsUnique = isUnique != 0

	kind := "harmony_gospel"
	colRefs := []string{it.Col1, it.Col2, it.Col3, it.Col4, it.Extra}
	if it.Corpus == "ot" {
		kind = "harmony_ot"
		colRefs = []string{it.Col1, it.Col2, it.Col3}
	}

	streamRefs := map[int][][3]int{}
	var allRefs [][3]int
	rows, err := conn.Query(
		`SELECT stream_idx, book, chapter, verse FROM verse_index WHERE kind = ? AND item_id = ? ORDER BY stream_idx, seq`,
		kind, it.ID,
	)
	if err == nil {
		for rows.Next() {
			var sidx, b, c, v int
			if err := rows.Scan(&sidx, &b, &c, &v); err == nil {
				ref := [3]int{b, c, v}
				streamRefs[sidx] = append(streamRefs[sidx], ref)
				allRefs = append(allRefs, ref)
			}
		}
		rows.Close()
	}

	streams := []CollectionStream{}
	for idx, colRef := range colRefs {
		refs := streamRefs[idx]
		if colRef == "" && len(refs) == 0 {
			continue
		}
		verses := FetchVersesByRef(biblePath, bible, uiLang, refs)
		if verses == nil {
			verses = []SearchVerseResult{}
		}
		lbl := gospelColumnLabel(idx, uiLang)
		if it.Corpus == "ot" {
			lbl = otColumnLabel(idx, uiLang)
		}
		streams = append(streams, CollectionStream{
			Idx:    idx,
			Label:  lbl,
			Ref:    colRef,
			Verses: verses,
		})
	}
	allVerses := FetchVersesByRef(biblePath, bible, uiLang, allRefs)
	if allVerses == nil {
		allVerses = []SearchVerseResult{}
	}
	return &HarmonyDetail{
		Item:      it,
		Streams:   streams,
		AllVerses: allVerses,
	}
}

func ListParallels(dbPath, uiLang, query string) []ParallelItem {
	out := []ParallelItem{}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	q := `SELECT id, sort_order, category_en, category_tc, category_sc, parallel_type, parallel_type_tc, parallel_type_sc,
	      topic_en, topic_tc, topic_sc, stream_count, book_count, refs, streams_json
	      FROM parallels`
	var args []any
	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + query + "%"
		q += ` WHERE id LIKE ? OR topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR category_en LIKE ? OR category_tc LIKE ? OR category_sc LIKE ? OR refs LIKE ?`
		args = append(args, like, like, like, like, like, like, like, like)
	}
	q += ` ORDER BY sort_order`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it ParallelItem
		var catEN, catTC, catSC, ptEN, ptTC, ptSC, topEN, topTC, topSC, streamsJSON string
		if err := rows.Scan(
			&it.ID, &it.SortOrder,
			&catEN, &catTC, &catSC,
			&ptEN, &ptTC, &ptSC,
			&topEN, &topTC, &topSC,
			&it.StreamCount, &it.BookCount, &it.Refs, &streamsJSON,
		); err != nil {
			continue
		}
		it.CategoryEN = catEN
		it.Category = pickLangCol(uiLang, catEN, catTC, catSC)
		it.ParallelTypeEN = ptEN
		it.ParallelType = pickLangCol(uiLang, ptEN, ptTC, ptSC)
		it.TopicEN = topEN
		it.Topic = pickLangCol(uiLang, topEN, topTC, topSC)
		_ = json.Unmarshal([]byte(streamsJSON), &it.Streams)
		if it.Streams == nil {
			it.Streams = []StreamMeta{}
		}
		out = append(out, it)
	}
	return out
}

func FetchParallelDetail(dbPath, biblePath, bible, uiLang, id string) *ParallelDetail {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var it ParallelItem
	var catEN, catTC, catSC, ptEN, ptTC, ptSC, topEN, topTC, topSC, streamsJSON string
	err = conn.QueryRow(
		`SELECT id, sort_order, category_en, category_tc, category_sc, parallel_type, parallel_type_tc, parallel_type_sc,
		 topic_en, topic_tc, topic_sc, stream_count, book_count, refs, streams_json
		 FROM parallels WHERE id = ? LIMIT 1`,
		strings.TrimSpace(id),
	).Scan(
		&it.ID, &it.SortOrder,
		&catEN, &catTC, &catSC,
		&ptEN, &ptTC, &ptSC,
		&topEN, &topTC, &topSC,
		&it.StreamCount, &it.BookCount, &it.Refs, &streamsJSON,
	)
	if err != nil {
		return nil
	}
	it.CategoryEN = catEN
	it.Category = pickLangCol(uiLang, catEN, catTC, catSC)
	it.ParallelTypeEN = ptEN
	it.ParallelType = pickLangCol(uiLang, ptEN, ptTC, ptSC)
	it.TopicEN = topEN
	it.Topic = pickLangCol(uiLang, topEN, topTC, topSC)
	_ = json.Unmarshal([]byte(streamsJSON), &it.Streams)

	streamRefs := map[int][][3]int{}
	var allRefs [][3]int
	rows, err := conn.Query(
		`SELECT stream_idx, book, chapter, verse FROM verse_index WHERE kind = 'parallel' AND item_id = ? ORDER BY stream_idx, seq`,
		it.ID,
	)
	if err == nil {
		for rows.Next() {
			var sidx, b, c, v int
			if err := rows.Scan(&sidx, &b, &c, &v); err == nil {
				ref := [3]int{b, c, v}
				streamRefs[sidx] = append(streamRefs[sidx], ref)
				allRefs = append(allRefs, ref)
			}
		}
		rows.Close()
	}

	streams := []CollectionStream{}
	for _, meta := range it.Streams {
		refs := streamRefs[meta.Idx]
		verses := FetchVersesByRef(biblePath, bible, uiLang, refs)
		if verses == nil {
			verses = []SearchVerseResult{}
		}
		streams = append(streams, CollectionStream{
			Idx:    meta.Idx,
			Label:  meta.Label,
			Ref:    meta.Label,
			Verses: verses,
		})
	}
	bookCounts, chapterCounts := CountPresentVerses(biblePath, allRefs)
	allVerses := FetchVersesByRef(biblePath, bible, uiLang, allRefs)
	if allVerses == nil {
		allVerses = []SearchVerseResult{}
	}
	return &ParallelDetail{
		Item:          it,
		Streams:       streams,
		AllVerses:     allVerses,
		BookCounts:    bookCounts,
		ChapterCounts: chapterCounts,
	}
}

func ListPromises(dbPath, uiLang, query string) []PromiseItem {
	out := []PromiseItem{}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	q := `SELECT id, sort_order, category_en, category_tc, category_sc, topic_en, topic_tc, topic_sc, verse_count, book_count, passages FROM promises`
	var args []any
	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + query + "%"
		q += ` WHERE id LIKE ? OR topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR category_en LIKE ? OR category_tc LIKE ? OR category_sc LIKE ? OR passages LIKE ?`
		args = append(args, like, like, like, like, like, like, like, like)
	}
	q += ` ORDER BY sort_order`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it PromiseItem
		var catEN, catTC, catSC, topEN, topTC, topSC string
		if err := rows.Scan(
			&it.ID, &it.SortOrder,
			&catEN, &catTC, &catSC,
			&topEN, &topTC, &topSC,
			&it.VerseCount, &it.BookCount, &it.Passages,
		); err != nil {
			continue
		}
		it.CategoryEN = catEN
		it.Category = pickLangCol(uiLang, catEN, catTC, catSC)
		it.TopicEN = topEN
		it.Topic = pickLangCol(uiLang, topEN, topTC, topSC)
		out = append(out, it)
	}
	return out
}

func FetchPromiseDetail(dbPath, biblePath, bible, uiLang, id string, limit int) *PromiseDetail {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var it PromiseItem
	var catEN, catTC, catSC, topEN, topTC, topSC string
	err = conn.QueryRow(
		`SELECT id, sort_order, category_en, category_tc, category_sc, topic_en, topic_tc, topic_sc, verse_count, book_count, passages
		 FROM promises WHERE id = ? LIMIT 1`,
		strings.TrimSpace(id),
	).Scan(
		&it.ID, &it.SortOrder,
		&catEN, &catTC, &catSC,
		&topEN, &topTC, &topSC,
		&it.VerseCount, &it.BookCount, &it.Passages,
	)
	if err != nil {
		return nil
	}
	it.CategoryEN = catEN
	it.Category = pickLangCol(uiLang, catEN, catTC, catSC)
	it.TopicEN = topEN
	it.Topic = pickLangCol(uiLang, topEN, topTC, topSC)

	var allRefs [][3]int
	rows, err := conn.Query(
		`SELECT book, chapter, verse FROM verse_index WHERE kind = 'promise' AND item_id = ? ORDER BY seq`,
		it.ID,
	)
	if err == nil {
		for rows.Next() {
			var b, c, v int
			if err := rows.Scan(&b, &c, &v); err == nil {
				allRefs = append(allRefs, [3]int{b, c, v})
			}
		}
		rows.Close()
	}
	bookCounts, chapterCounts := CountPresentVerses(biblePath, allRefs)
	refs := allRefs
	limited := false
	if limit > 0 && len(refs) > limit {
		refs = refs[:limit]
		limited = true
	}
	verses := FetchVersesByRef(biblePath, bible, uiLang, refs)
	if verses == nil {
		verses = []SearchVerseResult{}
	}
	return &PromiseDetail{
		Item:          it,
		Verses:        verses,
		BookCounts:    bookCounts,
		ChapterCounts: chapterCounts,
		LimitReached:  limited,
	}
}

// FindCollectionsByBCV returns all Harmony, Parallel, and Promise entries touching a verse (v > 0) or chapter (v == 0).
func FindCollectionsByBCV(dbPath, uiLang string, b, c, v int) map[string][]VerseCollectionHit {
	out := map[string][]VerseCollectionHit{
		"harmony":   {},
		"parallels": {},
		"promises":  {},
	}
	if b <= 0 || c <= 0 {
		return out
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}

	whereClause := "vi.book = ? AND vi.chapter = ?"
	baseArgs := []any{b, c}
	if v > 0 {
		whereClause += " AND vi.verse = ?"
		baseArgs = append(baseArgs, v)
	}

	// Harmony (Gospel + OT)
	hRows, err := conn.Query(
		`SELECT DISTINCT h.id, h.corpus, h.harmony_order, h.era_en, h.era_tc, h.era_sc, h.topic_en, h.topic_tc, h.topic_sc, h.refs
		 FROM verse_index vi JOIN harmony h ON vi.item_id = h.id
		 WHERE vi.kind IN ('harmony_gospel', 'harmony_ot') AND `+whereClause+`
		 ORDER BY h.corpus, h.harmony_order`,
		baseArgs...,
	)
	if err == nil {
		for hRows.Next() {
			var id, corpus, eraEN, eraTC, eraSC, topEN, topTC, topSC, refs string
			var order int
			if err := hRows.Scan(&id, &corpus, &order, &eraEN, &eraTC, &eraSC, &topEN, &topTC, &topSC, &refs); err == nil {
				kind := "harmony_gospel"
				if corpus == "ot" {
					kind = "harmony_ot"
				}
				out["harmony"] = append(out["harmony"], VerseCollectionHit{
					ID:       id,
					Kind:     kind,
					Corpus:   corpus,
					Topic:    pickLangCol(uiLang, topEN, topTC, topSC),
					Category: pickLangCol(uiLang, eraEN, eraTC, eraSC),
					Refs:     refs,
					Order:    order,
				})
			}
		}
		hRows.Close()
	}

	// Parallels
	pRows, err := conn.Query(
		`SELECT DISTINCT p.id, p.sort_order, p.category_en, p.category_tc, p.category_sc, p.topic_en, p.topic_tc, p.topic_sc, p.refs
		 FROM verse_index vi JOIN parallels p ON vi.item_id = p.id
		 WHERE vi.kind = 'parallel' AND `+whereClause+`
		 ORDER BY p.sort_order`,
		baseArgs...,
	)
	if err == nil {
		for pRows.Next() {
			var id, catEN, catTC, catSC, topEN, topTC, topSC, refs string
			var order int
			if err := pRows.Scan(&id, &order, &catEN, &catTC, &catSC, &topEN, &topTC, &topSC, &refs); err == nil {
				out["parallels"] = append(out["parallels"], VerseCollectionHit{
					ID:       id,
					Kind:     "parallel",
					Topic:    pickLangCol(uiLang, topEN, topTC, topSC),
					Category: pickLangCol(uiLang, catEN, catTC, catSC),
					Refs:     refs,
					Order:    order,
				})
			}
		}
		pRows.Close()
	}

	// Promises
	prRows, err := conn.Query(
		`SELECT DISTINCT pr.id, pr.sort_order, pr.category_en, pr.category_tc, pr.category_sc, pr.topic_en, pr.topic_tc, pr.topic_sc, pr.passages
		 FROM verse_index vi JOIN promises pr ON vi.item_id = pr.id
		 WHERE vi.kind = 'promise' AND `+whereClause+`
		 ORDER BY pr.sort_order`,
		baseArgs...,
	)
	if err == nil {
		for prRows.Next() {
			var id, catEN, catTC, catSC, topEN, topTC, topSC, passages string
			var order int
			if err := prRows.Scan(&id, &order, &catEN, &catTC, &catSC, &topEN, &topTC, &topSC, &passages); err == nil {
				out["promises"] = append(out["promises"], VerseCollectionHit{
					ID:       id,
					Kind:     "promise",
					Topic:    pickLangCol(uiLang, topEN, topTC, topSC),
					Category: pickLangCol(uiLang, catEN, catTC, catSC),
					Refs:     passages,
					Order:    order,
				})
			}
		}
		prRows.Close()
	}
	return out
}

// LookupCollectionForAPI resolves a Harmony, Parallel, or Promise entry by ID or title substring for the query engine.
func LookupCollectionForAPI(dbPath, kind, uiLang, query string) (string, string) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return "", ""
	}
	q := strings.TrimSpace(query)
	like := "%" + q + "%"
	switch strings.ToUpper(kind) {
	case "PROMISES", "PROMISE":
		var topEN, topTC, topSC, passages string
		err := conn.QueryRow(
			`SELECT topic_en, topic_tc, topic_sc, passages FROM promises
			 WHERE id = ? OR topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR category_en LIKE ?
			 ORDER BY CASE WHEN id = ? THEN 0 ELSE 1 END, sort_order LIMIT 1`,
			q, like, like, like, like, q,
		).Scan(&topEN, &topTC, &topSC, &passages)
		if err == nil {
			return pickLangCol(uiLang, topEN, topTC, topSC), passages
		}
	case "PARALLEL", "PARALLELS":
		var topEN, topTC, topSC, refs string
		err := conn.QueryRow(
			`SELECT topic_en, topic_tc, topic_sc, refs FROM parallels
			 WHERE id = ? OR topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR category_en LIKE ?
			 ORDER BY CASE WHEN id = ? THEN 0 ELSE 1 END, sort_order LIMIT 1`,
			q, like, like, like, like, q,
		).Scan(&topEN, &topTC, &topSC, &refs)
		if err == nil {
			return pickLangCol(uiLang, topEN, topTC, topSC), strings.ReplaceAll(refs, "||", ";")
		}
	case "HARMONY":
		var topEN, topTC, topSC, refs string
		err := conn.QueryRow(
			`SELECT topic_en, topic_tc, topic_sc, refs FROM harmony
			 WHERE id = ? OR topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR era_en LIKE ?
			 ORDER BY CASE WHEN id = ? THEN 0 ELSE 1 END, corpus, harmony_order LIMIT 1`,
			q, like, like, like, like, q,
		).Scan(&topEN, &topTC, &topSC, &refs)
		if err == nil {
			return pickLangCol(uiLang, topEN, topTC, topSC), strings.ReplaceAll(refs, "||", ";")
		}
	}
	return "", ""
}
