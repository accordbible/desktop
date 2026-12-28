#!/usr/bin/env python3
"""Build ~/accordbible/data/infographics.sqlite and ~/accordbible/data/atlas.sqlite."""

import csv
import json
import os
import re
import sqlite3
import subprocess
import sys

INFOGRAPHICS_DIR = "/Users/admin/dev/accord-bible-infographics"
ATLAS_DIR = "/Users/admin/dev/accord-bible-atlas"
DATA_DIR = os.path.expanduser("~/accordbible/data")

# Canonical chapter counts (books 1..66)
MAX_CHAPTERS = {
    1: 50, 2: 40, 3: 27, 4: 36, 5: 34, 6: 24, 7: 21, 8: 4, 9: 31, 10: 24,
    11: 22, 12: 25, 13: 29, 14: 36, 15: 10, 16: 13, 17: 10, 18: 42, 19: 150, 20: 31,
    21: 12, 22: 8, 23: 66, 24: 52, 25: 5, 26: 48, 27: 12, 28: 14, 29: 3, 30: 9,
    31: 1, 32: 4, 33: 7, 34: 3, 35: 3, 36: 3, 37: 2, 38: 14, 39: 4, 40: 28,
    41: 16, 42: 24, 43: 21, 44: 28, 45: 16, 46: 16, 47: 13, 48: 6, 49: 6, 50: 4,
    51: 4, 52: 5, 53: 3, 54: 6, 55: 4, 56: 3, 57: 1, 58: 13, 59: 5, 60: 5,
    61: 3, 62: 5, 63: 1, 64: 1, 65: 1, 66: 22,
}

BOOK_ALIASES = {
    "genesis": 1, "gen": 1, "ge": 1,
    "exodus": 2, "exod": 2, "ex": 2,
    "leviticus": 3, "lev": 3,
    "numbers": 4, "num": 4,
    "deuteronomy": 5, "deut": 5, "dt": 5,
    "joshua": 6, "josh": 6,
    "judges": 7, "judg": 7,
    "ruth": 8,
    "1 samuel": 9, "1samuel": 9, "1 sam": 9, "1sam": 9,
    "2 samuel": 10, "2samuel": 10, "2 sam": 10, "2sam": 10,
    "1 kings": 11, "1kings": 11, "1 kgs": 11, "1kgs": 11,
    "2 kings": 12, "2kings": 12, "2 kgs": 12, "2kgs": 12,
    "1 chronicles": 13, "1chronicles": 13, "1 chr": 13, "1chr": 13, "1 chron": 13,
    "2 chronicles": 14, "2chronicles": 14, "2 chr": 14, "2chr": 14, "2 chron": 14,
    "ezra": 15,
    "nehemiah": 16, "neh": 16,
    "esther": 17, "esth": 17,
    "job": 18,
    "psalms": 19, "psalm": 19, "pss": 19, "ps": 19,
    "proverbs": 20, "prov": 20, "pr": 20,
    "ecclesiastes": 21, "eccl": 21, "ecc": 21,
    "song of songs": 22, "song of solomon": 22, "song": 22, "sos": 22,
    "isaiah": 23, "isa": 23,
    "jeremiah": 24, "jer": 24,
    "lamentations": 25, "lam": 25,
    "ezekiel": 26, "ezek": 26,
    "daniel": 27, "dan": 27,
    "hosea": 28, "hos": 28,
    "joel": 29,
    "amos": 30,
    "obadiah": 31, "obad": 31,
    "jonah": 32, "jon": 32,
    "micah": 33, "mic": 33,
    "nahum": 34, "nah": 34,
    "habakkuk": 35, "hab": 35,
    "zephaniah": 36, "zeph": 36,
    "haggai": 37, "hag": 37,
    "zechariah": 38, "zech": 38,
    "malachi": 39, "mal": 39,
    "matthew": 40, "matt": 40, "mt": 40,
    "mark": 41, "mk": 41,
    "luke": 42, "lk": 42,
    "john": 43, "jn": 43,
    "acts": 44,
    "romans": 45, "rom": 45,
    "1 corinthians": 46, "1corinthians": 46, "1 cor": 46, "1cor": 46,
    "2 corinthians": 47, "2corinthians": 47, "2 cor": 47, "2cor": 47,
    "galatians": 48, "gal": 48,
    "ephesians": 49, "eph": 49,
    "philippians": 50, "phil": 50, "php": 50,
    "colossians": 51, "col": 51,
    "1 thessalonians": 52, "1thessalonians": 52, "1 thess": 52, "1thess": 52,
    "2 thessalonians": 53, "2thessalonians": 53, "2 thess": 53, "2thess": 53,
    "1 timothy": 54, "1timothy": 54, "1 tim": 54, "1tim": 54,
    "2 timothy": 55, "2timothy": 55, "2 tim": 55, "2tim": 55,
    "titus": 56,
    "philemon": 57, "phlm": 57, "phm": 57,
    "hebrews": 58, "heb": 58,
    "james": 59, "jas": 59,
    "1 peter": 60, "1peter": 60, "1 pet": 60, "1pet": 60,
    "2 peter": 61, "2peter": 61, "2 pet": 61, "2pet": 61,
    "1 john": 62, "1john": 62, "1 jn": 62, "1jn": 62,
    "2 john": 63, "2john": 63, "2 jn": 63, "2jn": 63,
    "3 john": 64, "3john": 64, "3 jn": 64, "3jn": 64,
    "jude": 65,
    "revelation": 66, "rev": 66,
}

VOLUME_TC_MAP = {
    "Vol 0: Physical & Regional": "卷零：自然與區域地理",
    "Vol 1: Genesis & Patriarchs": "卷一：創世記與族長時期",
    "Vol 2: Exodus & Conquest": "卷二：出埃及與征服迦南",
    "Vol 3: Judges & Monarchy": "卷三：士師時期與聯合王國",
    "Vol 4: Prophets & Exiles": "卷四：先知時期與被擄歸回",
    "Vol 5: 1st-Century World": "卷五：第一世紀地中海世界",
    "Vol 6: Ministry of Jesus": "卷六：耶穌基督事工",
    "Vol 7: Acts & Early Church": "卷七：使徒行傳與初期教會",
    "Vol 8: Epistles & Revelation": "卷八：書信與啟示錄",
}

SORTED_ALIASES = sorted(BOOK_ALIASES.keys(), key=len, reverse=True)
BOOK_PAT = "|".join(re.escape(k) for k in SORTED_ALIASES)
REF_RE = re.compile(
    rf"\b({BOOK_PAT})\.?\s+"
    rf"(\d+(?::\d+)?(?:\s*[-–—]\s*\d+(?::\d+)?)?(?:\s*[,;]\s*\d+(?::\d+)?(?:\s*[-–—]\s*\d+(?::\d+)?)?)*)",
    re.IGNORECASE,
)


def t2s_batch(texts):
    if not texts:
        return []
    sep = "\n<<<OPENCC_SEP>>>\n"
    payload = sep.join(texts)
    try:
        res = subprocess.run(
            ["/opt/homebrew/bin/opencc", "-c", "t2s"],
            input=payload,
            text=True,
            capture_output=True,
            check=True,
        )
        out = res.stdout.split(sep)
        if len(out) == len(texts):
            return out
    except Exception as e:
        print("opencc fallback:", e, file=sys.stderr)
    return list(texts)


def parse_passage_ranges(text, default_book=0):
    """Extract (book, start_c, start_v, end_c, end_v, label) tuples from English reference text."""
    if not text:
        return []
    out = []
    for m in REF_RE.finditer(text):
        bname = re.sub(r"\s+", " ", m.group(1).strip().lower())
        book = BOOK_ALIASES.get(bname, 0)
        if not book:
            continue
        max_c = MAX_CHAPTERS.get(book, 150)
        spec = m.group(2).strip()
        label = m.group(0).strip()
        cur_c = 0
        for part in re.split(r"\s*[,;]\s*", spec):
            part = part.strip()
            if not part:
                continue
            # c1:v1-c2:v2
            m1 = re.match(r"^(\d+):(\d+)\s*[-–—]\s*(\d+):(\d+)$", part)
            if m1:
                c1, v1, c2, v2 = map(int, m1.groups())
                if 1 <= c1 <= max_c and 1 <= c2 <= max_c and c1 <= c2:
                    cur_c = c2
                    out.append((book, c1, v1, c2, v2, label))
                continue
            # c1:v1-v2
            m2 = re.match(r"^(\d+):(\d+)\s*[-–—]\s*(\d+)$", part)
            if m2:
                c1, v1, v2 = map(int, m2.groups())
                if 1 <= c1 <= max_c and v1 <= v2:
                    cur_c = c1
                    out.append((book, c1, v1, c1, v2, label))
                continue
            # c1:v1
            m3 = re.match(r"^(\d+):(\d+)$", part)
            if m3:
                c1, v1 = map(int, m3.groups())
                if 1 <= c1 <= max_c:
                    cur_c = c1
                    out.append((book, c1, v1, c1, v1, label))
                continue
            # c1-c2 (or v1-v2 if cur_c already set and part looks like verse range? Wait: in '1 Sam 11; 31' or 'Exod 33-35' cur_c is 0)
            m4 = re.match(r"^(\d+)\s*[-–—]\s*(\d+)$", part)
            if m4:
                a, b2 = map(int, m4.groups())
                if cur_c > 0 and ":" in spec and ";" not in part:
                    # verse continuation within cur_c
                    if a <= b2:
                        out.append((book, cur_c, a, cur_c, b2, label))
                else:
                    if 1 <= a <= max_c and 1 <= b2 <= max_c and a <= b2:
                        out.append((book, a, 0, b2, 999, label))
                continue
            m5 = re.match(r"^(\d+)$", part)
            if m5:
                n = int(m5.group(1))
                if cur_c > 0 and ":" in spec:
                    out.append((book, cur_c, n, cur_c, n, label))
                elif 1 <= n <= max_c:
                    out.append((book, n, 0, n, 999, label))
    # Also handle explicit "Ch. 33-35" / "Chapters 33-35" within default_book
    if default_book:
        max_c = MAX_CHAPTERS.get(default_book, 150)
        for m in re.finditer(r"\b(?:ch(?:apters?|s?)\.?)\s*(\d+)\s*[-–—]\s*(\d+)\b", text, re.IGNORECASE):
            c1, c2 = int(m.group(1)), int(m.group(2))
            if 1 <= c1 <= max_c and 1 <= c2 <= max_c and c1 <= c2:
                out.append((default_book, c1, 0, c2, 999, m.group(0).strip()))
    return out


def normalize_infographic_group(category, layout):
    cat = (category or "").strip()
    if cat == "Book at a Glance" or layout == "glance":
        return "Book at a Glance", "全卷鳥瞰"
    if "Synthesis" in cat or "Comparative" in cat:
        return "Synthesis & Comparative", "跨卷綜覽與比較"
    if layout == "chiasm" or "Chiasm" in cat:
        return "Chiasms & Literary Structure", "交錯結構與文學架構"
    if layout == "timeline" or "Timeline" in cat:
        return "Timelines & Sequences", "時間線與序列"
    if layout == "contrast" or "Contrast" in cat:
        return "Theological Contrasts", "神學對照"
    if layout == "parallel" or "Parallel" in cat or "Typology" in cat:
        return "Prophecy & Typology", "預言與預表"
    if layout in ("grid", "flow") or "Theology" in cat or "Argument" in cat:
        return "Theology & Diagrams", "神學與圖解"
    return "Biblical Illustrations", "聖經主題圖解"


def build_infographics():
    out_path = os.path.join(DATA_DIR, "infographics.sqlite")
    if os.path.exists(out_path):
        os.remove(out_path)

    extra_by_id = {}
    for fn in ("expansion_infographics.json", "tiers_infographics.json"):
        p = os.path.join(INFOGRAPHICS_DIR, "data", fn)
        if os.path.exists(p):
            with open(p, encoding="utf-8") as f:
                for entry in json.load(f):
                    extra_by_id[entry["id"]] = entry

    with open(os.path.join(INFOGRAPHICS_DIR, "manifest.tsv"), encoding="utf-8") as f:
        rows = list(csv.DictReader(f, delimiter="\t"))

    tc_pool = []
    records = []
    for idx, r in enumerate(rows, start=1):
        fname = r["filename"].strip()
        item_id = os.path.splitext(fname)[0]
        book = int(r["book"])
        chap = int(r["chapter"])
        verse = int(r["verse"])
        ext = extra_by_id.get(item_id, {})
        layout = (ext.get("layout") or "illustrated").strip()
        grp_en, grp_tc = normalize_infographic_group(r["category"], layout)
        title_en = r["title_en"].strip()
        title_tc = r["title_tc"].strip()
        brief_en = (ext.get("subtitle_en") or r["brief_en"] or "").strip()
        brief_tc = (ext.get("subtitle_tc") or r["brief_tc"] or "").strip()
        anc_en = (r["abt_en_anchor"] or "").strip()
        anc_tc = (r["abt_tc_anchor"] or "").strip()

        base = len(tc_pool)
        tc_pool.extend([grp_tc, title_tc, brief_tc, anc_tc])
        records.append((idx, item_id, fname, book, chap, verse, r["aspect"].strip(), layout, r["category"].strip(), grp_en, title_en, brief_en, anc_en, base, ext, r["brief_en"]))

    sc_pool = t2s_batch(tc_pool)

    con = sqlite3.connect(out_path)
    cur = con.cursor()
    cur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;
        CREATE TABLE infographics (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            filename TEXT NOT NULL,
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            verse INTEGER NOT NULL,
            aspect TEXT NOT NULL,
            layout TEXT NOT NULL,
            category_raw TEXT NOT NULL,
            group_en TEXT NOT NULL,
            group_tc TEXT NOT NULL,
            group_sc TEXT NOT NULL,
            title_en TEXT NOT NULL,
            title_tc TEXT NOT NULL,
            title_sc TEXT NOT NULL,
            brief_en TEXT NOT NULL,
            brief_tc TEXT NOT NULL,
            brief_sc TEXT NOT NULL,
            anchor_en TEXT NOT NULL,
            anchor_tc TEXT NOT NULL,
            anchor_sc TEXT NOT NULL,
            refs_summary TEXT NOT NULL
        );
        CREATE TABLE passage_ranges (
            item_id TEXT NOT NULL,
            book INTEGER NOT NULL,
            start_chapter INTEGER NOT NULL,
            start_verse INTEGER NOT NULL,
            end_chapter INTEGER NOT NULL,
            end_verse INTEGER NOT NULL,
            priority INTEGER NOT NULL,
            ref_label TEXT NOT NULL
        );
        """
    )

    pr_rows = []
    for idx, item_id, fname, book, chap, verse, aspect, layout, cat_raw, grp_en, title_en, brief_en, anc_en, base, ext, raw_brief_en in records:
        grp_tc, title_tc, brief_tc, anc_tc = tc_pool[base:base + 4]
        grp_sc, title_sc, brief_sc, anc_sc = sc_pool[base:base + 4]

        ranges = []
        seen_r = set()

        def add_r(b, sc, sv, ec, ev, prio, lbl):
            key = (b, sc, sv, ec, ev, prio)
            if key not in seen_r:
                seen_r.add(key)
                ranges.append((item_id, b, sc, sv, ec, ev, prio, lbl))

        if chap == 0:
            # Book at a Glance covers the entire book with priority 3
            add_r(book, 1, 0, MAX_CHAPTERS.get(book, 150), 999, 3, "Book Overview")
        else:
            # Primary explicit ranges from subtitle/title/brief
            primary_text = f"{title_en} ; {brief_en} ; {raw_brief_en}"
            parsed_primary = parse_passage_ranges(primary_text, default_book=book)
            matched_same_book = False
            for b, sc, sv, ec, ev, lbl in parsed_primary:
                if b == book:
                    matched_same_book = True
                    add_r(b, sc, sv, ec, ev, 1, lbl)
                else:
                    add_r(b, sc, sv, ec, ev, 2, lbl)
            # Always include the exact anchor chapter/verse as priority 1
            if not matched_same_book:
                add_r(book, chap, verse, chap, verse if verse > 0 else 999, 1, "")
            else:
                add_r(book, chap, verse, chap, verse, 1, "")

            # Secondary ranges from structured JSON items / divisions
            for it in ext.get("items") or []:
                for fld in ("tag_en", "desc_en", "title_en"):
                    for b, sc, sv, ec, ev, lbl in parse_passage_ranges(str(it.get(fld) or ""), default_book=0):
                        add_r(b, sc, sv, ec, ev, 2, lbl)
            for dv in ext.get("divisions") or []:
                for b, sc, sv, ec, ev, lbl in parse_passage_ranges(str(dv), default_book=book):
                    add_r(b, sc, sv, ec, ev, 2, lbl)

        labels = []
        for r_item in ranges:
            if r_item[7] and r_item[7] not in labels and r_item[7] != "Book Overview":
                labels.append(r_item[7])
        refs_summary = "; ".join(labels[:8])

        cur.execute(
            "INSERT INTO infographics VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
            (
                item_id, idx, fname, book, chap, verse, aspect, layout, cat_raw,
                grp_en, grp_tc, grp_sc,
                title_en, title_tc, title_sc,
                brief_en, brief_tc, brief_sc,
                anc_en, anc_tc, anc_sc,
                refs_summary,
            ),
        )
        pr_rows.extend(ranges)

    cur.executemany("INSERT INTO passage_ranges VALUES (?,?,?,?,?,?,?,?)", pr_rows)
    cur.executescript(
        """
        CREATE INDEX idx_info_book ON infographics (book, chapter, verse);
        CREATE INDEX idx_info_pr ON passage_ranges (book, start_chapter, end_chapter, priority);
        CREATE INDEX idx_info_pr_item ON passage_ranges (item_id, priority);
        """
    )
    con.commit()
    cur.execute("VACUUM")
    con.close()
    print(f"Built {out_path} ({os.path.getsize(out_path)/1024:.1f} KB): {len(records)} infographics, {len(pr_rows)} passage ranges")


def build_atlas():
    out_path = os.path.join(DATA_DIR, "atlas.sqlite")
    if os.path.exists(out_path):
        os.remove(out_path)

    with open(os.path.join(ATLAS_DIR, "data", "atlas_manifest.json"), encoding="utf-8") as f:
        atlas_entries = json.load(f)

    tc_pool = []
    meta_records = []
    for idx, entry in enumerate(atlas_entries, start=1):
        vol_en = entry["volume"].strip()
        vol_tc = VOLUME_TC_MAP.get(vol_en, vol_en)
        title_tc = entry.get("title_tc", "").strip()
        sub_tc = entry.get("subtitle_tc", "").strip()
        side_tc = entry.get("sidebar_title_tc", "").strip()
        base = len(tc_pool)
        tc_pool.extend([vol_tc, title_tc, sub_tc, side_tc])

        stop_bases = []
        for st in entry.get("stops") or []:
            sb = len(tc_pool)
            tc_pool.extend([str(st.get("name_tc") or "").strip(), str(st.get("note_tc") or "").strip()])
            stop_bases.append((st, sb))
        meta_records.append((idx, entry, vol_en, vol_tc, base, stop_bases))

    sc_pool = t2s_batch(tc_pool)

    con = sqlite3.connect(out_path)
    cur = con.cursor()
    cur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;
        CREATE TABLE atlas_maps (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            filename TEXT NOT NULL,
            volume_en TEXT NOT NULL,
            volume_tc TEXT NOT NULL,
            volume_sc TEXT NOT NULL,
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            verse INTEGER NOT NULL,
            stops_count INTEGER NOT NULL,
            title_en TEXT NOT NULL,
            title_tc TEXT NOT NULL,
            title_sc TEXT NOT NULL,
            subtitle_en TEXT NOT NULL,
            subtitle_tc TEXT NOT NULL,
            subtitle_sc TEXT NOT NULL,
            sidebar_en TEXT NOT NULL,
            sidebar_tc TEXT NOT NULL,
            sidebar_sc TEXT NOT NULL,
            stops_json TEXT NOT NULL,
            places_search TEXT NOT NULL
        );
        CREATE TABLE passage_ranges (
            item_id TEXT NOT NULL,
            book INTEGER NOT NULL,
            start_chapter INTEGER NOT NULL,
            start_verse INTEGER NOT NULL,
            end_chapter INTEGER NOT NULL,
            end_verse INTEGER NOT NULL,
            priority INTEGER NOT NULL,
            ref_label TEXT NOT NULL
        );
        """
    )

    pr_rows = []
    for idx, entry, vol_en, vol_tc, base, stop_bases in meta_records:
        item_id = entry["id"].strip()
        fname = f"{item_id}.png"
        book = int(entry["book"])
        chap = int(entry["chapter"])
        verse = int(entry["verse"])
        vol_sc, title_sc, sub_sc, side_sc = sc_pool[base:base + 4]
        title_en = entry.get("title_en", "").strip()
        title_tc = entry.get("title_tc", "").strip()
        sub_en = entry.get("subtitle_en", "").strip()
        sub_tc = entry.get("subtitle_tc", "").strip()
        side_en = entry.get("sidebar_title_en", "").strip()
        side_tc = entry.get("sidebar_title_tc", "").strip()

        ranges = []
        seen_r = set()

        def add_r(b, sc, sv, ec, ev, prio, lbl):
            key = (b, sc, sv, ec, ev, prio)
            if key not in seen_r:
                seen_r.add(key)
                ranges.append((item_id, b, sc, sv, ec, ev, prio, lbl))

        # Primary ranges from subtitle & title
        primary_parsed = parse_passage_ranges(f"{sub_en} ; {title_en}", default_book=book)
        matched_same_book = False
        for b, sc, sv, ec, ev, lbl in primary_parsed:
            if b == book:
                matched_same_book = True
                add_r(b, sc, sv, ec, ev, 1, lbl)
            else:
                add_r(b, sc, sv, ec, ev, 1, lbl)
        if not matched_same_book and book > 0 and chap > 0:
            add_r(book, chap, verse, chap, verse if verse > 0 else 999, 1, "")
        elif book > 0 and chap > 0:
            add_r(book, chap, verse, chap, verse, 1, "")

        # Stops + secondary ranges from stop notes
        stops_out = []
        places_parts = []
        for st, sb in stop_bases:
            name_en = str(st.get("name_en") or "").strip()
            name_tc = str(st.get("name_tc") or "").strip()
            name_sc = sc_pool[sb]
            note_en = str(st.get("note_en") or "").strip()
            note_tc = str(st.get("note_tc") or "").strip()
            note_sc = sc_pool[sb + 1]
            bl_id = str(st.get("bl_id") or "").strip()
            stop_refs = []
            for b, sc, sv, ec, ev, lbl in parse_passage_ranges(note_en, default_book=book):
                add_r(b, sc, sv, ec, ev, 2, lbl)
                stop_refs.append({"b": b, "c": sc, "v": sv if sv > 0 else 1, "label": lbl})
            stops_out.append({
                "num": st.get("num", 0),
                "name_en": name_en,
                "name_tc": name_tc,
                "name_sc": name_sc,
                "note_en": note_en,
                "note_tc": note_tc,
                "note_sc": note_sc,
                "bl_id": bl_id,
                "refs": stop_refs[:3],
            })
            places_parts.extend([name_en, name_tc, name_sc])

        cur.execute(
            "INSERT INTO atlas_maps VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
            (
                item_id, idx, fname, vol_en, vol_tc, vol_sc,
                book, chap, verse, len(stops_out),
                title_en, title_tc, title_sc,
                sub_en, sub_tc, sub_sc,
                side_en, side_tc, side_sc,
                json.dumps(stops_out, ensure_ascii=False),
                " ".join(p for p in places_parts if p),
            ),
        )
        pr_rows.extend(ranges)

    cur.executemany("INSERT INTO passage_ranges VALUES (?,?,?,?,?,?,?,?)", pr_rows)
    cur.executescript(
        """
        CREATE INDEX idx_atlas_vol ON atlas_maps (volume_en, sort_order);
        CREATE INDEX idx_atlas_book ON atlas_maps (book, chapter, verse);
        CREATE INDEX idx_atlas_pr ON passage_ranges (book, start_chapter, end_chapter, priority);
        CREATE INDEX idx_atlas_pr_item ON passage_ranges (item_id, priority);
        """
    )
    con.commit()
    cur.execute("VACUUM")
    con.close()
    print(f"Built {out_path} ({os.path.getsize(out_path)/1024:.1f} KB): {len(meta_records)} atlas maps, {len(pr_rows)} passage ranges")


if __name__ == "__main__":
    build_infographics()
    build_atlas()
