#!/usr/bin/env python3
"""Build ~/accordbible/data/encyclopedia/abe_index.sqlite from accord-bible-encyclopedia TSV indexes."""

import ast
import csv
import os
import re
import sqlite3
import sys

csv.field_size_limit(sys.maxsize)

ABE_DIR = "/Users/admin/dev/accord-bible-encyclopedia"
DEFAULT_OUT = os.path.expanduser("~/accordbible/data/encyclopedia/abe_index.sqlite")


def norm_key(s: str) -> str:
    s = (s or "").strip().lower()
    s = re.sub(r"[\s_\-–—'’`\".,;:()\[\]/]+", " ", s)
    return s.strip()


def index_group_for(cat_en: str, has_person: bool, has_loc: bool) -> str:
    c = (cat_en or "").strip()
    if c == "Person":
        return "people"
    if c == "Location":
        return "locations"
    if has_person and not has_loc:
        return "people"
    if has_loc and not has_person:
        return "locations"
    return "topics"


def split_tokens(raw: str):
    if not raw:
        return []
    return [t.strip() for t in re.split(r"[;|,]+", raw) if t.strip()]


def build(out_path: str):
    if os.path.exists(out_path):
        os.remove(out_path)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)

    en_rows = {}
    en_order = []
    with open(os.path.join(ABE_DIR, "encyclopedia_index.tsv"), encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            aid = row["ID"].strip()
            en_rows[aid] = row
            en_order.append(aid)

    tc_rows = {}
    with open(os.path.join(ABE_DIR, "encyclopedia_index_tc.tsv"), encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            tc_rows[row["ID"].strip()] = row

    sc_rows = {}
    with open(os.path.join(ABE_DIR, "encyclopedia_index_sc.tsv"), encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            sc_rows[row["ID"].strip()] = row

    con = sqlite3.connect(out_path)
    cur = con.cursor()
    cur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;

        CREATE TABLE entries (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            headword_en TEXT NOT NULL,
            headword_tc TEXT NOT NULL,
            headword_sc TEXT NOT NULL,
            category_en TEXT NOT NULL,
            category_tc TEXT NOT NULL,
            category_sc TEXT NOT NULL,
            index_group TEXT NOT NULL,
            tier INTEGER NOT NULL,
            lexeme TEXT NOT NULL DEFAULT '',
            transliteration TEXT NOT NULL DEFAULT '',
            strongs TEXT NOT NULL DEFAULT '',
            meaning_en TEXT NOT NULL DEFAULT '',
            meaning_tc TEXT NOT NULL DEFAULT '',
            meaning_sc TEXT NOT NULL DEFAULT '',
            first_occ TEXT NOT NULL DEFAULT '',
            occurrences INTEGER NOT NULL DEFAULT 0,
            lat TEXT NOT NULL DEFAULT '',
            lng TEXT NOT NULL DEFAULT '',
            rel_count INTEGER NOT NULL DEFAULT 0,
            passages_en TEXT NOT NULL DEFAULT '',
            passages_tc TEXT NOT NULL DEFAULT '',
            passages_sc TEXT NOT NULL DEFAULT '',
            person_ids TEXT NOT NULL DEFAULT '',
            exlbl_ids TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE aliases (
            norm_key TEXT NOT NULL,
            alias_text TEXT NOT NULL,
            lang TEXT NOT NULL,
            abe_id TEXT NOT NULL,
            is_alias INTEGER NOT NULL
        );

        CREATE TABLE legacy_map (
            legacy_id TEXT NOT NULL,
            abe_id TEXT NOT NULL
        );

        CREATE TABLE verse_index (
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            verse INTEGER NOT NULL,
            abe_id TEXT NOT NULL
        );
        """
    )

    alias_rows = []
    legacy_rows = []
    verse_rows = []

    for idx, aid in enumerate(en_order, start=1):
        en = en_rows[aid]
        tc = tc_rows.get(aid, {})
        sc = sc_rows.get(aid, {})

        hw_en = en.get("Headword", "").strip()
        hw_tc = (tc.get("Headword_TC") or en.get("ChineseName") or hw_en).strip()
        hw_sc = (sc.get("Headword_SC") or hw_tc).strip()

        cat_en = en.get("Category", "").strip()
        cat_tc = (tc.get("Category_TC") or cat_en).strip()
        cat_sc = (sc.get("Category_SC") or cat_tc).strip()

        tier = int(en.get("Tier") or 3)
        occ = int(en.get("Occurrences") or 0)
        rel_cnt = int(en.get("RelationshipCount") or 0)
        lat = (en.get("Lat") or "").strip()
        lng = (en.get("Lng") or "").strip()
        person_ids = (en.get("PersonIDs") or "").strip()
        exlbl_ids = (en.get("ExlblIDs") or "").strip()
        strongs = (en.get("Strongs") or "").strip()
        grp = index_group_for(cat_en, bool(person_ids), bool(exlbl_ids or (lat and lng)))

        cur.execute(
            "INSERT INTO entries VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
            (
                aid, idx,
                hw_en, hw_tc, hw_sc,
                cat_en, cat_tc, cat_sc,
                grp, tier,
                (en.get("Lexeme") or "").strip(),
                (en.get("Transliteration") or "").strip(),
                strongs,
                (en.get("Meaning_EN") or "").strip(),
                (tc.get("Meaning_TC") or en.get("Meaning_TC") or "").strip(),
                (sc.get("Meaning_SC") or "").strip(),
                (en.get("FirstOccurrence") or "").strip(),
                occ,
                lat, lng,
                rel_cnt,
                (en.get("Passages") or "").strip(),
                (tc.get("Passages_TC") or "").strip(),
                (sc.get("Passages_SC") or "").strip(),
                person_ids,
                exlbl_ids,
            ),
        )

        # Headwords + aliases
        seen_a = set()
        def add_alias(text, lang, is_al):
            t = (text or "").strip()
            nk = norm_key(t)
            if not nk:
                return
            k = (nk, lang, is_al)
            if k not in seen_a:
                seen_a.add(k)
                alias_rows.append((nk, t, lang, aid, is_al))

        add_alias(hw_en, "en", 0)
        add_alias(hw_tc, "tc", 0)
        add_alias(hw_sc, "sc", 0)
        for al in split_tokens(en.get("Aliases", "")):
            add_alias(al, "en", 1)
        for al in split_tokens(tc.get("Aliases", "")):
            add_alias(al, "tc", 1)
        for al in split_tokens(sc.get("Aliases", "")):
            add_alias(al, "sc", 1)

        # Legacy ID crosswalk: BL*, BP*, Strong's
        seen_leg = set()
        for tok in split_tokens(exlbl_ids) + split_tokens(person_ids) + split_tokens(strongs):
            u = tok.upper()
            if u not in seen_leg:
                seen_leg.add(u)
                legacy_rows.append((u, aid))

        # Verse reverse index
        refs_str = (en.get("References") or "").strip()
        if refs_str and refs_str != "[]":
            try:
                tuples = ast.literal_eval(refs_str)
                for b, c, v in tuples:
                    verse_rows.append((int(b), int(c), int(v), aid))
            except Exception as e:
                print(f"warn: {aid} refs parse err: {e}", file=sys.stderr)

    cur.executemany("INSERT INTO aliases VALUES (?,?,?,?,?)", alias_rows)
    cur.executemany("INSERT INTO legacy_map VALUES (?,?)", legacy_rows)
    cur.executemany("INSERT INTO verse_index VALUES (?,?,?,?)", verse_rows)

    cur.executescript(
        """
        CREATE INDEX idx_entries_cat_tier ON entries (category_en, tier, sort_order);
        CREATE INDEX idx_entries_group_tier ON entries (index_group, tier, sort_order);
        CREATE INDEX idx_aliases_norm ON aliases (norm_key);
        CREATE INDEX idx_aliases_id ON aliases (abe_id);
        CREATE INDEX idx_legacy_id ON legacy_map (legacy_id);
        CREATE INDEX idx_vi_bcv ON verse_index (book, chapter, verse);
        CREATE INDEX idx_vi_bc ON verse_index (book, chapter);
        CREATE INDEX idx_vi_book ON verse_index (book, abe_id);
        CREATE INDEX idx_vi_abe ON verse_index (abe_id);
        """
    )

    con.commit()
    cur.execute("VACUUM")
    con.close()
    mb = os.path.getsize(out_path) / (1024 * 1024)
    print(f"Built {out_path} ({mb:.2f} MB)")
    print(f"  entries={len(en_order)}, aliases={len(alias_rows)}, legacy_ids={len(legacy_rows)}, verse_index={len(verse_rows)}")


if __name__ == "__main__":
    out = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_OUT
    build(out)
