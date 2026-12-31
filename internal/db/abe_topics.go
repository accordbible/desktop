package db

import (
	"strings"
)

type ABECuratedTopic struct {
	TopicID   string `json:"topic_id"`
	Slug      string `json:"slug"`
	DomainKey string `json:"domain_key"`
	Domain    string `json:"domain"`
	Topic     string `json:"topic"`
	TopicEN   string `json:"topic_en"`
	Summary   string `json:"summary"`
}

type ABECuratedTopicVerse struct {
	Rank        int    `json:"rank"`
	Book        int    `json:"book"`
	Chapter     int    `json:"chapter"`
	Verse       int    `json:"verse"`
	Text        string `json:"text"`
	NoteCount   int    `json:"note_count"`
	Infographic string `json:"infographic"`
	AtlasMap    string `json:"atlas_map"`
}

type ABECuratedTopicDetail struct {
	Topic   ABECuratedTopic        `json:"topic"`
	Related []ABECuratedTopic      `json:"related"`
	Verses  []ABECuratedTopicVerse `json:"verses"`
}

func scanCuratedTopic(scan func(dest ...any) error, lang string) (ABECuratedTopic, string, error) {
	var t ABECuratedTopic
	var domEN, domTC, domSC, topEN, topTC, topSC, sumEN, sumTC, sumSC, relSlugs string
	err := scan(
		&t.TopicID, &t.Slug,
		&domEN, &domTC, &domSC,
		&topEN, &topTC, &topSC,
		&sumEN, &sumTC, &sumSC,
		&relSlugs,
	)
	if err != nil {
		return t, "", err
	}
	t.DomainKey = domEN
	t.Domain = pickLangCol(lang, domEN, domTC, domSC)
	t.TopicEN = topEN
	t.Topic = pickLangCol(lang, topEN, topTC, topSC)
	t.Summary = pickLangCol(lang, sumEN, sumTC, sumSC)
	return t, relSlugs, nil
}

const curatedTopicCols = `topic_id, slug, domain_en, domain_tc, domain_sc, topic_en, topic_tc, topic_sc, summary_en, summary_tc, summary_sc, related_slugs`

// ListABECuratedTopics returns curated topical studies from abe_index.sqlite,
// optionally filtered by English domain key and/or trilingual keyword query.
func ListABECuratedTopics(dataDir, lang, domain, query string) []ABECuratedTopic {
	out := []ABECuratedTopic{}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	sqlQ := `SELECT ` + curatedTopicCols + ` FROM curated_topics WHERE 1=1`
	var args []any
	if d := strings.TrimSpace(domain); d != "" {
		sqlQ += ` AND domain_en = ?`
		args = append(args, d)
	}
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		sqlQ += ` AND (topic_en LIKE ? OR topic_tc LIKE ? OR topic_sc LIKE ? OR summary_en LIKE ? OR summary_tc LIKE ? OR summary_sc LIKE ? OR domain_en LIKE ? OR domain_tc LIKE ? OR domain_sc LIKE ? OR slug LIKE ?)`
		for i := 0; i < 10; i++ {
			args = append(args, like)
		}
	}
	sqlQ += ` ORDER BY sort_order ASC`
	rows, err := conn.Query(sqlQ, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		if t, _, err := scanCuratedTopic(rows.Scan, lang); err == nil {
			out = append(out, t)
		}
	}
	return out
}

// GetABECuratedTopic returns a curated topic with its related topics and 10 ranked anchor verses.
// When biblePath is provided, verse text is loaded from the user's active Bible (VersesPlain-first);
// otherwise it falls back to the bundled ABT/ABT-TC/ABT-SC text.
func GetABECuratedTopic(dataDir, lang, biblePath, slugOrID string) *ABECuratedTopicDetail {
	key := strings.TrimSpace(slugOrID)
	if key == "" {
		return nil
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return nil
	}
	row := conn.QueryRow(
		`SELECT `+curatedTopicCols+` FROM curated_topics WHERE slug = ? OR topic_id = ? LIMIT 1`,
		key, strings.ToUpper(key),
	)
	topic, relSlugs, err := scanCuratedTopic(row.Scan, lang)
	if err != nil {
		return nil
	}

	related := []ABECuratedTopic{}
	for _, s := range strings.Split(relSlugs, ",") {
		slug := strings.TrimSpace(s)
		if slug == "" {
			continue
		}
		rRow := conn.QueryRow(`SELECT `+curatedTopicCols+` FROM curated_topics WHERE slug = ? LIMIT 1`, slug)
		if rt, _, err := scanCuratedTopic(rRow.Scan, lang); err == nil {
			related = append(related, rt)
		}
	}

	verses := []ABECuratedTopicVerse{}
	vRows, err := conn.Query(
		`SELECT rank, book, chapter, verse, abt_en, abt_tc, abt_sc, note_count, infographic, atlas_map
		 FROM curated_topic_verses WHERE topic_id = ? ORDER BY rank ASC`,
		topic.TopicID,
	)
	if err == nil {
		defer vRows.Close()
		for vRows.Next() {
			var v ABECuratedTopicVerse
			var en, tc, sc string
			if err := vRows.Scan(&v.Rank, &v.Book, &v.Chapter, &v.Verse, &en, &tc, &sc, &v.NoteCount, &v.Infographic, &v.AtlasMap); err == nil {
				text := ""
				if biblePath != "" {
					if plain := strings.TrimSpace(GetBibleVersePlain(biblePath, v.Book, v.Chapter, v.Verse)); plain != "" {
						text = plain
					}
				}
				if text == "" {
					text = pickLangCol(lang, en, tc, sc)
				}
				v.Text = text
				verses = append(verses, v)
			}
		}
	}

	return &ABECuratedTopicDetail{
		Topic:   topic,
		Related: related,
		Verses:  verses,
	}
}

// FindABECuratedTopicsByScope returns curated topics whose anchor verses touch the given book/chapter/verse.
func FindABECuratedTopicsByScope(dataDir, lang string, b, c, v int) []ABECuratedTopic {
	out := []ABECuratedTopic{}
	if b <= 0 {
		return out
	}
	conn, err := OpenReadOnly(ABEIndexPath(dataDir))
	if err != nil {
		return out
	}
	where := `v.book = ?`
	args := []any{b}
	if c > 0 {
		where += ` AND v.chapter = ?`
		args = append(args, c)
	}
	if v > 0 {
		where += ` AND v.verse = ?`
		args = append(args, v)
	}
	rows, err := conn.Query(
		`SELECT DISTINCT t.topic_id, t.slug, t.domain_en, t.domain_tc, t.domain_sc,
		        t.topic_en, t.topic_tc, t.topic_sc, t.summary_en, t.summary_tc, t.summary_sc, t.related_slugs
		 FROM curated_topic_verses v
		 JOIN curated_topics t ON v.topic_id = t.topic_id
		 WHERE `+where+`
		 ORDER BY t.sort_order ASC`,
		args...,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		if t, _, err := scanCuratedTopic(rows.Scan, lang); err == nil {
			out = append(out, t)
		}
	}
	return out
}
