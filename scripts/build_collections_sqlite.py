#!/usr/bin/env python3
"""Build ~/accordbible/data/collections.sqlite from accord-bible-parallels & accord-bible-promises TSVs."""

import ast
import csv
import json
import os
import re
import sqlite3
import sys

PARALLELS_DIR = "/Users/admin/dev/accord-bible-parallels"
PROMISES_DIR = "/Users/admin/dev/accord-bible-promises"
NT_QUOTATIONS_TSV = "/Users/admin/dev/accord-bible-study-datasets/01_mt_lxx_nt_alignment/nt_ot_quotations.tsv"
DIRECT_SPEECH_TSV = "/Users/admin/dev/accord-bible-study-datasets/02_direct_speech/direct_speech.tsv"
TAXONOMIES_DIR = "/Users/admin/dev/accord-bible-study-datasets/03_biblical_taxonomies"
ABE_INDEX_DB = os.path.expanduser("~/accordbible/data/encyclopedia/abe_index.sqlite")
DEFAULT_OUT = os.path.expanduser("~/accordbible/data/collections.sqlite")

BOOK_NUM = {
    "Gen": 1, "Exod": 2, "Lev": 3, "Num": 4, "Deut": 5, "Josh": 6, "Judg": 7, "Ruth": 8,
    "1Sam": 9, "2Sam": 10, "1Kgs": 11, "2Kgs": 12, "1Chr": 13, "2Chr": 14, "Ezra": 15,
    "Neh": 16, "Esth": 17, "Job": 18, "Ps": 19, "Prov": 20, "Eccl": 21, "Song": 22,
    "Isa": 23, "Jer": 24, "Lam": 25, "Ezek": 26, "Dan": 27, "Hos": 28, "Joel": 29,
    "Amos": 30, "Obad": 31, "Jonah": 32, "Mic": 33, "Nah": 34, "Hab": 35, "Zeph": 36,
    "Hag": 37, "Zech": 38, "Mal": 39, "Matt": 40, "Mark": 41, "Luke": 42, "John": 43,
    "Acts": 44, "Rom": 45, "1Cor": 46, "2Cor": 47, "Gal": 48, "Eph": 49, "Phil": 50,
    "Col": 51, "1Thess": 52, "2Thess": 53, "1Tim": 54, "2Tim": 55, "Titus": 56, "Phlm": 57,
    "Heb": 58, "Jas": 59, "1Pet": 60, "2Pet": 61, "1John": 62, "2John": 63, "3John": 64,
    "Jude": 65, "Rev": 66,
}

ERA_MAP = {
    # Gospel Harmony
    "Prologue & Infancy": ("序言與童年", "序言与童年"),
    "Preparation & Early Ministry": ("預備與早期事工", "预备与早期事工"),
    "Galilean Ministry": ("加利利事工", "加利利事工"),
    "Later Judean & Perean Ministry": ("後期猶太與比哩亞事工", "后期犹太与比利亚事工"),
    "Passion Week": ("受難週", "受难周"),
    "Resurrection & Ascension": ("復活與升天", "复活与升天"),
    # OT Harmony
    "Primeval & Patriarchal Genealogies": ("太古與族長家譜", "太古与族长家谱"),
    "Samuel & Saul": ("撒母耳與掃羅", "撒母耳与扫罗"),
    "Reign of David": ("大衛作王", "大卫作王"),
    "Reign of Solomon": ("所羅門作王", "所罗门作王"),
    "Divided Kingdom (Israel & Judah)": ("王國分裂（以色列與猶大）", "王国分裂（以色列与犹大）"),
    "Kingdom of Judah Alone": ("猶大國時期", "犹大国时期"),
    "Fall of Jerusalem & Exile Appendix": ("耶路撒冷淪陷與被擄附錄", "耶路撒冷沦陷与被掳附录"),
}

CATEGORY_MAP = {
    "Pentateuch & Law": ("摩西五經與律法", "摩西五经与律法"),
    "Historical": ("歷史書", "历史书"),
    "Psalms & Wisdom": ("詩篇與智慧書", "诗篇与智慧书"),
    "Prophets": ("先知書", "先知书"),
    "Gospels": ("福音書", "福音书"),
    "Acts & Epistles": ("使徒行傳與書信", "使徒行传与书信"),
    "OT-NT Parallels": ("舊約與新約平行", "旧约与新约平行"),
}

PARALLEL_TYPE_MAP = {
    "4-Gospel": ("四福音", "四福音"),
    "Triple-Tradition (Matt-Mark-Luke)": ("三卷符類（太可路）", "三卷符类（太可路）"),
    "Double-Tradition (Matt-Luke)": ("雙卷傳統（太路）", "双卷传统（太路）"),
    "Matt-Mark": ("太－可", "太－可"),
    "Mark-Luke": ("可－路", "可－路"),
    "Matt-John": ("太－約", "太－约"),
    "Mark-John": ("可－約", "可－约"),
    "Luke-John": ("路－約", "路－约"),
    "Matt-Mark-John": ("太－可－約", "太－可－约"),
    "Matt-Luke-John": ("太－路－約", "太－路－约"),
    "Mark-Luke-John": ("可－路－約", "可－路－约"),
    "Unique (Matthew)": ("馬太獨有", "马太独有"),
    "Unique (Mark)": ("馬可獨有", "马可独有"),
    "Unique (Luke)": ("路加獨有", "路加独有"),
    "Unique (John)": ("約翰獨有", "约翰独有"),
    "Other": ("其他", "其他"),
    "Sam/Kgs-Chronicles": ("撒王－歷代志", "撒王－历代志"),
    "Sam/Kgs-Chronicles-Other": ("撒王－歷代志－其他", "撒王－历代志－其他"),
    "Sam/Kgs-Other": ("撒王－其他", "撒王－其他"),
    "Chronicles-Other": ("歷代志－其他", "历代志－其他"),
    "Unique (Samuel-Kings)": ("撒母耳記／列王紀獨有", "撒母耳记／列王纪独有"),
    "Unique (Chronicles)": ("歷代志獨有", "历代志独有"),
    "Multi-Book": ("跨卷平行", "跨卷平行"),
    "Same-Book Doublet": ("同卷複述", "同卷复述"),
}


def parse_stream_refs(stream_text, valid_set):
    """Parse a stream reference string (e.g. 'Gen 5:1-32; Luke 3:36-38') filtered against valid_set."""
    out = []
    seen = set()
    cur_book = 0
    cur_chap = 0
    for seg in [s.strip() for s in stream_text.split(";") if s.strip()]:
        m = re.match(r"^([1-3]?[A-Za-z]+)\s+(.+)$", seg)
        if m and m.group(1) in BOOK_NUM:
            cur_book = BOOK_NUM[m.group(1)]
            rest = m.group(2).strip()
            cur_chap = 0
        else:
            rest = seg
        if not cur_book:
            continue
        for part in [p.strip() for p in rest.split(",") if p.strip()]:
            # Cross-chapter range: e.g. 24:1-25:30 or 1:1-2:3
            m_cc = re.match(r"^(\d+):(\d+)\s*[-–]\s*(\d+):(\d+)$", part)
            if m_cc:
                c1, v1, c2, v2 = map(int, m_cc.groups())
                cur_chap = c2
                for b, c, v in valid_set:
                    if b == cur_book and ((c > c1 or (c == c1 and v >= v1)) and (c < c2 or (c == c2 and v <= v2))):
                        if (b, c, v) not in seen:
                            seen.add((b, c, v))
                            out.append((b, c, v))
                continue
            # Single-chapter verse range: e.g. 3:13-17
            m_cvr = re.match(r"^(\d+):(\d+)\s*[-–]\s*(\d+)$", part)
            if m_cvr:
                c1, v1, v2 = map(int, m_cvr.groups())
                cur_chap = c1
                for v in range(v1, v2 + 1):
                    t = (cur_book, c1, v)
                    if t in valid_set and t not in seen:
                        seen.add(t)
                        out.append(t)
                continue
            # Single chapter:verse: e.g. 3:16
            m_cv = re.match(r"^(\d+):(\d+)$", part)
            if m_cv:
                c1, v1 = map(int, m_cv.groups())
                cur_chap = c1
                t = (cur_book, c1, v1)
                if t in valid_set and t not in seen:
                    seen.add(t)
                    out.append(t)
                continue
            # Bare verse range within cur_chap: e.g. 47-48
            m_vr = re.match(r"^(\d+)\s*[-–]\s*(\d+)$", part)
            if m_vr:
                a, b2 = map(int, m_vr.groups())
                if cur_chap > 0:
                    for v in range(a, b2 + 1):
                        t = (cur_book, cur_chap, v)
                        if t in valid_set and t not in seen:
                            seen.add(t)
                            out.append(t)
                else:
                    # Whole chapter range: e.g. 18-20
                    for b, c, v in valid_set:
                        if b == cur_book and a <= c <= b2:
                            if (b, c, v) not in seen:
                                seen.add((b, c, v))
                                out.append((b, c, v))
                continue
            # Bare single number (verse if cur_chap > 0, else whole chapter)
            m_n = re.match(r"^(\d+)$", part)
            if m_n:
                n = int(m_n.group(1))
                if cur_chap > 0:
                    t = (cur_book, cur_chap, n)
                    if t in valid_set and t not in seen:
                        seen.add(t)
                        out.append(t)
                else:
                    for b, c, v in valid_set:
                        if b == cur_book and c == n:
                            if (b, c, v) not in seen:
                                seen.add((b, c, v))
                                out.append((b, c, v))
    return out


def build(out_path):
    if os.path.exists(out_path):
        os.remove(out_path)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    con = sqlite3.connect(out_path)
    cur = con.cursor()
    cur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;

        CREATE TABLE meta (
            key TEXT PRIMARY KEY,
            value TEXT NOT NULL
        );

        CREATE TABLE harmony (
            id TEXT PRIMARY KEY,
            corpus TEXT NOT NULL,
            harmony_order INTEGER NOT NULL,
            era_en TEXT NOT NULL,
            era_tc TEXT NOT NULL,
            era_sc TEXT NOT NULL,
            parallel_type TEXT NOT NULL,
            parallel_type_tc TEXT NOT NULL,
            parallel_type_sc TEXT NOT NULL,
            topic_en TEXT NOT NULL,
            topic_tc TEXT NOT NULL,
            topic_sc TEXT NOT NULL,
            is_unique INTEGER NOT NULL,
            stream_count INTEGER NOT NULL,
            col1 TEXT NOT NULL DEFAULT '',
            col2 TEXT NOT NULL DEFAULT '',
            col3 TEXT NOT NULL DEFAULT '',
            col4 TEXT NOT NULL DEFAULT '',
            extra TEXT NOT NULL DEFAULT '',
            refs TEXT NOT NULL
        );

        CREATE TABLE parallels (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            category_en TEXT NOT NULL,
            category_tc TEXT NOT NULL,
            category_sc TEXT NOT NULL,
            parallel_type TEXT NOT NULL,
            parallel_type_tc TEXT NOT NULL,
            parallel_type_sc TEXT NOT NULL,
            topic_en TEXT NOT NULL,
            topic_tc TEXT NOT NULL,
            topic_sc TEXT NOT NULL,
            stream_count INTEGER NOT NULL,
            book_count INTEGER NOT NULL,
            refs TEXT NOT NULL,
            streams_json TEXT NOT NULL
        );

        CREATE TABLE promises (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            category_en TEXT NOT NULL,
            category_tc TEXT NOT NULL,
            category_sc TEXT NOT NULL,
            topic_en TEXT NOT NULL,
            topic_tc TEXT NOT NULL,
            topic_sc TEXT NOT NULL,
            verse_count INTEGER NOT NULL,
            book_count INTEGER NOT NULL,
            passages TEXT NOT NULL
        );

        CREATE TABLE nt_ot_quotations (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            nt_book INTEGER NOT NULL,
            nt_chapter INTEGER NOT NULL,
            nt_verse INTEGER NOT NULL,
            nt_ref_en TEXT NOT NULL,
            nt_ref_tc TEXT NOT NULL,
            nt_ref_sc TEXT NOT NULL,
            ot_book INTEGER NOT NULL,
            ot_chapter INTEGER NOT NULL,
            ot_verse INTEGER NOT NULL,
            ot_ref_en TEXT NOT NULL,
            ot_ref_tc TEXT NOT NULL,
            ot_ref_sc TEXT NOT NULL,
            lxx_ref_en TEXT NOT NULL DEFAULT '',
            source_alignment TEXT NOT NULL,
            speaker_en TEXT NOT NULL DEFAULT '',
            speaker_tc TEXT NOT NULL DEFAULT '',
            speaker_sc TEXT NOT NULL DEFAULT '',
            category TEXT NOT NULL DEFAULT '',
            nt_abt_en TEXT NOT NULL DEFAULT '',
            ot_mt_abt_en TEXT NOT NULL DEFAULT '',
            ot_lxx_abt_en TEXT NOT NULL DEFAULT '',
            nt_abt_tc TEXT NOT NULL DEFAULT '',
            ot_mt_abt_tc TEXT NOT NULL DEFAULT '',
            ot_lxx_abt_tc TEXT NOT NULL DEFAULT '',
            nt_abt_sc TEXT NOT NULL DEFAULT '',
            ot_mt_abt_sc TEXT NOT NULL DEFAULT '',
            ot_lxx_abt_sc TEXT NOT NULL DEFAULT '',
            note_en TEXT NOT NULL DEFAULT '',
            note_tc TEXT NOT NULL DEFAULT '',
            note_sc TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE taxonomies (
            id TEXT PRIMARY KEY,
            kind TEXT NOT NULL,
            sort_order INTEGER NOT NULL,
            book INTEGER NOT NULL DEFAULT 0,
            chapter INTEGER NOT NULL DEFAULT 0,
            verse INTEGER NOT NULL DEFAULT 0,
            book2 INTEGER NOT NULL DEFAULT 0,
            chapter2 INTEGER NOT NULL DEFAULT 0,
            verse2 INTEGER NOT NULL DEFAULT 0,
            category TEXT NOT NULL DEFAULT '',
            title_en TEXT NOT NULL DEFAULT '',
            title_tc TEXT NOT NULL DEFAULT '',
            title_sc TEXT NOT NULL DEFAULT '',
            ref_en TEXT NOT NULL DEFAULT '',
            ref_tc TEXT NOT NULL DEFAULT '',
            ref_sc TEXT NOT NULL DEFAULT '',
            ref2_en TEXT NOT NULL DEFAULT '',
            ref2_tc TEXT NOT NULL DEFAULT '',
            ref2_sc TEXT NOT NULL DEFAULT '',
            search_text TEXT NOT NULL DEFAULT '',
            payload_json TEXT NOT NULL DEFAULT '{}'
        );

        CREATE TABLE direct_speech (
            id TEXT PRIMARY KEY,
            sort_order INTEGER NOT NULL,
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            start_verse INTEGER NOT NULL,
            end_verse INTEGER NOT NULL,
            ref_en TEXT NOT NULL DEFAULT '',
            ref_tc TEXT NOT NULL DEFAULT '',
            ref_sc TEXT NOT NULL DEFAULT '',
            speaker_en TEXT NOT NULL DEFAULT '',
            speaker_tc TEXT NOT NULL DEFAULT '',
            speaker_sc TEXT NOT NULL DEFAULT '',
            addressee_en TEXT NOT NULL DEFAULT '',
            addressee_tc TEXT NOT NULL DEFAULT '',
            addressee_sc TEXT NOT NULL DEFAULT '',
            speech_genre TEXT NOT NULL DEFAULT '',
            abe_id TEXT NOT NULL DEFAULT '',
            is_clean_speaker INTEGER NOT NULL DEFAULT 0,
            speech_en TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE verse_index (
            kind TEXT NOT NULL,
            item_id TEXT NOT NULL,
            stream_idx INTEGER NOT NULL,
            seq INTEGER NOT NULL,
            book INTEGER NOT NULL,
            chapter INTEGER NOT NULL,
            verse INTEGER NOT NULL
        );
        """
    )

    vi_rows = []

    # 1. Gospel Harmony
    gh_count = 0
    with open(os.path.join(PARALLELS_DIR, "gospel_harmony.tsv"), encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            gh_count += 1
            item_id = row["ID"].strip()
            order = int(row["HarmonyOrder"])
            era_en = row["Era"].strip()
            era_tc, era_sc = ERA_MAP.get(era_en, (era_en, era_en))
            pt = row["ParallelType"].strip()
            pt_tc, pt_sc = PARALLEL_TYPE_MAP.get(pt, (pt, pt))
            cols = [row["Matthew"].strip(), row["Mark"].strip(), row["Luke"].strip(), row["John"].strip(), row["OtherNT"].strip()]
            stream_count = sum(1 for c in cols if c)
            is_unique = 1 if stream_count <= 1 else 0
            cur.execute(
                """INSERT INTO harmony VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                (
                    item_id, "gospel", order, era_en, era_tc, era_sc,
                    pt, pt_tc, pt_sc,
                    row["Topic_EN"].strip(), row["Topic_TC"].strip(), row["Topic_SC"].strip(),
                    is_unique, stream_count,
                    cols[0], cols[1], cols[2], cols[3], cols[4],
                    row["References"].strip(),
                ),
            )
            tuples = ast.literal_eval(row["Passages"])
            seq_by_stream = {}
            for b, c, v in tuples:
                if b == 40:
                    sidx = 0
                elif b == 41:
                    sidx = 1
                elif b == 42:
                    sidx = 2
                elif b == 43:
                    sidx = 3
                else:
                    sidx = 4
                seq = seq_by_stream.get(sidx, 0)
                seq_by_stream[sidx] = seq + 1
                vi_rows.append(("harmony_gospel", item_id, sidx, seq, b, c, v))

    # 2. OT Harmony
    oth_count = 0
    with open(os.path.join(PARALLELS_DIR, "ot_harmony.tsv"), encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            oth_count += 1
            item_id = row["ID"].strip()
            order = int(row["HarmonyOrder"])
            era_en = row["Era"].strip()
            era_tc, era_sc = ERA_MAP.get(era_en, (era_en, era_en))
            pt = row["ParallelType"].strip()
            pt_tc, pt_sc = PARALLEL_TYPE_MAP.get(pt, (pt, pt))
            cols = [row["Samuel_Kings"].strip(), row["Chronicles"].strip(), row["OtherPassages"].strip()]
            stream_count = sum(1 for c in cols if c)
            is_unique = 1 if stream_count <= 1 else 0
            cur.execute(
                """INSERT INTO harmony VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                (
                    item_id, "ot", order, era_en, era_tc, era_sc,
                    pt, pt_tc, pt_sc,
                    row["Topic_EN"].strip(), row["Topic_TC"].strip(), row["Topic_SC"].strip(),
                    is_unique, stream_count,
                    cols[0], cols[1], cols[2], "", "",
                    row["References"].strip(),
                ),
            )
            tuples = ast.literal_eval(row["Passages"])
            seq_by_stream = {}
            for b, c, v in tuples:
                if b in (9, 10, 11, 12):
                    sidx = 0
                elif b in (13, 14):
                    sidx = 1
                else:
                    sidx = 2
                seq = seq_by_stream.get(sidx, 0)
                seq_by_stream[sidx] = seq + 1
                vi_rows.append(("harmony_ot", item_id, sidx, seq, b, c, v))

    # 3. Parallels
    par_count = 0
    unmatched_stream_verses = 0
    with open(os.path.join(PARALLELS_DIR, "parallels.tsv"), encoding="utf-8") as f:
        for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
            par_count += 1
            item_id = row["ID"].strip()
            cat_en = row["Category"].strip()
            cat_tc, cat_sc = CATEGORY_MAP.get(cat_en, (cat_en, cat_en))
            pt = row["ParallelType"].strip()
            pt_tc, pt_sc = PARALLEL_TYPE_MAP.get(pt, (pt, pt))
            refs_str = row["References"].strip()
            tuples = ast.literal_eval(row["Passages"])
            valid_list = list(tuples)
            valid_set = set(tuples)

            stream_labels = [s.strip() for s in refs_str.split("||") if s.strip()]
            streams_meta = [{"idx": i, "label": lbl} for i, lbl in enumerate(stream_labels)]
            cur.execute(
                """INSERT INTO parallels VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                (
                    item_id, idx, cat_en, cat_tc, cat_sc,
                    pt, pt_tc, pt_sc,
                    row["Topic_EN"].strip(), row["Topic_TC"].strip(), row["Topic_SC"].strip(),
                    int(row["StreamCount"]), int(row["BookCount"]),
                    refs_str, json.dumps(streams_meta, ensure_ascii=False),
                ),
            )
            assigned = set()
            for sidx, lbl in enumerate(stream_labels):
                svs = parse_stream_refs(lbl, valid_list)
                for seq, (b, c, v) in enumerate(svs):
                    vi_rows.append(("parallel", item_id, sidx, seq, b, c, v))
                    assigned.add((b, c, v))
            # Ensure no tuple from Passages is ever dropped
            missing = [t for t in valid_list if t not in assigned]
            if missing:
                unmatched_stream_verses += len(missing)
                fallback_idx = max(0, len(stream_labels) - 1)
                base_seq = 10000
                for off, (b, c, v) in enumerate(missing):
                    vi_rows.append(("parallel", item_id, fallback_idx, base_seq + off, b, c, v))

    # 4. Promises
    prom_count = 0
    with open(os.path.join(PROMISES_DIR, "promises.tsv"), encoding="utf-8") as f:
        for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
            prom_count += 1
            item_id = f"PR{idx:03d}"
            tuples = ast.literal_eval(row["References"])
            books = len({b for b, _, _ in tuples})
            cur.execute(
                """INSERT INTO promises VALUES (?,?,?,?,?,?,?,?,?,?,?)""",
                (
                    item_id, idx,
                    row["Category_EN"].strip(), row["Category_TC"].strip(), row["Category_SC"].strip(),
                    row["Topic_EN"].strip(), row["Topic_TC"].strip(), row["Topic_SC"].strip(),
                    len(tuples), books, row["Passages"].strip(),
                ),
            )
            for seq, (b, c, v) in enumerate(tuples):
                vi_rows.append(("promise", item_id, 0, seq, b, c, v))

    # 5. NT Quotations of the OT (MT vs. LXX alignment)
    ntq_count = 0
    if os.path.exists(NT_QUOTATIONS_TSV):
        with open(NT_QUOTATIONS_TSV, encoding="utf-8-sig") as f:
            for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                ntq_count += 1
                cur.execute(
                    """INSERT INTO nt_ot_quotations VALUES (
                        ?,?,?,?,?,?,?,?,?,?,
                        ?,?,?,?,?,?,?,?,?,?,
                        ?,?,?,?,?,?,?,?,?,?,
                        ?,?
                    )""",
                    (
                        row["id"].strip(),
                        idx,
                        int(row["nt_book"]),
                        int(row["nt_chapter"]),
                        int(row["nt_verse"]),
                        row["nt_ref_en"].strip(),
                        row["nt_ref_tc"].strip(),
                        row["nt_ref_sc"].strip(),
                        int(row["ot_book"]),
                        int(row["ot_chapter"]),
                        int(row["ot_verse"]),
                        row["ot_ref_en"].strip(),
                        row["ot_ref_tc"].strip(),
                        row["ot_ref_sc"].strip(),
                        row.get("lxx_ref_en", "").strip(),
                        row["source_alignment"].strip(),
                        row.get("speaker_en", "").strip(),
                        row.get("speaker_tc", "").strip(),
                        row.get("speaker_sc", "").strip(),
                        row.get("category", "").strip(),
                        row.get("nt_abt_en", "").strip(),
                        row.get("ot_mt_abt_en", "").strip(),
                        row.get("ot_lxx_abt_en", "").strip(),
                        row.get("nt_abt_tc", "").strip(),
                        row.get("ot_mt_abt_tc", "").strip(),
                        row.get("ot_lxx_abt_tc", "").strip(),
                        row.get("nt_abt_sc", "").strip(),
                        row.get("ot_mt_abt_sc", "").strip(),
                        row.get("ot_lxx_abt_sc", "").strip(),
                        row.get("note_en", "").strip(),
                        row.get("note_tc", "").strip(),
                        row.get("note_sc", "").strip(),
                    ),
                )

    # 6. Curated Biblical Taxonomies (6 tables, 273 entries)
    tax_count = 0
    if os.path.isdir(TAXONOMIES_DIR):
        def add_tax(item_id, kind, order, b, c, v, b2, c2, v2, cat,
                    t_en, t_tc, t_sc, r_en, r_tc, r_sc, r2_en, r2_tc, r2_sc, payload):
            nonlocal tax_count
            tax_count += 1
            search_parts = [item_id, cat, t_en, t_tc, t_sc, r_en, r_tc, r_sc, r2_en, r2_tc, r2_sc]
            for k, val in payload.items():
                if isinstance(val, str) and val and not k.startswith(("abt_", "ot_abt_", "ot_lxx_", "nt_abt_")):
                    search_parts.append(val)
            cur.execute(
                """INSERT INTO taxonomies VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                (
                    item_id, kind, order, b, c, v, b2, c2, v2, cat,
                    t_en, t_tc, t_sc, r_en, r_tc, r_sc, r2_en, r2_tc, r2_sc,
                    " ".join(p for p in search_parts if p),
                    json.dumps(payload, ensure_ascii=False),
                ),
            )

        # 6a. Prayers
        p_path = os.path.join(TAXONOMIES_DIR, "prayers.tsv")
        if os.path.exists(p_path):
            with open(p_path, encoding="utf-8-sig") as f:
                for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                    add_tax(
                        row["id"].strip(), "prayer", idx,
                        int(row["book"]), int(row["chapter"]), int(row["verse"]), 0, 0, 0,
                        row.get("genre", "").strip(),
                        f'{row["speaker_en"].strip()} — {row.get("passage_ref", row["ref_en"]).strip()}',
                        f'{row["speaker_tc"].strip()} — {row["ref_tc"].strip()}',
                        f'{row["speaker_sc"].strip()} — {row["ref_sc"].strip()}',
                        row["ref_en"].strip(), row["ref_tc"].strip(), row["ref_sc"].strip(),
                        "", "", "",
                        {
                            "passage_ref": row.get("passage_ref", "").strip(),
                            "speaker_en": row.get("speaker_en", "").strip(),
                            "speaker_tc": row.get("speaker_tc", "").strip(),
                            "speaker_sc": row.get("speaker_sc", "").strip(),
                            "setting_en": row.get("setting_en", "").strip(),
                            "setting_tc": row.get("setting_tc", "").strip(),
                            "setting_sc": row.get("setting_sc", "").strip(),
                            "petition_en": row.get("petition_en", "").strip(),
                            "petition_tc": row.get("petition_tc", "").strip(),
                            "petition_sc": row.get("petition_sc", "").strip(),
                            "outcome_en": row.get("outcome_en", "").strip(),
                            "outcome_tc": row.get("outcome_tc", "").strip(),
                            "outcome_sc": row.get("outcome_sc", "").strip(),
                            "abt_en": row.get("abt_en", "").strip(),
                            "abt_tc": row.get("abt_tc", "").strip(),
                            "abt_sc": row.get("abt_sc", "").strip(),
                        },
                    )

        # 6b. Miracles
        m_path = os.path.join(TAXONOMIES_DIR, "miracles.tsv")
        if os.path.exists(m_path):
            with open(m_path, encoding="utf-8-sig") as f:
                for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                    add_tax(
                        row["id"].strip(), "miracle", idx,
                        int(row["book"]), int(row["chapter"]), int(row["verse"]), 0, 0, 0,
                        row.get("category", "").strip(),
                        row["name_en"].strip(), row["name_tc"].strip(), row["name_sc"].strip(),
                        row["ref_en"].strip(), row["ref_tc"].strip(), row["ref_sc"].strip(),
                        "", "", "",
                        {
                            "agent_en": row.get("agent_en", "").strip(),
                            "agent_tc": row.get("agent_tc", "").strip(),
                            "agent_sc": row.get("agent_sc", "").strip(),
                            "parallels": row.get("parallels", "").strip(),
                            "location_en": row.get("location_en", "").strip(),
                            "location_tc": row.get("location_tc", "").strip(),
                            "location_sc": row.get("location_sc", "").strip(),
                            "atlas_map": row.get("atlas_map", "").strip(),
                            "abt_en": row.get("abt_en", "").strip(),
                            "abt_tc": row.get("abt_tc", "").strip(),
                            "abt_sc": row.get("abt_sc", "").strip(),
                        },
                    )

        # 6c. Parables
        pa_path = os.path.join(TAXONOMIES_DIR, "parables.tsv")
        if os.path.exists(pa_path):
            with open(pa_path, encoding="utf-8-sig") as f:
                for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                    add_tax(
                        row["id"].strip(), "parable", idx,
                        int(row["book"]), int(row["chapter"]), int(row["verse"]), 0, 0, 0,
                        row.get("category", "").strip(),
                        row["name_en"].strip(), row["name_tc"].strip(), row["name_sc"].strip(),
                        row["ref_en"].strip(), row["ref_tc"].strip(), row["ref_sc"].strip(),
                        "", "", "",
                        {
                            "parallels": row.get("parallels", "").strip(),
                            "teaching_en": row.get("teaching_en", "").strip(),
                            "teaching_tc": row.get("teaching_tc", "").strip(),
                            "teaching_sc": row.get("teaching_sc", "").strip(),
                            "infographic": row.get("infographic", "").strip(),
                            "abt_en": row.get("abt_en", "").strip(),
                            "abt_tc": row.get("abt_tc", "").strip(),
                            "abt_sc": row.get("abt_sc", "").strip(),
                        },
                    )

        # 6d. Messianic Prophecies
        mp_path = os.path.join(TAXONOMIES_DIR, "messianic_prophecies.tsv")
        if os.path.exists(mp_path):
            with open(mp_path, encoding="utf-8-sig") as f:
                for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                    add_tax(
                        row["id"].strip(), "prophecy", idx,
                        int(row["ot_book"]), int(row["ot_chapter"]), int(row["ot_verse"]),
                        int(row["nt_book"]), int(row["nt_chapter"]), int(row["nt_verse"]),
                        "Messianic Prophecy",
                        row["theme_en"].strip(), row["theme_tc"].strip(), row["theme_sc"].strip(),
                        row["ot_ref_en"].strip(), row["ot_ref_tc"].strip(), row["ot_ref_sc"].strip(),
                        row["nt_ref_en"].strip(), row["nt_ref_tc"].strip(), row["nt_ref_sc"].strip(),
                        {
                            "summary_en": row.get("summary_en", "").strip(),
                            "summary_tc": row.get("summary_tc", "").strip(),
                            "summary_sc": row.get("summary_sc", "").strip(),
                            "ot_abt_en": row.get("ot_abt_en", "").strip(),
                            "ot_lxx_en": row.get("ot_lxx_en", "").strip(),
                            "nt_abt_en": row.get("nt_abt_en", "").strip(),
                            "ot_abt_tc": row.get("ot_abt_tc", "").strip(),
                            "ot_lxx_tc": row.get("ot_lxx_tc", "").strip(),
                            "nt_abt_tc": row.get("nt_abt_tc", "").strip(),
                            "ot_abt_sc": row.get("ot_abt_sc", "").strip(),
                            "ot_lxx_sc": row.get("ot_lxx_sc", "").strip(),
                            "nt_abt_sc": row.get("nt_abt_sc", "").strip(),
                        },
                    )

        # 6e. Divine Names & Titles
        dn_path = os.path.join(TAXONOMIES_DIR, "divine_names_titles.tsv")
        if os.path.exists(dn_path):
            with open(dn_path, encoding="utf-8-sig") as f:
                for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                    add_tax(
                        row["id"].strip(), "divine_name", idx,
                        int(row["book"]), int(row["chapter"]), int(row["verse"]), 0, 0, 0,
                        row.get("testament", "").strip(),
                        row["name_en"].strip(), row["name_tc"].strip(), row["name_sc"].strip(),
                        row["ref_en"].strip(), row["ref_tc"].strip(), row["ref_sc"].strip(),
                        "", "", "",
                        {
                            "original_text": row.get("original_text", "").strip(),
                            "transliteration": row.get("transliteration", "").strip(),
                            "meaning_en": row.get("meaning_en", "").strip(),
                            "meaning_tc": row.get("meaning_tc", "").strip(),
                            "meaning_sc": row.get("meaning_sc", "").strip(),
                            "abt_en": row.get("abt_en", "").strip(),
                            "abt_tc": row.get("abt_tc", "").strip(),
                            "abt_sc": row.get("abt_sc", "").strip(),
                        },
                    )

        # 6f. Covenants, Feasts, Offerings & Chiasms
        cf_path = os.path.join(TAXONOMIES_DIR, "covenants_feasts_chiasms.tsv")
        if os.path.exists(cf_path):
            with open(cf_path, encoding="utf-8-sig") as f:
                for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                    add_tax(
                        row["id"].strip(), "structure", idx,
                        int(row["book"]), int(row["chapter"]), int(row["verse"]), 0, 0, 0,
                        row.get("group", "").strip(),
                        row["name_en"].strip(), row["name_tc"].strip(), row["name_sc"].strip(),
                        row["ref_en"].strip(), row["ref_tc"].strip(), row["ref_sc"].strip(),
                        "", "", "",
                        {
                            "detail_en": row.get("detail_en", "").strip(),
                            "detail_tc": row.get("detail_tc", "").strip(),
                            "detail_sc": row.get("detail_sc", "").strip(),
                            "fulfillment_en": row.get("fulfillment_en", "").strip(),
                            "fulfillment_tc": row.get("fulfillment_tc", "").strip(),
                            "fulfillment_sc": row.get("fulfillment_sc", "").strip(),
                            "infographic": row.get("infographic", "").strip(),
                            "abt_en": row.get("abt_en", "").strip(),
                            "abt_tc": row.get("abt_tc", "").strip(),
                            "abt_sc": row.get("abt_sc", "").strip(),
                        },
                    )

    # 7. Direct Speech ("Who Speaks to Whom") with import-time speaker/addressee cleanup
    ds_count = 0
    ds_clean_count = 0
    bp_to_abe = {}
    if os.path.exists(ABE_INDEX_DB):
        try:
            acon = sqlite3.connect(ABE_INDEX_DB)
            for pid, aid, nen, ntc, nsc in acon.execute(
                "SELECT person_id, abe_id, name_en, name_tc, name_sc FROM people WHERE abe_id != ''"
            ):
                bp_to_abe[str(pid).strip()] = (aid.strip(), nen.strip(), ntc.strip(), nsc.strip())
            acon.close()
        except Exception:
            pass

    LEADING_PREFIX_RE = re.compile(
        r"^(?:then|and|but|so|for|or|now|also|again|yet|therefore|however|moreover|when|afterward|immediately)\s+",
        re.IGNORECASE,
    )
    NOISY_SPEAKERS = {
        "", "unspecified", "he", "she", "they", "i", "we", "you", "it", "him", "her", "them",
        "me", "us", "this", "that", "these", "those", "who", "someone", "one", "some", "others",
        "and", "then", "but", "so", "for", "or", "now", "also", "again", "yet", "there", "here",
        "all", "each", "both", "another", "himself", "herself", "themselves", "my", "his", "their",
    }
    CANONICAL_SPEAKERS = {
        "jesus christ": ("Jesus", "耶穌", "耶稣"),
        "jesus": ("Jesus", "耶穌", "耶稣"),
        "the lord": ("The LORD", "耶和華", "耶和华"),
        "lord": ("The LORD", "耶和華", "耶和华"),
        "lord god": ("The LORD God", "耶和華神", "耶和华神"),
        "the lord god": ("The LORD God", "耶和華神", "耶和华神"),
        "god": ("God", "神", "神"),
    }

    def clean_actor(en_raw, tc_raw, sc_raw, is_speaker=True):
        s = re.sub(r"\s+", " ", (en_raw or "").strip()).strip(" ,;:\"“”'")
        prev = None
        while s and s != prev:
            prev = s
            s = LEADING_PREFIX_RE.sub("", s).strip(" ,;:\"“”'")
        low = s.lower()
        if low in CANONICAL_SPEAKERS:
            return (*CANONICAL_SPEAKERS[low], True)
        if not s or low in NOISY_SPEAKERS or s[0].islower() or len(s) > 64:
            if not is_speaker:
                return ("", "", "", False)
            return (s if s and low != "unspecified" else "", "", "", False)
        tc = (tc_raw or "").strip()
        sc = (sc_raw or "").strip()
        if tc.lower() == "unspecified":
            tc = ""
        if sc.lower() == "unspecified":
            sc = ""
        return (s, tc or s, sc or tc or s, True)

    if os.path.exists(DIRECT_SPEECH_TSV):
        ds_rows = []
        with open(DIRECT_SPEECH_TSV, encoding="utf-8-sig") as f:
            for idx, row in enumerate(csv.DictReader(f, delimiter="\t"), start=1):
                sp_en, sp_tc, sp_sc, sp_clean = clean_actor(
                    row.get("speaker_en", ""), row.get("speaker_tc", ""), row.get("speaker_sc", ""), True
                )
                ad_en, ad_tc, ad_sc, _ = clean_actor(
                    row.get("addressee_en", ""), row.get("addressee_tc", ""), row.get("addressee_sc", ""), False
                )
                abe_id = ""
                pids = [p.strip() for p in re.split(r"[,\s;]+", row.get("person_ids", "")) if p.strip().isdigit()]
                for num in pids:
                    hit = bp_to_abe.get(num)
                    if hit:
                        abe_id = hit[0]
                        # If raw speaker was noisy/pronoun and there's a single unambiguous person_id, adopt v7 name
                        if not sp_clean and len(pids) == 1 and hit[1]:
                            c_low = hit[1].lower()
                            if c_low in CANONICAL_SPEAKERS:
                                sp_en, sp_tc, sp_sc = CANONICAL_SPEAKERS[c_low]
                            else:
                                sp_en, sp_tc, sp_sc = hit[1], hit[2] or hit[1], hit[3] or hit[1]
                            sp_clean = True
                        break
                if sp_clean:
                    ds_clean_count += 1
                ds_count += 1
                ds_rows.append((
                    row["speech_id"].strip(),
                    idx,
                    int(row["book"]),
                    int(row["chapter"]),
                    int(row["start_verse"]),
                    int(row["end_verse"]),
                    row.get("ref_en", "").strip(),
                    row.get("ref_tc", "").strip(),
                    row.get("ref_sc", "").strip(),
                    sp_en, sp_tc, sp_sc,
                    ad_en, ad_tc, ad_sc,
                    row.get("speech_genre", "").strip(),
                    abe_id,
                    1 if sp_clean else 0,
                    row.get("speech_en", "").strip(),
                ))
        cur.executemany(
            "INSERT INTO direct_speech VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
            ds_rows,
        )

    cur.executemany("INSERT INTO verse_index VALUES (?,?,?,?,?,?,?)", vi_rows)

    cur.executescript(
        """
        CREATE INDEX idx_harmony_corpus_order ON harmony (corpus, harmony_order);
        CREATE INDEX idx_parallels_order ON parallels (sort_order);
        CREATE INDEX idx_promises_order ON promises (sort_order);
        CREATE INDEX idx_ntq_order ON nt_ot_quotations (sort_order);
        CREATE INDEX idx_ntq_nt_bcv ON nt_ot_quotations (nt_book, nt_chapter, nt_verse);
        CREATE INDEX idx_ntq_ot_bcv ON nt_ot_quotations (ot_book, ot_chapter, ot_verse);
        CREATE INDEX idx_ntq_align ON nt_ot_quotations (source_alignment);
        CREATE INDEX idx_tax_kind_order ON taxonomies (kind, sort_order);
        CREATE INDEX idx_tax_bcv ON taxonomies (book, chapter, verse);
        CREATE INDEX idx_tax_bcv2 ON taxonomies (book2, chapter2, verse2);
        CREATE INDEX idx_ds_bc ON direct_speech (book, chapter, start_verse);
        CREATE INDEX idx_ds_speaker ON direct_speech (is_clean_speaker, speaker_en);
        CREATE INDEX idx_ds_genre ON direct_speech (speech_genre);
        CREATE INDEX idx_vi_bcv ON verse_index (book, chapter, verse, kind);
        CREATE INDEX idx_vi_bc ON verse_index (book, chapter, kind);
        CREATE INDEX idx_vi_item ON verse_index (kind, item_id, stream_idx, seq);
        """
    )

    cur.executemany(
        "INSERT INTO meta VALUES (?, ?)",
        [
            ("schema_version", "3"),
            ("gospel_harmony_count", str(gh_count)),
            ("ot_harmony_count", str(oth_count)),
            ("parallels_count", str(par_count)),
            ("promises_count", str(prom_count)),
            ("nt_ot_quotations_count", str(ntq_count)),
            ("taxonomies_count", str(tax_count)),
            ("direct_speech_count", str(ds_count)),
            ("direct_speech_clean_count", str(ds_clean_count)),
            ("verse_index_count", str(len(vi_rows))),
        ],
    )
    con.commit()
    cur.execute("VACUUM")
    con.close()

    size_kb = os.path.getsize(out_path) / 1024.0
    print(f"Built {out_path} ({size_kb:.1f} KB)")
    print(f"  gospel_harmony={gh_count}, ot_harmony={oth_count}, parallels={par_count}, promises={prom_count}, nt_ot_quotations={ntq_count}")
    print(f"  taxonomies={tax_count}, direct_speech={ds_count} (clean_speakers={ds_clean_count})")
    print(f"  verse_index={len(vi_rows)}, unmatched_parallel_verses={unmatched_stream_verses}")


if __name__ == "__main__":
    out = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_OUT
    build(out)
