package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type InfographicItem struct {
	ID          string `json:"id"`
	SortOrder   int    `json:"sort_order"`
	Filename    string `json:"filename"`
	Book        int    `json:"book"`
	Chapter     int    `json:"chapter"`
	Verse       int    `json:"verse"`
	Aspect      string `json:"aspect"`
	Layout      string `json:"layout"`
	Group       string `json:"group"`
	GroupEN     string `json:"group_en"`
	Title       string `json:"title"`
	TitleEN     string `json:"title_en"`
	Brief       string `json:"brief"`
	AnchorText  string `json:"anchor_text"`
	RefsSummary string `json:"refs_summary"`
	ImageURL    string `json:"image_url"`
	Priority    int    `json:"priority,omitempty"`
}

type AtlasStopRef struct {
	B     int    `json:"b"`
	C     int    `json:"c"`
	V     int    `json:"v"`
	Label string `json:"label"`
}

type AtlasStop struct {
	Num  int            `json:"num"`
	Name string         `json:"name"`
	Note string         `json:"note"`
	BLID string         `json:"bl_id"`
	Refs []AtlasStopRef `json:"refs"`
}

type rawAtlasStop struct {
	Num    int            `json:"num"`
	NameEN string         `json:"name_en"`
	NameTC string         `json:"name_tc"`
	NameSC string         `json:"name_sc"`
	NoteEN string         `json:"note_en"`
	NoteTC string         `json:"note_tc"`
	NoteSC string         `json:"note_sc"`
	BLID   string         `json:"bl_id"`
	Refs   []AtlasStopRef `json:"refs"`
}

type AtlasItem struct {
	ID           string      `json:"id"`
	SortOrder    int         `json:"sort_order"`
	Filename     string      `json:"filename"`
	Volume       string      `json:"volume"`
	VolumeEN     string      `json:"volume_en"`
	Book         int         `json:"book"`
	Chapter      int         `json:"chapter"`
	Verse        int         `json:"verse"`
	StopsCount   int         `json:"stops_count"`
	Title        string      `json:"title"`
	TitleEN      string      `json:"title_en"`
	Subtitle     string      `json:"subtitle"`
	SidebarTitle string      `json:"sidebar_title"`
	Stops        []AtlasStop `json:"stops"`
	ImageURL     string      `json:"image_url"`
	Priority     int         `json:"priority,omitempty"`
}

func normVisualLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "tc", "zh-hant", "zh_hant":
		return "tc"
	case "sc", "zh-hans", "zh_hans":
		return "sc"
	default:
		return "en"
	}
}

func resolveVisualURL(dataDir, folder, imgLang, filename string) string {
	l := normVisualLang(imgLang)
	fp := filepath.Join(dataDir, folder, l, filename)
	if _, err := os.Stat(fp); err == nil {
		return "/" + folder + "/" + l + "/" + filename
	}
	if l != "en" {
		fp = filepath.Join(dataDir, folder, "en", filename)
		if _, err := os.Stat(fp); err == nil {
			return "/" + folder + "/en/" + filename
		}
	}
	return "/" + folder + "/" + l + "/" + filename
}

func ListInfographics(dataDir, uiLang, imgLang, query string, book int) []InfographicItem {
	out := []InfographicItem{}
	dbPath := filepath.Join(dataDir, "infographics.sqlite")
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	if imgLang == "" {
		imgLang = uiLang
	}
	q := `SELECT id, sort_order, filename, book, chapter, verse, aspect, layout,
	      group_en, group_tc, group_sc, title_en, title_tc, title_sc,
	      brief_en, brief_tc, brief_sc, anchor_en, anchor_tc, anchor_sc, refs_summary
	      FROM infographics WHERE 1=1`
	var args []any
	if book > 0 {
		q += ` AND book = ?`
		args = append(args, book)
	}
	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + query + "%"
		q += ` AND (id LIKE ? OR title_en LIKE ? OR title_tc LIKE ? OR title_sc LIKE ? OR brief_en LIKE ? OR brief_tc LIKE ? OR brief_sc LIKE ? OR group_en LIKE ? OR group_tc LIKE ? OR group_sc LIKE ? OR refs_summary LIKE ?)`
		args = append(args, like, like, like, like, like, like, like, like, like, like, like)
	}
	q += ` ORDER BY book, chapter, verse, sort_order`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it InfographicItem
		var grpEN, grpTC, grpSC, titEN, titTC, titSC, brfEN, brfTC, brfSC, ancEN, ancTC, ancSC string
		if err := rows.Scan(
			&it.ID, &it.SortOrder, &it.Filename, &it.Book, &it.Chapter, &it.Verse, &it.Aspect, &it.Layout,
			&grpEN, &grpTC, &grpSC, &titEN, &titTC, &titSC,
			&brfEN, &brfTC, &brfSC, &ancEN, &ancTC, &ancSC, &it.RefsSummary,
		); err != nil {
			continue
		}
		it.GroupEN = grpEN
		it.Group = pickLangCol(uiLang, grpEN, grpTC, grpSC)
		it.TitleEN = titEN
		it.Title = pickLangCol(uiLang, titEN, titTC, titSC)
		it.Brief = pickLangCol(uiLang, brfEN, brfTC, brfSC)
		it.AnchorText = pickLangCol(uiLang, ancEN, ancTC, ancSC)
		it.ImageURL = resolveVisualURL(dataDir, "infographics", imgLang, it.Filename)
		out = append(out, it)
	}
	return out
}

// FindInfographicsByBCV returns all infographics whose covered passage ranges include (b, c, v),
// ranked by specificity (1 = exact/primary passage, 2 = cross-book/secondary, 3 = Book at a Glance).
func FindInfographicsByBCV(dataDir, uiLang, imgLang string, b, c, v int) []InfographicItem {
	out := []InfographicItem{}
	if b <= 0 || c <= 0 {
		return out
	}
	dbPath := filepath.Join(dataDir, "infographics.sqlite")
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	if imgLang == "" {
		imgLang = uiLang
	}
	rows, err := conn.Query(
		`SELECT i.id, i.sort_order, i.filename, i.book, i.chapter, i.verse, i.aspect, i.layout,
		        i.group_en, i.group_tc, i.group_sc, i.title_en, i.title_tc, i.title_sc,
		        i.brief_en, i.brief_tc, i.brief_sc, i.anchor_en, i.anchor_tc, i.anchor_sc, i.refs_summary,
		        MIN(pr.priority) AS prio,
		        MIN(pr.end_chapter - pr.start_chapter) AS span
		 FROM passage_ranges pr
		 JOIN infographics i ON pr.item_id = i.id
		 WHERE pr.book = ? AND pr.start_chapter <= ? AND pr.end_chapter >= ?
		 GROUP BY i.id
		 ORDER BY prio ASC,
		          CASE WHEN i.book = ? AND i.chapter = ? AND i.verse = ? THEN 0 ELSE 1 END,
		          span ASC, i.sort_order ASC`,
		b, c, c, b, c, v,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it InfographicItem
		var grpEN, grpTC, grpSC, titEN, titTC, titSC, brfEN, brfTC, brfSC, ancEN, ancTC, ancSC string
		var span int
		if err := rows.Scan(
			&it.ID, &it.SortOrder, &it.Filename, &it.Book, &it.Chapter, &it.Verse, &it.Aspect, &it.Layout,
			&grpEN, &grpTC, &grpSC, &titEN, &titTC, &titSC,
			&brfEN, &brfTC, &brfSC, &ancEN, &ancTC, &ancSC, &it.RefsSummary,
			&it.Priority, &span,
		); err != nil {
			continue
		}
		it.GroupEN = grpEN
		it.Group = pickLangCol(uiLang, grpEN, grpTC, grpSC)
		it.TitleEN = titEN
		it.Title = pickLangCol(uiLang, titEN, titTC, titSC)
		it.Brief = pickLangCol(uiLang, brfEN, brfTC, brfSC)
		it.AnchorText = pickLangCol(uiLang, ancEN, ancTC, ancSC)
		it.ImageURL = resolveVisualURL(dataDir, "infographics", imgLang, it.Filename)
		out = append(out, it)
	}
	return out
}

func decodeAtlasStops(stopsJSON, uiLang string) []AtlasStop {
	var raw []rawAtlasStop
	_ = json.Unmarshal([]byte(stopsJSON), &raw)
	out := make([]AtlasStop, 0, len(raw))
	for _, r := range raw {
		refs := r.Refs
		if refs == nil {
			refs = []AtlasStopRef{}
		}
		out = append(out, AtlasStop{
			Num:  r.Num,
			Name: pickLangCol(uiLang, r.NameEN, r.NameTC, r.NameSC),
			Note: pickLangCol(uiLang, r.NoteEN, r.NoteTC, r.NoteSC),
			BLID: r.BLID,
			Refs: refs,
		})
	}
	return out
}

func ListAtlasMaps(dataDir, uiLang, imgLang, query string, book int) []AtlasItem {
	out := []AtlasItem{}
	dbPath := filepath.Join(dataDir, "atlas.sqlite")
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	if imgLang == "" {
		imgLang = uiLang
	}
	q := `SELECT id, sort_order, filename, volume_en, volume_tc, volume_sc, book, chapter, verse, stops_count,
	      title_en, title_tc, title_sc, subtitle_en, subtitle_tc, subtitle_sc,
	      sidebar_en, sidebar_tc, sidebar_sc, stops_json
	      FROM atlas_maps WHERE 1=1`
	var args []any
	if book > 0 {
		q += ` AND book = ?`
		args = append(args, book)
	}
	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + query + "%"
		q += ` AND (id LIKE ? OR title_en LIKE ? OR title_tc LIKE ? OR title_sc LIKE ? OR subtitle_en LIKE ? OR subtitle_tc LIKE ? OR subtitle_sc LIKE ? OR volume_en LIKE ? OR volume_tc LIKE ? OR volume_sc LIKE ? OR places_search LIKE ?)`
		args = append(args, like, like, like, like, like, like, like, like, like, like, like)
	}
	q += ` ORDER BY sort_order`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it AtlasItem
		var volEN, volTC, volSC, titEN, titTC, titSC, subEN, subTC, subSC, sideEN, sideTC, sideSC, stopsJSON string
		if err := rows.Scan(
			&it.ID, &it.SortOrder, &it.Filename,
			&volEN, &volTC, &volSC, &it.Book, &it.Chapter, &it.Verse, &it.StopsCount,
			&titEN, &titTC, &titSC, &subEN, &subTC, &subSC,
			&sideEN, &sideTC, &sideSC, &stopsJSON,
		); err != nil {
			continue
		}
		it.VolumeEN = volEN
		it.Volume = pickLangCol(uiLang, volEN, volTC, volSC)
		it.TitleEN = titEN
		it.Title = pickLangCol(uiLang, titEN, titTC, titSC)
		it.Subtitle = pickLangCol(uiLang, subEN, subTC, subSC)
		it.SidebarTitle = pickLangCol(uiLang, sideEN, sideTC, sideSC)
		it.Stops = decodeAtlasStops(stopsJSON, uiLang)
		it.ImageURL = resolveVisualURL(dataDir, "atlas", imgLang, it.Filename)
		out = append(out, it)
	}
	return out
}

// FindAtlasMapsByBCV returns all Atlas maps whose covered passage ranges include (b, c, v),
// ranked by specificity (1 = primary map range, 2 = stop note reference) and narrowest span.
func FindAtlasMapsByBCV(dataDir, uiLang, imgLang string, b, c, v int) []AtlasItem {
	out := []AtlasItem{}
	if b <= 0 || c <= 0 {
		return out
	}
	dbPath := filepath.Join(dataDir, "atlas.sqlite")
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	if imgLang == "" {
		imgLang = uiLang
	}
	rows, err := conn.Query(
		`SELECT a.id, a.sort_order, a.filename, a.volume_en, a.volume_tc, a.volume_sc,
		        a.book, a.chapter, a.verse, a.stops_count,
		        a.title_en, a.title_tc, a.title_sc, a.subtitle_en, a.subtitle_tc, a.subtitle_sc,
		        a.sidebar_en, a.sidebar_tc, a.sidebar_sc, a.stops_json,
		        MIN(pr.priority) AS prio,
		        MIN(pr.end_chapter - pr.start_chapter) AS span
		 FROM passage_ranges pr
		 JOIN atlas_maps a ON pr.item_id = a.id
		 WHERE pr.book = ? AND pr.start_chapter <= ? AND pr.end_chapter >= ?
		 GROUP BY a.id
		 ORDER BY prio ASC,
		          CASE WHEN a.book = ? AND a.chapter = ? AND a.verse = ? THEN 0 ELSE 1 END,
		          span ASC, a.sort_order ASC`,
		b, c, c, b, c, v,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var it AtlasItem
		var volEN, volTC, volSC, titEN, titTC, titSC, subEN, subTC, subSC, sideEN, sideTC, sideSC, stopsJSON string
		var span int
		if err := rows.Scan(
			&it.ID, &it.SortOrder, &it.Filename,
			&volEN, &volTC, &volSC, &it.Book, &it.Chapter, &it.Verse, &it.StopsCount,
			&titEN, &titTC, &titSC, &subEN, &subTC, &subSC,
			&sideEN, &sideTC, &sideSC, &stopsJSON,
			&it.Priority, &span,
		); err != nil {
			continue
		}
		it.VolumeEN = volEN
		it.Volume = pickLangCol(uiLang, volEN, volTC, volSC)
		it.TitleEN = titEN
		it.Title = pickLangCol(uiLang, titEN, titTC, titSC)
		it.Subtitle = pickLangCol(uiLang, subEN, subTC, subSC)
		it.SidebarTitle = pickLangCol(uiLang, sideEN, sideTC, sideSC)
		it.Stops = decodeAtlasStops(stopsJSON, uiLang)
		it.ImageURL = resolveVisualURL(dataDir, "atlas", imgLang, it.Filename)
		out = append(out, it)
	}
	return out
}
