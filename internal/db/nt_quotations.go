package db

import (
	"database/sql"
	"strings"
)

// NTQuotation represents a curated New Testament quotation of the Old Testament
// aligned across NT (ABT), OT Masoretic Text (ABT), and OT Septuagint (ABT-LXX).
type NTQuotation struct {
	ID              string `json:"id"`
	SortOrder       int    `json:"sort_order"`
	NTBook          int    `json:"nt_book"`
	NTChapter       int    `json:"nt_chapter"`
	NTVerse         int    `json:"nt_verse"`
	NTRef           string `json:"nt_ref"`
	NTRefEN         string `json:"nt_ref_en"`
	OTBook          int    `json:"ot_book"`
	OTChapter       int    `json:"ot_chapter"`
	OTVerse         int    `json:"ot_verse"`
	OTRef           string `json:"ot_ref"`
	OTRefEN         string `json:"ot_ref_en"`
	LXXRefEN        string `json:"lxx_ref_en"`
	SourceAlignment string `json:"source_alignment"`
	Speaker         string `json:"speaker"`
	Category        string `json:"category"`
	NTText          string `json:"nt_text"`
	OTMTText        string `json:"ot_mt_text"`
	OTLXXText       string `json:"ot_lxx_text"`
	Note            string `json:"note"`
}

const ntQuotationSelectCols = `
	id, sort_order,
	nt_book, nt_chapter, nt_verse, nt_ref_en, nt_ref_tc, nt_ref_sc,
	ot_book, ot_chapter, ot_verse, ot_ref_en, ot_ref_tc, ot_ref_sc,
	lxx_ref_en, source_alignment,
	speaker_en, speaker_tc, speaker_sc, category,
	nt_abt_en, ot_mt_abt_en, ot_lxx_abt_en,
	nt_abt_tc, ot_mt_abt_tc, ot_lxx_abt_tc,
	nt_abt_sc, ot_mt_abt_sc, ot_lxx_abt_sc,
	note_en, note_tc, note_sc`

func scanNTQuotation(rows *sql.Rows, uiLang string) (NTQuotation, error) {
	var q NTQuotation
	var ntRefEN, ntRefTC, ntRefSC string
	var otRefEN, otRefTC, otRefSC string
	var spkEN, spkTC, spkSC string
	var ntEN, mtEN, lxxEN string
	var ntTC, mtTC, lxxTC string
	var ntSC, mtSC, lxxSC string
	var noteEN, noteTC, noteSC string
	err := rows.Scan(
		&q.ID, &q.SortOrder,
		&q.NTBook, &q.NTChapter, &q.NTVerse, &ntRefEN, &ntRefTC, &ntRefSC,
		&q.OTBook, &q.OTChapter, &q.OTVerse, &otRefEN, &otRefTC, &otRefSC,
		&q.LXXRefEN, &q.SourceAlignment,
		&spkEN, &spkTC, &spkSC, &q.Category,
		&ntEN, &mtEN, &lxxEN,
		&ntTC, &mtTC, &lxxTC,
		&ntSC, &mtSC, &lxxSC,
		&noteEN, &noteTC, &noteSC,
	)
	if err != nil {
		return q, err
	}
	q.NTRefEN = ntRefEN
	q.OTRefEN = otRefEN
	q.NTRef = pickLangCol(uiLang, ntRefEN, ntRefTC, ntRefSC)
	q.OTRef = pickLangCol(uiLang, otRefEN, otRefTC, otRefSC)
	q.Speaker = pickLangCol(uiLang, spkEN, spkTC, spkSC)
	q.NTText = pickLangCol(uiLang, ntEN, ntTC, ntSC)
	q.OTMTText = pickLangCol(uiLang, mtEN, mtTC, mtSC)
	q.OTLXXText = pickLangCol(uiLang, lxxEN, lxxTC, lxxSC)
	q.Note = pickLangCol(uiLang, noteEN, noteTC, noteSC)
	return q, nil
}

// ListNTQuotations returns curated NT quotations of the OT from collections.sqlite.
func ListNTQuotations(dbPath, uiLang, query string) []NTQuotation {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return []NTQuotation{}
	}
	q := strings.TrimSpace(query)
	var rows *sql.Rows
	if q == "" {
		rows, err = conn.Query(`SELECT ` + ntQuotationSelectCols + ` FROM nt_ot_quotations ORDER BY sort_order`)
	} else {
		like := "%" + q + "%"
		rows, err = conn.Query(
			`SELECT `+ntQuotationSelectCols+` FROM nt_ot_quotations
			 WHERE id LIKE ? OR nt_ref_en LIKE ? OR nt_ref_tc LIKE ? OR nt_ref_sc LIKE ?
			    OR ot_ref_en LIKE ? OR ot_ref_tc LIKE ? OR ot_ref_sc LIKE ? OR lxx_ref_en LIKE ?
			    OR source_alignment LIKE ? OR category LIKE ?
			    OR speaker_en LIKE ? OR speaker_tc LIKE ? OR speaker_sc LIKE ?
			    OR nt_abt_en LIKE ? OR ot_mt_abt_en LIKE ? OR ot_lxx_abt_en LIKE ?
			    OR nt_abt_tc LIKE ? OR ot_mt_abt_tc LIKE ? OR ot_lxx_abt_tc LIKE ?
			    OR nt_abt_sc LIKE ? OR ot_mt_abt_sc LIKE ? OR ot_lxx_abt_sc LIKE ?
			    OR note_en LIKE ? OR note_tc LIKE ? OR note_sc LIKE ?
			 ORDER BY sort_order`,
			like, like, like, like,
			like, like, like, like,
			like, like,
			like, like, like,
			like, like, like,
			like, like, like,
			like, like, like,
			like, like, like,
		)
	}
	if err != nil {
		return []NTQuotation{}
	}
	defer rows.Close()

	out := []NTQuotation{}
	for rows.Next() {
		if item, err := scanNTQuotation(rows, uiLang); err == nil {
			out = append(out, item)
		}
	}
	return out
}

// FindNTQuotationsByScope returns all NT quotations matching the given book/chapter/verse
// on either the NT side (the quotation) or the OT side (the quoted verse).
func FindNTQuotationsByScope(dbPath, uiLang string, book, chapter, verse int) []NTQuotation {
	if book <= 0 {
		return []NTQuotation{}
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return []NTQuotation{}
	}
	var where string
	var args []any
	if chapter <= 0 {
		where = `(nt_book = ? OR ot_book = ?)`
		args = []any{book, book}
	} else if verse <= 0 {
		where = `((nt_book = ? AND nt_chapter = ?) OR (ot_book = ? AND ot_chapter = ?))`
		args = []any{book, chapter, book, chapter}
	} else {
		where = `((nt_book = ? AND nt_chapter = ? AND nt_verse = ?) OR (ot_book = ? AND ot_chapter = ? AND ot_verse = ?))`
		args = []any{book, chapter, verse, book, chapter, verse}
	}
	rows, err := conn.Query(
		`SELECT `+ntQuotationSelectCols+` FROM nt_ot_quotations WHERE `+where+` ORDER BY sort_order`,
		args...,
	)
	if err != nil {
		return []NTQuotation{}
	}
	defer rows.Close()

	out := []NTQuotation{}
	for rows.Next() {
		if item, err := scanNTQuotation(rows, uiLang); err == nil {
			out = append(out, item)
		}
	}
	return out
}
