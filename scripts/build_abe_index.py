#!/usr/bin/env python3
"""Build ~/accordbible/data/encyclopedia/abe_index.sqlite from:
  1. /Users/admin/dev/accord-bible-encyclopedia (encyclopedia_index*.tsv)
  2. /Users/admin/dev/bible-names/word_name_map_master_v7.tsv (v7 standardized EN/TC/SC names & verse links)
  3. ~/accordbible/data/data/biblePeople.data (people graph & relationships, folded into abe_index.sqlite)

Eliminates runtime dependencies on exlb3.data, indexes2.sqlite, and biblePeople.data.
"""

import ast
import collections
import csv
import os
import re
import sqlite3
import subprocess
import sys

csv.field_size_limit(sys.maxsize)

ABE_DIR = "/Users/admin/dev/accord-bible-encyclopedia"
V7_TSV = "/Users/admin/dev/bible-names/word_name_map_master_v7.tsv"
TOPICAL_TSV = "/Users/admin/dev/accord-bible-study-datasets/04_topical_index/topical_index.tsv"
PEOPLE_DB = os.path.expanduser("~/accordbible/data/data/biblePeople.data")
DEFAULT_OUT = os.path.expanduser("~/accordbible/data/encyclopedia/abe_index.sqlite")


def norm_key(s: str) -> str:
    s = (s or "").strip().lower()
    s = re.sub(r"[\s_\-–—'’`\".,;:()\[\]/]+", " ", s)
    return s.strip()


def clean_scalar(raw: str) -> str:
    s = (raw or "").strip()
    if len(s) >= 2 and ((s[0] == "'" and s[-1] == "'") or (s[0] == '"' and s[-1] == '"')):
        s = s[1:-1].strip()
    return s


def split_tokens(raw: str):
    if not raw:
        return []
    out = []
    for t in re.split(r"[;|,]+", raw):
        c = clean_scalar(t)
        if c:
            out.append(c)
    return out


def parse_first_float(raw: str):
    for tok in split_tokens(raw):
        try:
            return float(tok)
        except ValueError:
            continue
    return None


def primary_name(name: str) -> str:
    s = (name or "").strip()
    if "|" in s:
        s = s.split("|", 1)[0].strip()
    return s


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


def tc_to_sc_batch(texts):
    uniq = sorted({t for t in texts if t})
    if not uniq:
        return {}
    payload = "\n".join(uniq)
    try:
        res = subprocess.run(
            ["opencc", "-c", "t2s.json"],
            input=payload,
            text=True,
            capture_output=True,
            check=True,
        )
        lines = res.stdout.splitlines()
        if len(lines) == len(uniq):
            return dict(zip(uniq, lines))
    except Exception as e:
        print(f"warn: opencc conversion failed ({e}), falling back to TC", file=sys.stderr)
    return {t: t for t in uniq}


def load_v7_data():
    """Load standardized v7 names and BCV occurrences keyed by BP<n> and BL<n>."""
    bp_en = collections.defaultdict(collections.Counter)
    bp_tc = collections.defaultdict(collections.Counter)
    bl_en = collections.defaultdict(collections.Counter)
    bl_tc = collections.defaultdict(collections.Counter)
    bp_bcv = collections.defaultdict(set)
    bl_bcv = collections.defaultdict(set)

    if not os.path.exists(V7_TSV):
        print(f"warn: v7 TSV not found at {V7_TSV}", file=sys.stderr)
        return {}, {}, {}, {}, bp_bcv, bl_bcv

    with open(V7_TSV, encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            en = (row.get("EnglishName") or "").strip()
            tc = (row.get("ChineseName") or "").strip()
            b = int(row.get("Book") or 0)
            c = int(row.get("Chapter") or 0)
            v = int(row.get("Verse") or 0)

            for raw_bp in split_tokens(row.get("exlbpID") or ""):
                u = raw_bp.upper()
                if u.startswith("BP") and u[2:].isdigit():
                    if en:
                        bp_en[u][en] += 1
                    if tc:
                        bp_tc[u][tc] += 1
                    if b > 0 and c > 0 and v > 0:
                        bp_bcv[u].add((b, c, v))

            for raw_bl in split_tokens(row.get("exlblID") or ""):
                u = raw_bl.upper()
                if u.startswith("BL") and u[2:].isdigit():
                    if en:
                        bl_en[u][en] += 1
                    if tc:
                        bl_tc[u][tc] += 1
                    if b > 0 and c > 0 and v > 0:
                        bl_bcv[u].add((b, c, v))

    best_bp_en = {k: cnt.most_common(1)[0][0] for k, cnt in bp_en.items() if cnt}
    best_bp_tc = {k: cnt.most_common(1)[0][0] for k, cnt in bp_tc.items() if cnt}
    best_bl_en = {k: cnt.most_common(1)[0][0] for k, cnt in bl_en.items() if cnt}
    best_bl_tc = {k: cnt.most_common(1)[0][0] for k, cnt in bl_tc.items() if cnt}
    return best_bp_en, best_bp_tc, best_bl_en, best_bl_tc, bp_bcv, bl_bcv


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

    v7_bp_en, v7_bp_tc, v7_bl_en, v7_bl_tc, v7_bp_bcv, v7_bl_bcv = load_v7_data()
    tc_sc_map = tc_to_sc_batch(list(v7_bp_tc.values()) + list(v7_bl_tc.values()))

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

        CREATE TABLE locations (
            abe_id TEXT PRIMARY KEY,
            name_en TEXT NOT NULL,
            name_tc TEXT NOT NULL,
            name_sc TEXT NOT NULL,
            lat REAL NOT NULL,
            lng REAL NOT NULL
        );

        CREATE TABLE people (
            person_id INTEGER PRIMARY KEY,
            abe_id TEXT NOT NULL DEFAULT '',
            name_en TEXT NOT NULL,
            name_tc TEXT NOT NULL,
            name_sc TEXT NOT NULL,
            sex TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE people_occurrences (
            person_id INTEGER NOT NULL,
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            verse INTEGER NOT NULL
        );

        CREATE TABLE people_relationships (
            person_id INTEGER NOT NULL,
            related_person_id INTEGER NOT NULL,
            relationship_en TEXT NOT NULL,
            relationship_tc TEXT NOT NULL,
            relationship_sc TEXT NOT NULL,
            rel_order INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE curated_topics (
            topic_id TEXT PRIMARY KEY,
            slug TEXT UNIQUE NOT NULL,
            sort_order INTEGER NOT NULL,
            domain_en TEXT NOT NULL,
            domain_tc TEXT NOT NULL,
            domain_sc TEXT NOT NULL,
            topic_en TEXT NOT NULL,
            topic_tc TEXT NOT NULL,
            topic_sc TEXT NOT NULL,
            summary_en TEXT NOT NULL DEFAULT '',
            summary_tc TEXT NOT NULL DEFAULT '',
            summary_sc TEXT NOT NULL DEFAULT '',
            related_slugs TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE curated_topic_verses (
            topic_id TEXT NOT NULL,
            rank INTEGER NOT NULL,
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            verse INTEGER NOT NULL,
            abt_en TEXT NOT NULL DEFAULT '',
            abt_tc TEXT NOT NULL DEFAULT '',
            abt_sc TEXT NOT NULL DEFAULT '',
            note_count INTEGER NOT NULL DEFAULT 0,
            infographic TEXT NOT NULL DEFAULT '',
            atlas_map TEXT NOT NULL DEFAULT ''
        );
        """
    )

    alias_rows = []
    legacy_rows = []
    verse_set = set()
    location_rows = []

    bp_to_abe = {}
    bl_to_abe = {}
    person_name_to_abe = {}

    for idx, aid in enumerate(en_order, start=1):
        en = en_rows[aid]
        tc = tc_rows.get(aid, {})
        sc = sc_rows.get(aid, {})

        hw_en = en.get("Headword", "").strip()
        hw_tc = (tc.get("Headword_TC") or en.get("ChineseName") or hw_en).strip()
        hw_sc = (sc.get("Headword_SC") or hw_tc).strip()
        orig_hw_en, orig_hw_tc, orig_hw_sc = hw_en, hw_tc, hw_sc

        cat_en = en.get("Category", "").strip()
        cat_tc = (tc.get("Category_TC") or cat_en).strip()
        cat_sc = (sc.get("Category_SC") or cat_tc).strip()

        tier = int(en.get("Tier") or 3)
        occ = int(en.get("Occurrences") or 0)
        rel_cnt = int(en.get("RelationshipCount") or 0)

        lat_clean = ";".join(split_tokens(en.get("Lat") or ""))
        lng_clean = ";".join(split_tokens(en.get("Lng") or ""))
        person_toks = split_tokens(en.get("PersonIDs") or "")
        exlbl_toks = split_tokens(en.get("ExlblIDs") or "")
        strongs_toks = split_tokens(en.get("Strongs") or "")

        # Normalize person_ids to bare digits ("1,2,3") while storing BP<n> in legacy_map
        norm_person_ids = []
        for tok in person_toks:
            u = tok.upper()
            if u.startswith("BP") and u[2:].isdigit():
                norm_person_ids.append(u[2:])
            elif u.isdigit():
                norm_person_ids.append(u)
        person_ids_str = ",".join(norm_person_ids)
        exlbl_ids_str = ",".join(t.upper() for t in exlbl_toks)
        strongs_str = ",".join(strongs_toks)

        grp = index_group_for(cat_en, bool(norm_person_ids), bool(exlbl_toks or (lat_clean and lng_clean)))

        # Adopt standardized v7 spellings for Person and Location headwords
        # (original headwords are retained in aliases so old spellings stay searchable).
        if grp == "locations":
            for bl in exlbl_toks:
                u = bl.upper()
                if u in v7_bl_en:
                    hw_en = v7_bl_en[u]
                if u in v7_bl_tc:
                    hw_tc = v7_bl_tc[u]
                    hw_sc = tc_sc_map.get(hw_tc, hw_tc)
                if u in v7_bl_en or u in v7_bl_tc:
                    break
        elif grp == "people":
            for pid in norm_person_ids:
                bp = "BP" + pid
                if bp in v7_bp_en:
                    hw_en = v7_bp_en[bp]
                if bp in v7_bp_tc:
                    hw_tc = v7_bp_tc[bp]
                    hw_sc = tc_sc_map.get(hw_tc, hw_tc)
                if bp in v7_bp_en or bp in v7_bp_tc:
                    break

        cur.execute(
            "INSERT INTO entries VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
            (
                aid, idx,
                hw_en, hw_tc, hw_sc,
                cat_en, cat_tc, cat_sc,
                grp, tier,
                (en.get("Lexeme") or "").strip(),
                (en.get("Transliteration") or "").strip(),
                strongs_str,
                (en.get("Meaning_EN") or "").strip(),
                (tc.get("Meaning_TC") or en.get("Meaning_TC") or "").strip(),
                (sc.get("Meaning_SC") or "").strip(),
                (en.get("FirstOccurrence") or "").strip(),
                occ,
                lat_clean, lng_clean,
                rel_cnt,
                (en.get("Passages") or "").strip(),
                (tc.get("Passages_TC") or "").strip(),
                (sc.get("Passages_SC") or "").strip(),
                person_ids_str,
                exlbl_ids_str,
            ),
        )

        # Locations table (with v7 standardized spellings when linked to a BL*)
        lat_f = parse_first_float(lat_clean)
        lng_f = parse_first_float(lng_clean)
        if lat_f is not None and lng_f is not None and (lat_f != 0.0 or lng_f != 0.0):
            loc_en, loc_tc, loc_sc = hw_en, hw_tc, hw_sc
            for bl in exlbl_toks:
                u = bl.upper()
                if u in v7_bl_en:
                    loc_en = v7_bl_en[u]
                if u in v7_bl_tc:
                    loc_tc = v7_bl_tc[u]
                    loc_sc = tc_sc_map.get(loc_tc, loc_tc)
                if u in v7_bl_en or u in v7_bl_tc:
                    break
            location_rows.append((aid, loc_en, loc_tc, loc_sc, lat_f, lng_f))

        # Track normalized Person headword for fallback BP->ABE linking
        if grp == "people":
            nk_hw = norm_key(hw_en)
            if nk_hw and nk_hw not in person_name_to_abe:
                person_name_to_abe[nk_hw] = aid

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
        if orig_hw_en != hw_en:
            add_alias(orig_hw_en, "en", 1)
        if orig_hw_tc != hw_tc:
            add_alias(orig_hw_tc, "tc", 1)
        if orig_hw_sc != hw_sc:
            add_alias(orig_hw_sc, "sc", 1)
        for al in split_tokens(en.get("Aliases", "")):
            add_alias(al, "en", 1)
        for al in split_tokens(tc.get("Aliases", "")):
            add_alias(al, "tc", 1)
        for al in split_tokens(sc.get("Aliases", "")):
            add_alias(al, "sc", 1)

        # Legacy ID crosswalk: BL*, BP*, Strong's
        seen_leg = set()
        def add_legacy(u):
            if u and u not in seen_leg:
                seen_leg.add(u)
                legacy_rows.append((u, aid))

        for bl in exlbl_toks:
            u = bl.upper()
            add_legacy(u)
            if u not in bl_to_abe:
                bl_to_abe[u] = aid
        for pid in norm_person_ids:
            bp = "BP" + pid
            add_legacy(bp)
            if bp not in bp_to_abe:
                bp_to_abe[bp] = aid
        for st in strongs_toks:
            add_legacy(st.upper())

        # Verse reverse index from ABE TSV
        refs_str = (en.get("References") or "").strip()
        if refs_str and refs_str != "[]":
            try:
                tuples = ast.literal_eval(refs_str)
                for b, c, v in tuples:
                    verse_set.add((int(b), int(c), int(v), aid))
            except Exception as e:
                print(f"warn: {aid} refs parse err: {e}", file=sys.stderr)

    # Enrich verse_index with v7 BL* and BP* occurrences
    for bl, bcvs in v7_bl_bcv.items():
        aid = bl_to_abe.get(bl)
        if aid:
            for b, c, v in bcvs:
                verse_set.add((b, c, v, aid))
    for bp, bcvs in v7_bp_bcv.items():
        aid = bp_to_abe.get(bp)
        if aid:
            for b, c, v in bcvs:
                verse_set.add((b, c, v, aid))

    # Fold biblePeople.data into people, people_occurrences, people_relationships
    people_rows = []
    people_occ_set = set()
    people_rel_rows = []
    matched_people_abe = 0

    if os.path.exists(PEOPLE_DB):
        pcon = sqlite3.connect(PEOPLE_DB)
        pcur = pcon.cursor()

        def load_primary_names(tbl):
            names = {}
            sexes = {}
            for pid, name, sex in pcur.execute(
                f"""
                SELECT PersonID, Name, Sex FROM (
                    SELECT PersonID, Name, Sex,
                           ROW_NUMBER() OVER (PARTITION BY PersonID ORDER BY COUNT(*) DESC, MIN(Number) ASC) AS rn
                    FROM {tbl} GROUP BY PersonID, Name, Sex
                ) WHERE rn = 1
                """
            ):
                names[pid] = primary_name(name)
                sexes[pid] = (sex or "").strip()
            return names, sexes

        en_names, en_sex = load_primary_names("PEOPLE")
        tc_names, _ = load_primary_names("PEOPLE_TC")
        sc_names, _ = load_primary_names("PEOPLE_SC")

        # Also include any PersonID that only appears in PEOPLERELATIONSHIP
        for tbl, target in [("PEOPLERELATIONSHIP", en_names), ("PEOPLERELATIONSHIP_TC", tc_names), ("PEOPLERELATIONSHIP_SC", sc_names)]:
            for pid, name, sex in pcur.execute(f"SELECT DISTINCT PersonID, Name, Sex FROM {tbl}"):
                if pid not in target:
                    target[pid] = primary_name(name)
                if pid not in en_sex and sex:
                    en_sex[pid] = (sex or "").strip()

        # Normalize embedded archaic English spellings inside unnamed relational placeholders
        rel_en_fixes = (
            ("Salathiel", "Shealtiel"),
            ("Shechaniah", "Shecaniah"),
        )
        all_pids = sorted(set(en_names.keys()) | set(tc_names.keys()) | set(sc_names.keys()))
        for pid in all_pids:
            if not pid or pid <= 0:
                continue
            bp = f"BP{pid}"
            name_en = v7_bp_en.get(bp) or en_names.get(pid) or ""
            if bp not in v7_bp_en:
                for old_s, new_s in rel_en_fixes:
                    name_en = name_en.replace(old_s, new_s)
            name_tc = v7_bp_tc.get(bp) or tc_names.get(pid) or name_en
            name_sc = tc_sc_map.get(v7_bp_tc[bp], name_tc) if bp in v7_bp_tc else (sc_names.get(pid) or name_tc)
            sex = en_sex.get(pid, "")
            aid = bp_to_abe.get(bp, "")
            if not aid and name_en:
                aid = person_name_to_abe.get(norm_key(name_en), "")
                if aid:
                    bp_to_abe[bp] = aid
                    legacy_rows.append((bp, aid))
            if aid:
                matched_people_abe += 1
            people_rows.append((pid, aid, name_en, name_tc, name_sc, sex))

        # People occurrences from biblePeople.data + v7
        for pid, b, c, v in pcur.execute("SELECT DISTINCT PersonID, Book, Chapter, Verse FROM PEOPLE WHERE PersonID > 0 AND Book > 0"):
            people_occ_set.add((int(pid), int(b), int(c), int(v)))
        for bp, bcvs in v7_bp_bcv.items():
            pid = int(bp[2:])
            for b, c, v in bcvs:
                people_occ_set.add((pid, b, c, v))

        # Relationships (EN/TC/SC aligned by PersonID, RelatedPersonID, RelationshipOrder)
        rel_tc_map = {}
        for pid, rpid, rel, rord in pcur.execute("SELECT PersonID, RelatedPersonID, Relationship, RelationshipOrder FROM PEOPLERELATIONSHIP_TC"):
            rel_tc_map[(pid, rpid, rord)] = (rel or "").strip()
        rel_sc_map = {}
        for pid, rpid, rel, rord in pcur.execute("SELECT PersonID, RelatedPersonID, Relationship, RelationshipOrder FROM PEOPLERELATIONSHIP_SC"):
            rel_sc_map[(pid, rpid, rord)] = (rel or "").strip()

        seen_rel = set()
        for pid, rpid, rel, rord in pcur.execute("SELECT PersonID, RelatedPersonID, Relationship, RelationshipOrder FROM PEOPLERELATIONSHIP"):
            rel_en = (rel or "").strip()
            key = (int(pid), int(rpid), rel_en, int(rord or 0))
            if key in seen_rel:
                continue
            seen_rel.add(key)
            rel_tc = rel_tc_map.get((pid, rpid, rord), rel_en)
            rel_sc = rel_sc_map.get((pid, rpid, rord), rel_tc)
            people_rel_rows.append((int(pid), int(rpid), rel_en, rel_tc, rel_sc, int(rord or 0)))

        pcon.close()
    else:
        print(f"warn: biblePeople.data not found at {PEOPLE_DB}", file=sys.stderr)

    # Fold 04_topical_index into curated_topics + curated_topic_verses
    curated_topic_rows = []
    curated_verse_rows = []
    if os.path.exists(TOPICAL_TSV):
        seen_topics = {}
        with open(TOPICAL_TSV, encoding="utf-8") as f:
            for row in csv.DictReader(f, delimiter="\t"):
                tid = (row.get("topic_id") or "").strip()
                slug = (row.get("slug") or "").strip()
                if not tid or not slug:
                    continue
                if tid not in seen_topics:
                    seen_topics[tid] = len(seen_topics) + 1
                    curated_topic_rows.append((
                        tid, slug, seen_topics[tid],
                        (row.get("domain_en") or "").strip(),
                        (row.get("domain_tc") or "").strip(),
                        (row.get("domain_sc") or "").strip(),
                        (row.get("topic_en") or "").strip(),
                        (row.get("topic_tc") or "").strip(),
                        (row.get("topic_sc") or "").strip(),
                        (row.get("summary_en") or "").strip(),
                        (row.get("summary_tc") or "").strip(),
                        (row.get("summary_sc") or "").strip(),
                        (row.get("related_topics") or "").strip(),
                    ))
                b = int(row.get("book") or 0)
                c = int(row.get("chapter") or 0)
                v = int(row.get("verse") or 0)
                rank = int(row.get("rank") or 0)
                nc = int(row.get("abt_note_count") or 0)
                if b > 0 and c > 0 and v > 0:
                    curated_verse_rows.append((
                        tid, rank, b, c, v,
                        (row.get("abt_en") or "").strip(),
                        (row.get("abt_tc") or "").strip(),
                        (row.get("abt_sc") or "").strip(),
                        nc,
                        (row.get("infographic") or "").strip(),
                        (row.get("atlas_map") or "").strip(),
                    ))
    else:
        print(f"warn: topical_index.tsv not found at {TOPICAL_TSV}", file=sys.stderr)

    cur.executemany("INSERT INTO aliases VALUES (?,?,?,?,?)", alias_rows)
    cur.executemany("INSERT INTO legacy_map VALUES (?,?)", legacy_rows)
    cur.executemany("INSERT INTO verse_index VALUES (?,?,?,?)", sorted(verse_set))
    cur.executemany("INSERT OR REPLACE INTO locations VALUES (?,?,?,?,?,?)", location_rows)
    cur.executemany("INSERT INTO people VALUES (?,?,?,?,?,?)", people_rows)
    cur.executemany("INSERT INTO people_occurrences VALUES (?,?,?,?)", sorted(people_occ_set))
    cur.executemany("INSERT INTO people_relationships VALUES (?,?,?,?,?,?)", people_rel_rows)
    cur.executemany("INSERT INTO curated_topics VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)", curated_topic_rows)
    cur.executemany("INSERT INTO curated_topic_verses VALUES (?,?,?,?,?,?,?,?,?,?,?)", curated_verse_rows)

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
        CREATE INDEX idx_loc_name_en ON locations (name_en);
        CREATE INDEX idx_people_abe ON people (abe_id);
        CREATE INDEX idx_people_name_en ON people (name_en);
        CREATE INDEX idx_po_bc ON people_occurrences (book, chapter);
        CREATE INDEX idx_po_person ON people_occurrences (person_id);
        CREATE INDEX idx_pr_person ON people_relationships (person_id);
        CREATE INDEX idx_pr_related ON people_relationships (related_person_id);
        CREATE INDEX idx_ct_domain ON curated_topics (domain_en, sort_order);
        CREATE INDEX idx_ctv_topic ON curated_topic_verses (topic_id, rank);
        CREATE INDEX idx_ctv_bcv ON curated_topic_verses (book, chapter, verse);
        """
    )

    con.commit()
    cur.execute("VACUUM")
    con.close()
    mb = os.path.getsize(out_path) / (1024 * 1024)
    print(f"Built {out_path} ({mb:.2f} MB)")
    print(
        f"  entries={len(en_order)}, locations={len(location_rows)}, "
        f"aliases={len(alias_rows)}, legacy_ids={len(legacy_rows)}, verse_index={len(verse_set)}"
    )
    print(
        f"  people={len(people_rows)} (linked_to_abe={matched_people_abe}), "
        f"people_occurrences={len(people_occ_set)}, people_relationships={len(people_rel_rows)}, "
        f"curated_topics={len(curated_topic_rows)}, curated_verses={len(curated_verse_rows)}"
    )


if __name__ == "__main__":
    out = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_OUT
    build(out)
