#!/usr/bin/env python3
"""Add compact verse-level MT vs. LXX divergence index to mapping_BHSA_LXX.sqlite.

Reads /Users/admin/dev/accord-bible-study-datasets/01_mt_lxx_nt_alignment/mt_lxx_ot_comparison.tsv
and stores only (book, chapter, verse, divergence_class, lexical_similarity) into a
`verse_divergence` table (~350 KB) without duplicating ABT/ABT-LXX prose text.
"""

import csv
import os
import sqlite3
import sys

COMPARISON_TSV = "/Users/admin/dev/accord-bible-study-datasets/01_mt_lxx_nt_alignment/mt_lxx_ot_comparison.tsv"
DEFAULT_DB = os.path.expanduser("~/accordbible/data/mapping_BHSA_LXX.sqlite")


def add_divergence_index(db_path: str, tsv_path: str = COMPARISON_TSV) -> None:
    if not os.path.exists(db_path):
        raise FileNotFoundError(f"Database not found: {db_path}")
    if not os.path.exists(tsv_path):
        raise FileNotFoundError(f"TSV not found: {tsv_path}")

    rows = []
    counts = {}
    with open(tsv_path, encoding="utf-8-sig") as f:
        for row in csv.DictReader(f, delimiter="\t"):
            b = int(row["book"])
            c = int(row["chapter"])
            v = int(row["verse"])
            cls = row["divergence_class"].strip()
            sim_raw = row.get("lexical_similarity", "").strip()
            sim = float(sim_raw) if sim_raw else 0.0
            rows.append((b, c, v, cls, sim))
            counts[cls] = counts.get(cls, 0) + 1

    con = sqlite3.connect(db_path)
    cur = con.cursor()
    cur.executescript(
        """
        DROP TABLE IF EXISTS verse_divergence;
        CREATE TABLE verse_divergence (
            b INTEGER NOT NULL,
            c INTEGER NOT NULL,
            v INTEGER NOT NULL,
            divergence_class TEXT NOT NULL,
            lexical_similarity REAL NOT NULL DEFAULT 0.0,
            PRIMARY KEY (b, c, v)
        ) WITHOUT ROWID;
        """
    )
    cur.executemany(
        "INSERT OR REPLACE INTO verse_divergence (b, c, v, divergence_class, lexical_similarity) VALUES (?, ?, ?, ?, ?)",
        rows,
    )
    cur.execute("CREATE INDEX idx_vd_bc_cls ON verse_divergence (b, c, divergence_class)")
    con.commit()
    con.close()

    size_mb = os.path.getsize(db_path) / (1024.0 * 1024.0)
    print(f"Updated {db_path} ({size_mb:.2f} MB) with {len(rows)} verse_divergence rows:")
    for k, v in sorted(counts.items()):
        print(f"  {k}: {v}")


if __name__ == "__main__":
    target = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_DB
    add_divergence_index(target)
