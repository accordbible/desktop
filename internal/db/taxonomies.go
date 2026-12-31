package db

import (
	"database/sql"
	"encoding/json"
	"strings"
)

// TaxonomyItem represents one curated entry across the 6 biblical reference lists:
// prayer, miracle, parable, prophecy, divine_name, structure.
type TaxonomyItem struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	SortOrder       int    `json:"sort_order"`
	Book            int    `json:"b"`
	Chapter         int    `json:"c"`
	Verse           int    `json:"v"`
	Book2           int    `json:"b2,omitempty"`
	Chapter2        int    `json:"c2,omitempty"`
	Verse2          int    `json:"v2,omitempty"`
	Category        string `json:"category"`
	Title           string `json:"title"`
	Ref             string `json:"ref"`
	Ref2            string `json:"ref2,omitempty"`
	PassageRef      string `json:"passage_ref,omitempty"`
	Speaker         string `json:"speaker,omitempty"`
	Setting         string `json:"setting,omitempty"`
	Petition        string `json:"petition,omitempty"`
	Outcome         string `json:"outcome,omitempty"`
	Agent           string `json:"agent,omitempty"`
	Location        string `json:"location,omitempty"`
	Parallels       string `json:"parallels,omitempty"`
	AtlasMap        string `json:"atlas_map,omitempty"`
	Infographic     string `json:"infographic,omitempty"`
	Teaching        string `json:"teaching,omitempty"`
	Summary         string `json:"summary,omitempty"`
	Detail          string `json:"detail,omitempty"`
	Fulfillment     string `json:"fulfillment,omitempty"`
	OriginalText    string `json:"original_text,omitempty"`
	Transliteration string `json:"transliteration,omitempty"`
	Meaning         string `json:"meaning,omitempty"`
	Text            string `json:"text,omitempty"`
	OTLXXText       string `json:"ot_lxx_text,omitempty"`
	NTText          string `json:"nt_text,omitempty"`
}

// DirectSpeechItem represents one cleaned direct speech span ("Who Speaks to Whom").
type DirectSpeechItem struct {
	ID             string `json:"id"`
	SortOrder      int    `json:"sort_order"`
	Book           int    `json:"b"`
	Chapter        int    `json:"c"`
	StartVerse     int    `json:"start_verse"`
	EndVerse       int    `json:"end_verse"`
	Ref            string `json:"ref"`
	Speaker        string `json:"speaker"`
	SpeakerEN      string `json:"speaker_en"`
	Addressee      string `json:"addressee"`
	SpeechGenre    string `json:"speech_genre"`
	ABEID          string `json:"abe_id,omitempty"`
	IsCleanSpeaker bool   `json:"is_clean_speaker"`
	SpeechText     string `json:"speech_text"`
}

type DirectSpeechFacet struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type DirectSpeechFacets struct {
	Speakers []DirectSpeechFacet `json:"speakers"`
	Genres   []DirectSpeechFacet `json:"genres"`
	Total    int                 `json:"total"`
}

const taxonomySelectCols = `
	id, kind, sort_order, book, chapter, verse, book2, chapter2, verse2,
	category, title_en, title_tc, title_sc,
	ref_en, ref_tc, ref_sc, ref2_en, ref2_tc, ref2_sc, payload_json`

func pickMapLang(m map[string]string, base, uiLang string) string {
	return pickLangCol(uiLang, m[base+"_en"], m[base+"_tc"], m[base+"_sc"])
}

func scanTaxonomy(rows *sql.Rows, uiLang string) (TaxonomyItem, error) {
	var it TaxonomyItem
	var tEN, tTC, tSC, rEN, rTC, rSC, r2EN, r2TC, r2SC, payloadStr string
	err := rows.Scan(
		&it.ID, &it.Kind, &it.SortOrder,
		&it.Book, &it.Chapter, &it.Verse,
		&it.Book2, &it.Chapter2, &it.Verse2,
		&it.Category, &tEN, &tTC, &tSC,
		&rEN, &rTC, &rSC, &r2EN, &r2TC, &r2SC, &payloadStr,
	)
	if err != nil {
		return it, err
	}
	it.Title = pickLangCol(uiLang, tEN, tTC, tSC)
	it.Ref = pickLangCol(uiLang, rEN, rTC, rSC)
	it.Ref2 = pickLangCol(uiLang, r2EN, r2TC, r2SC)

	var p map[string]string
	if payloadStr != "" {
		_ = json.Unmarshal([]byte(payloadStr), &p)
	}
	if p != nil {
		it.PassageRef = p["passage_ref"]
		it.Speaker = pickMapLang(p, "speaker", uiLang)
		it.Setting = pickMapLang(p, "setting", uiLang)
		it.Petition = pickMapLang(p, "petition", uiLang)
		it.Outcome = pickMapLang(p, "outcome", uiLang)
		it.Agent = pickMapLang(p, "agent", uiLang)
		it.Location = pickMapLang(p, "location", uiLang)
		it.Parallels = p["parallels"]
		it.AtlasMap = p["atlas_map"]
		it.Infographic = p["infographic"]
		it.Teaching = pickMapLang(p, "teaching", uiLang)
		it.Summary = pickMapLang(p, "summary", uiLang)
		it.Detail = pickMapLang(p, "detail", uiLang)
		it.Fulfillment = pickMapLang(p, "fulfillment", uiLang)
		it.OriginalText = p["original_text"]
		it.Transliteration = p["transliteration"]
		it.Meaning = pickMapLang(p, "meaning", uiLang)
		if it.Kind == "prophecy" {
			it.Text = pickMapLang(p, "ot_abt", uiLang)
			it.OTLXXText = pickMapLang(p, "ot_lxx", uiLang)
			it.NTText = pickMapLang(p, "nt_abt", uiLang)
		} else {
			it.Text = pickMapLang(p, "abt", uiLang)
		}
	}
	return it, nil
}

// ListTaxonomies returns curated biblical taxonomy entries, optionally filtered by kind and search query.
func ListTaxonomies(dbPath, uiLang, kind, query string) []TaxonomyItem {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return []TaxonomyItem{}
	}
	var conds []string
	var args []any
	if k := strings.TrimSpace(kind); k != "" && k != "all" {
		conds = append(conds, "kind = ?")
		args = append(args, k)
	}
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		conds = append(conds, "(search_text LIKE ? OR payload_json LIKE ?)")
		args = append(args, like, like)
	}
	sqlStr := "SELECT " + taxonomySelectCols + " FROM taxonomies"
	if len(conds) > 0 {
		sqlStr += " WHERE " + strings.Join(conds, " AND ")
	}
	sqlStr += " ORDER BY kind, sort_order"

	rows, err := conn.Query(sqlStr, args...)
	if err != nil {
		return []TaxonomyItem{}
	}
	defer rows.Close()

	out := []TaxonomyItem{}
	for rows.Next() {
		if item, err := scanTaxonomy(rows, uiLang); err == nil {
			out = append(out, item)
		}
	}
	return out
}

// FindTaxonomiesByScope returns curated taxonomy entries anchored to the given book/chapter/verse
// (matching both primary reference and secondary NT fulfillment reference for Messianic Prophecies).
func FindTaxonomiesByScope(dbPath, uiLang string, book, chapter, verse int) []TaxonomyItem {
	if book <= 0 {
		return []TaxonomyItem{}
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return []TaxonomyItem{}
	}
	var where string
	var args []any
	if chapter <= 0 {
		where = "(book = ? OR book2 = ?)"
		args = []any{book, book}
	} else if verse <= 0 {
		where = "((book = ? AND chapter = ?) OR (book2 = ? AND chapter2 = ?))"
		args = []any{book, chapter, book, chapter}
	} else {
		where = "((book = ? AND chapter = ? AND verse = ?) OR (book2 = ? AND chapter2 = ? AND verse2 = ?))"
		args = []any{book, chapter, verse, book, chapter, verse}
	}
	rows, err := conn.Query(
		"SELECT "+taxonomySelectCols+" FROM taxonomies WHERE "+where+" ORDER BY kind, sort_order",
		args...,
	)
	if err != nil {
		return []TaxonomyItem{}
	}
	defer rows.Close()

	out := []TaxonomyItem{}
	for rows.Next() {
		if item, err := scanTaxonomy(rows, uiLang); err == nil {
			out = append(out, item)
		}
	}
	return out
}

// ListDirectSpeech queries cleaned direct speech spans with optional speaker, genre, text, book, and chapter filters.
func ListDirectSpeech(dbPath, uiLang, speakerEN, genre, query string, book, chapter, limit int) []DirectSpeechItem {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return []DirectSpeechItem{}
	}
	var conds []string
	var args []any
	if book > 0 {
		conds = append(conds, "book = ?")
		args = append(args, book)
		if chapter > 0 {
			conds = append(conds, "chapter = ?")
			args = append(args, chapter)
		}
	}
	if sp := strings.TrimSpace(speakerEN); sp != "" {
		conds = append(conds, "speaker_en = ?")
		args = append(args, sp)
	}
	if g := strings.TrimSpace(genre); g != "" {
		conds = append(conds, "speech_genre = ?")
		args = append(args, g)
	}
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		conds = append(conds, `(speaker_en LIKE ? OR speaker_tc LIKE ? OR speaker_sc LIKE ?
			OR addressee_en LIKE ? OR addressee_tc LIKE ? OR addressee_sc LIKE ?
			OR ref_en LIKE ? OR ref_tc LIKE ? OR ref_sc LIKE ? OR speech_en LIKE ?)`)
		args = append(args, like, like, like, like, like, like, like, like, like, like)
	}
	// When browsing globally without a specific book/chapter, show clean-speaker spans first
	if book <= 0 && strings.TrimSpace(query) == "" && strings.TrimSpace(speakerEN) == "" {
		conds = append(conds, "is_clean_speaker = 1")
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	sqlStr := `SELECT id, sort_order, book, chapter, start_verse, end_verse,
		ref_en, ref_tc, ref_sc, speaker_en, speaker_tc, speaker_sc,
		addressee_en, addressee_tc, addressee_sc, speech_genre, abe_id, is_clean_speaker, speech_en
		FROM direct_speech`
	if len(conds) > 0 {
		sqlStr += " WHERE " + strings.Join(conds, " AND ")
	}
	sqlStr += " ORDER BY sort_order LIMIT ?"
	args = append(args, limit)

	rows, err := conn.Query(sqlStr, args...)
	if err != nil {
		return []DirectSpeechItem{}
	}
	defer rows.Close()

	out := []DirectSpeechItem{}
	for rows.Next() {
		var it DirectSpeechItem
		var rEN, rTC, rSC, spEN, spTC, spSC, adEN, adTC, adSC string
		var cleanInt int
		if err := rows.Scan(
			&it.ID, &it.SortOrder, &it.Book, &it.Chapter, &it.StartVerse, &it.EndVerse,
			&rEN, &rTC, &rSC, &spEN, &spTC, &spSC,
			&adEN, &adTC, &adSC, &it.SpeechGenre, &it.ABEID, &cleanInt, &it.SpeechText,
		); err != nil {
			continue
		}
		it.Ref = pickLangCol(uiLang, rEN, rTC, rSC)
		it.SpeakerEN = spEN
		it.Speaker = pickLangCol(uiLang, spEN, spTC, spSC)
		it.Addressee = pickLangCol(uiLang, adEN, adTC, adSC)
		it.IsCleanSpeaker = cleanInt == 1
		out = append(out, it)
	}
	return out
}

// GetDirectSpeechFacets returns top clean speakers and all speech genres with counts.
func GetDirectSpeechFacets(dbPath, uiLang string) DirectSpeechFacets {
	res := DirectSpeechFacets{
		Speakers: []DirectSpeechFacet{},
		Genres:   []DirectSpeechFacet{},
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return res
	}
	_ = conn.QueryRow(`SELECT COUNT(*) FROM direct_speech WHERE is_clean_speaker = 1`).Scan(&res.Total)

	sRows, err := conn.Query(`
		SELECT speaker_en, MAX(speaker_tc), MAX(speaker_sc), COUNT(*) AS cnt
		FROM direct_speech
		WHERE is_clean_speaker = 1 AND speaker_en != ''
		GROUP BY speaker_en
		HAVING cnt >= 3
		ORDER BY cnt DESC, speaker_en
		LIMIT 60`)
	if err == nil {
		for sRows.Next() {
			var en, tc, sc string
			var cnt int
			if err := sRows.Scan(&en, &tc, &sc, &cnt); err == nil {
				res.Speakers = append(res.Speakers, DirectSpeechFacet{
					Value: en,
					Label: pickLangCol(uiLang, en, tc, sc),
					Count: cnt,
				})
			}
		}
		sRows.Close()
	}

	gRows, err := conn.Query(`
		SELECT speech_genre, COUNT(*) AS cnt
		FROM direct_speech
		WHERE speech_genre != ''
		GROUP BY speech_genre
		ORDER BY cnt DESC, speech_genre`)
	if err == nil {
		for gRows.Next() {
			var g string
			var cnt int
			if err := gRows.Scan(&g, &cnt); err == nil {
				res.Genres = append(res.Genres, DirectSpeechFacet{
					Value: g,
					Label: g,
					Count: cnt,
				})
			}
		}
		gRows.Close()
	}
	return res
}
