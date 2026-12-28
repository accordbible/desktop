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

    cur.executemany("INSERT INTO verse_index VALUES (?,?,?,?,?,?,?)", vi_rows)

    cur.executescript(
        """
        CREATE INDEX idx_harmony_corpus_order ON harmony (corpus, harmony_order);
        CREATE INDEX idx_parallels_order ON parallels (sort_order);
        CREATE INDEX idx_promises_order ON promises (sort_order);
        CREATE INDEX idx_vi_bcv ON verse_index (book, chapter, verse, kind);
        CREATE INDEX idx_vi_bc ON verse_index (book, chapter, kind);
        CREATE INDEX idx_vi_item ON verse_index (kind, item_id, stream_idx, seq);
        """
    )

    cur.executemany(
        "INSERT INTO meta VALUES (?, ?)",
        [
            ("schema_version", "1"),
            ("gospel_harmony_count", str(gh_count)),
            ("ot_harmony_count", str(oth_count)),
            ("parallels_count", str(par_count)),
            ("promises_count", str(prom_count)),
            ("verse_index_count", str(len(vi_rows))),
        ],
    )
    con.commit()
    cur.execute("VACUUM")
    con.close()

    size_kb = os.path.getsize(out_path) / 1024.0
    print(f"Built {out_path} ({size_kb:.1f} KB)")
    print(f"  gospel_harmony={gh_count}, ot_harmony={oth_count}, parallels={par_count}, promises={prom_count}")
    print(f"  verse_index={len(vi_rows)}, unmatched_parallel_verses={unmatched_stream_verses}")


if __name__ == "__main__":
    out = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_OUT
    build(out)
