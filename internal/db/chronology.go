package db

import (
	"os"
	"path/filepath"
	"strings"
)

// ChronologyEvent represents one rich scholarly chronology entry from chronology.sqlite.
type ChronologyEvent struct {
	ID             int    `json:"id"`
	Year           string `json:"year"`
	YearSort       int    `json:"year_sort"`
	Era            string `json:"era"`
	Scope          string `json:"scope"`
	Event          string `json:"event"`
	Reference      string `json:"reference"`
	Linked         bool   `json:"linked"`
	AltDates       string `json:"alt_dates"`
	AnchorEvidence string `json:"anchor_evidence"`
	Confidence     string `json:"confidence"`
	Analysis       string `json:"analysis"`
	Dataset        string `json:"dataset"`
}

// ChronologyMeta describes available filters for a language in chronology.sqlite.
type ChronologyMeta struct {
	Available   bool     `json:"available"`
	Eras        []string `json:"eras"`
	Scopes      []string `json:"scopes"`
	Confidences []string `json:"confidences"`
	Total       int      `json:"total"`
}

// BookTimelineSummary is a lightweight index item for the 66 book timelines.
type BookTimelineSummary struct {
	BookID            int    `json:"book_id"`
	Title             string `json:"title"`
	DateRange         string `json:"date_range"`
	OverallConfidence string `json:"overall_confidence"`
	ImageFile         string `json:"image_file"`
	RowCount          int    `json:"row_count"`
}

// BookTimelineRow is a single dated event row in a book-by-book timeline.
type BookTimelineRow struct {
	RowOrder   int    `json:"row_order"`
	Date       string `json:"date"`
	Event      string `json:"event"`
	Reference  string `json:"reference"`
	Linked     bool   `json:"linked"`
	Confidence string `json:"confidence"`
	Notes      string `json:"notes"`
}

// BookTimeline is the complete timeline payload for one canonical book (1..66).
type BookTimeline struct {
	BookID            int               `json:"book_id"`
	Lang              string            `json:"lang"`
	Title             string            `json:"title"`
	CanonOrder        string            `json:"canon_order"`
	DateRange         string            `json:"date_range"`
	Composition       string            `json:"composition"`
	Anchors           string            `json:"anchors"`
	OverallConfidence string            `json:"overall_confidence"`
	Overview          string            `json:"overview"`
	Debates           string            `json:"debates"`
	CrossRefs         string            `json:"cross_refs"`
	ImageFile         string            `json:"image_file"`
	ImageURL          string            `json:"image_url"`
	HasImage          bool              `json:"has_image"`
	Rows              []BookTimelineRow `json:"rows"`
}

// NormalizeChronologyLang maps UI language codes ("eng", "en", "tc", "sc") to DB lang keys.
func NormalizeChronologyLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "tc", "zh-hant", "zh_hant", "traditional":
		return "tc"
	case "sc", "zh-hans", "zh_hans", "simplified":
		return "sc"
	default:
		return "en"
	}
}

func chronologyDBPath(dataDir string) string {
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, "chronology.sqlite")
}

// FetchChronologyMeta returns the distinct eras, scopes, and confidence ratings for a language.
func FetchChronologyMeta(dataDir, lang string) ChronologyMeta {
	meta := ChronologyMeta{
		Eras:        []string{},
		Scopes:      []string{"OT", "LXX", "NT"},
		Confidences: []string{"High", "Medium", "Low", "Debated"},
	}
	d, err := OpenReadOnly(chronologyDBPath(dataDir))
	if err != nil {
		return meta
	}
	l := NormalizeChronologyLang(lang)
	_ = d.QueryRow(`SELECT COUNT(*) FROM events WHERE lang = ?`, l).Scan(&meta.Total)
	if meta.Total == 0 {
		return meta
	}
	meta.Available = true
	rows, err := d.Query(`SELECT era FROM events WHERE lang = ? GROUP BY era ORDER BY MIN(sort_order)`, l)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var era string
			if rows.Scan(&era) == nil && era != "" {
				meta.Eras = append(meta.Eras, era)
			}
		}
	}
	return meta
}

// FetchChronologyEvents queries chronology.sqlite with optional filters.
func FetchChronologyEvents(dataDir, lang, query, scope, era, confidence string) ([]ChronologyEvent, bool) {
	d, err := OpenReadOnly(chronologyDBPath(dataDir))
	if err != nil {
		return nil, false
	}
	l := NormalizeChronologyLang(lang)
	rows, err := d.Query(`
		SELECT id, year, year_sort, era, scope, event, reference,
		       alt_dates, anchor_evidence, confidence, analysis, dataset
		FROM events
		WHERE lang = ?
		ORDER BY year_sort ASC, sort_order ASC`, l)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	lq := strings.ToLower(strings.TrimSpace(query))
	scope = strings.TrimSpace(scope)
	era = strings.TrimSpace(era)
	confidence = strings.TrimSpace(confidence)

	out := make([]ChronologyEvent, 0, 140)
	for rows.Next() {
		var ev ChronologyEvent
		if err := rows.Scan(
			&ev.ID, &ev.Year, &ev.YearSort, &ev.Era, &ev.Scope, &ev.Event, &ev.Reference,
			&ev.AltDates, &ev.AnchorEvidence, &ev.Confidence, &ev.Analysis, &ev.Dataset,
		); err != nil {
			continue
		}
		if scope != "" && !strings.EqualFold(scope, "all") {
			switch strings.ToUpper(scope) {
			case "OT":
				if ev.Scope != "OT" && ev.Scope != "Both" {
					continue
				}
			case "LXX":
				if ev.Scope != "LXX" {
					continue
				}
			case "NT":
				if ev.Scope != "NT" {
					continue
				}
			default:
				if !strings.EqualFold(ev.Scope, scope) {
					continue
				}
			}
		}
		if era != "" && !strings.EqualFold(era, "all") && ev.Era != era {
			continue
		}
		if confidence != "" && !strings.EqualFold(confidence, "all") && !strings.EqualFold(ev.Confidence, confidence) {
			continue
		}
		if lq != "" {
			haystack := strings.ToLower(ev.Year + " " + ev.Era + " " + ev.Event + " " + ev.Reference + " " + ev.AltDates + " " + ev.AnchorEvidence + " " + ev.Analysis)
			if !strings.Contains(haystack, lq) {
				continue
			}
		}
		out = append(out, ev)
	}
	return out, true
}

// ListBookTimelines returns summaries for all 66 books in the requested language.
func ListBookTimelines(dataDir, lang string) []BookTimelineSummary {
	d, err := OpenReadOnly(chronologyDBPath(dataDir))
	if err != nil {
		return []BookTimelineSummary{}
	}
	l := NormalizeChronologyLang(lang)
	rows, err := d.Query(`
		SELECT bt.book_id, bt.title, bt.date_range, bt.overall_confidence, bt.image_file,
		       (SELECT COUNT(*) FROM book_timeline_rows r WHERE r.book_id = bt.book_id AND r.lang = bt.lang)
		FROM book_timelines bt
		WHERE bt.lang = ?
		ORDER BY bt.book_id ASC`, l)
	if err != nil {
		return []BookTimelineSummary{}
	}
	defer rows.Close()

	out := make([]BookTimelineSummary, 0, 66)
	for rows.Next() {
		var s BookTimelineSummary
		if rows.Scan(&s.BookID, &s.Title, &s.DateRange, &s.OverallConfidence, &s.ImageFile, &s.RowCount) == nil {
			out = append(out, s)
		}
	}
	return out
}

// FetchBookTimeline returns the full timeline for a single canonical book (1..66).
func FetchBookTimeline(dataDir, lang string, bookID int) (*BookTimeline, bool) {
	if bookID < 1 || bookID > 66 {
		return nil, false
	}
	d, err := OpenReadOnly(chronologyDBPath(dataDir))
	if err != nil {
		return nil, false
	}
	l := NormalizeChronologyLang(lang)
	var bt BookTimeline
	err = d.QueryRow(`
		SELECT book_id, lang, title, canon_order, date_range, composition,
		       anchors, overall_confidence, overview, debates, cross_refs, image_file
		FROM book_timelines
		WHERE book_id = ? AND lang = ?`, bookID, l).Scan(
		&bt.BookID, &bt.Lang, &bt.Title, &bt.CanonOrder, &bt.DateRange, &bt.Composition,
		&bt.Anchors, &bt.OverallConfidence, &bt.Overview, &bt.Debates, &bt.CrossRefs, &bt.ImageFile,
	)
	if err != nil {
		return nil, false
	}
	if bt.ImageFile != "" {
		bt.ImageURL = "/timelines/books/" + l + "/" + bt.ImageFile
		imgPath := filepath.Join(dataDir, "timelines", "books", l, bt.ImageFile)
		if _, err := os.Stat(imgPath); err == nil {
			bt.HasImage = true
		}
	}
	bt.Rows = []BookTimelineRow{}
	rows, err := d.Query(`
		SELECT row_order, date, event, reference, confidence, notes
		FROM book_timeline_rows
		WHERE book_id = ? AND lang = ?
		ORDER BY row_order ASC`, bookID, l)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var r BookTimelineRow
			if rows.Scan(&r.RowOrder, &r.Date, &r.Event, &r.Reference, &r.Confidence, &r.Notes) == nil {
				bt.Rows = append(bt.Rows, r)
			}
		}
	}
	return &bt, true
}
