#!/usr/bin/env python3
"""Build ~/accordbible/data/chronology.sqlite and install book timeline PNGs
from /Users/admin/dev/bible-chronology.

Schema:
  events(id, lang, dataset, sort_order, year, year_sort, era, scope, event,
         reference, alt_dates, anchor_evidence, confidence, analysis)
  book_timelines(book_id, lang, title, canon_order, date_range, composition,
                 anchors, overall_confidence, overview, debates, cross_refs,
                 image_file)
  book_timeline_rows(id, book_id, lang, row_order, date, event, reference,
                     confidence, notes)
"""
from __future__ import annotations

import argparse
import importlib.util
import os
import re
import shutil
import sqlite3
from pathlib import Path

LANG_MAP = [
    ("en", "English", ""),
    ("tc", "TraditionalChinese", "_zh_Hant"),
    ("sc", "SimplifiedChinese", "_zh_Hans"),
]

CONF_RE = re.compile(r"\b(High|Medium|Low|Debated)\b", re.IGNORECASE)


def normalize_confidence(raw: str) -> str:
    m = CONF_RE.search(raw or "")
    if not m:
        return "Debated"
    val = m.group(1).lower()
    return {"high": "High", "medium": "Medium", "low": "Low", "debated": "Debated"}[val]


def load_py_events(path: Path) -> list[dict]:
    spec = importlib.util.spec_from_file_location(path.stem, path)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"Could not load {path}")
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return list(getattr(mod, "bible_events", []))


def clean_cross_refs(text: str) -> str:
    """Convert absolute file:///.../book-by-book-timelines/.../NN_Book.md links
    into clean internal book-timeline references `book:<NN>` so the UI can jump
    between books cleanly."""
    def repl_book(m: re.Match) -> str:
        label = m.group(1)
        num = int(m.group(2))
        return f"[{label}](book:{num})"

    text = re.sub(
        r"\[([^\]]+)\]\(file:///[^)]*/(\d{2})_[^)/]+\.md\)",
        repl_book,
        text,
    )
    # Strip raw file:/// links to .py files, leaving clean inline code
    text = re.sub(
        r"\[(`[^`]+`)\]\(file:///[^)]+\.py\)",
        r"\1",
        text,
    )
    return text.strip()


def parse_book_markdown(path: Path) -> dict:
    raw = path.read_text(encoding="utf-8")
    lines = raw.splitlines()

    title = ""
    meta_lines: list[str] = []
    sections: dict[str, list[str]] = {}
    current_section: str | None = None

    for line in lines:
        if not title and line.startswith("# "):
            title = line[2:].strip()
            continue
        if line.startswith("## "):
            current_section = line[3:].strip()
            sections[current_section] = []
            continue
        if current_section is None:
            if line.strip().startswith("- **"):
                meta_lines.append(line.strip())
        else:
            sections[current_section].append(line)

    # Extract the 5 standard metadata bullet fields in order
    meta_vals: list[str] = []
    for ml in meta_lines:
        # Format: - **Label:** Value  or  - **Label：** Value
        m = re.match(r"^-\s+\*\*[^*]+\*\*\s*(.*)$", ml)
        val = m.group(1).strip() if m else ml
        # Strip leading colon if outside bold
        val = re.sub(r"^[:：]\s*", "", val)
        meta_vals.append(val)

    def meta_at(idx: int) -> str:
        return meta_vals[idx] if idx < len(meta_vals) else ""

    # Section order is always: Overview, Detailed Timeline, Debates, Cross-References
    sec_keys = list(sections.keys())
    overview = "\n".join(sections[sec_keys[0]]).strip() if len(sec_keys) > 0 else ""
    table_lines = sections[sec_keys[1]] if len(sec_keys) > 1 else []
    debates = "\n".join(sections[sec_keys[2]]).strip() if len(sec_keys) > 2 else ""
    cross_refs = clean_cross_refs("\n".join(sections[sec_keys[3]])) if len(sec_keys) > 3 else ""

    rows: list[dict] = []
    for tl in table_lines:
        s = tl.strip()
        if not s.startswith("|") or not s.endswith("|"):
            continue
        cells = [c.strip() for c in s.strip("|").split("|")]
        if len(cells) < 5:
            continue
        # Skip header & separator rows
        if all(set(c) <= {"-", ":", " "} for c in cells):
            continue
        if not rows and cells[0] in ("Date", "年代"):
            continue
        rows.append(
            {
                "date": cells[0],
                "event": cells[1],
                "reference": cells[2],
                "confidence": normalize_confidence(cells[3]),
                "notes": cells[4],
            }
        )

    return {
        "title": title,
        "canon_order": meta_at(0),
        "date_range": meta_at(1),
        "composition": meta_at(2),
        "anchors": meta_at(3),
        "overall_confidence": normalize_confidence(meta_at(4)),
        "overview": overview,
        "debates": debates,
        "cross_refs": cross_refs,
        "rows": rows,
    }


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--source", default="/Users/admin/dev/bible-chronology")
    ap.add_argument("--data-dir", default=os.path.expanduser("~/accordbible/data"))
    ap.add_argument("--skip-images", action="store_true")
    args = ap.parse_args()

    src = Path(args.source)
    data_dir = Path(args.data_dir)
    db_path = data_dir / "chronology.sqlite"
    tmp_db = data_dir / ".chronology.sqlite.tmp"
    if tmp_db.exists():
        tmp_db.unlink()

    conn = sqlite3.connect(tmp_db)
    cur = conn.cursor()
    cur.executescript(
        """
        CREATE TABLE events (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            lang TEXT NOT NULL,
            dataset TEXT NOT NULL,
            sort_order INTEGER NOT NULL,
            year TEXT NOT NULL,
            year_sort INTEGER NOT NULL,
            era TEXT NOT NULL,
            scope TEXT NOT NULL,
            event TEXT NOT NULL,
            reference TEXT NOT NULL,
            alt_dates TEXT NOT NULL,
            anchor_evidence TEXT NOT NULL,
            confidence TEXT NOT NULL,
            analysis TEXT NOT NULL
        );
        CREATE INDEX idx_events_lang_sort ON events(lang, year_sort, sort_order);
        CREATE INDEX idx_events_lang_scope ON events(lang, scope);
        CREATE INDEX idx_events_lang_era ON events(lang, era);

        CREATE TABLE book_timelines (
            book_id INTEGER NOT NULL,
            lang TEXT NOT NULL,
            title TEXT NOT NULL,
            canon_order TEXT NOT NULL,
            date_range TEXT NOT NULL,
            composition TEXT NOT NULL,
            anchors TEXT NOT NULL,
            overall_confidence TEXT NOT NULL,
            overview TEXT NOT NULL,
            debates TEXT NOT NULL,
            cross_refs TEXT NOT NULL,
            image_file TEXT NOT NULL,
            PRIMARY KEY (book_id, lang)
        );

        CREATE TABLE book_timeline_rows (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            book_id INTEGER NOT NULL,
            lang TEXT NOT NULL,
            row_order INTEGER NOT NULL,
            date TEXT NOT NULL,
            event TEXT NOT NULL,
            reference TEXT NOT NULL,
            confidence TEXT NOT NULL,
            notes TEXT NOT NULL
        );
        CREATE INDEX idx_btr_book_lang ON book_timeline_rows(book_id, lang, row_order);
        """
    )

    total_events = 0
    total_books = 0
    total_rows = 0

    for lang, folder, py_suffix in LANG_MAP:
        hb_events = load_py_events(src / f"bible_events_HB_and_LXX{py_suffix}.py")
        nt_events = load_py_events(src / f"bible_events_NT{py_suffix}.py")
        combined = [(e, "HB_LXX", idx) for idx, e in enumerate(hb_events)] + [
            (e, "NT", 10000 + idx) for idx, e in enumerate(nt_events)
        ]
        combined.sort(key=lambda item: (item[0].get("year_sort") if item[0].get("year_sort") is not None else -99999, item[2]))
        for order, (ev, dataset, _) in enumerate(combined):
            cur.execute(
                """
                INSERT INTO events (
                    lang, dataset, sort_order, year, year_sort, era, scope,
                    event, reference, alt_dates, anchor_evidence, confidence, analysis
                ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                """,
                (
                    lang,
                    dataset,
                    order,
                    str(ev.get("year") or ""),
                    int(ev.get("year_sort") if ev.get("year_sort") is not None else -99999),
                    str(ev.get("era") or ""),
                    str(ev.get("scope") or ""),
                    str(ev.get("event") or ""),
                    str(ev.get("reference") or ""),
                    str(ev.get("alt_dates") or ""),
                    str(ev.get("anchor_evidence") or ""),
                    normalize_confidence(str(ev.get("confidence") or "")),
                    str(ev.get("analysis") or ""),
                ),
            )
            total_events += 1

        book_dir = src / "book-by-book-timelines" / folder
        img_src_dir = book_dir / "images"
        img_dst_dir = data_dir / "timelines" / "books" / lang
        if not args.skip_images:
            img_dst_dir.mkdir(parents=True, exist_ok=True)

        for md_path in sorted(book_dir.glob("[0-9][0-9]_*.md")):
            m = re.match(r"^(\d{2})_(.+)\.md$", md_path.name)
            if not m:
                continue
            book_id = int(m.group(1))
            img_name = md_path.stem + ".png"
            parsed = parse_book_markdown(md_path)
            cur.execute(
                """
                INSERT INTO book_timelines (
                    book_id, lang, title, canon_order, date_range, composition,
                    anchors, overall_confidence, overview, debates, cross_refs, image_file
                ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                """,
                (
                    book_id,
                    lang,
                    parsed["title"],
                    parsed["canon_order"],
                    parsed["date_range"],
                    parsed["composition"],
                    parsed["anchors"],
                    parsed["overall_confidence"],
                    parsed["overview"],
                    parsed["debates"],
                    parsed["cross_refs"],
                    img_name,
                ),
            )
            total_books += 1
            for r_idx, row in enumerate(parsed["rows"]):
                cur.execute(
                    """
                    INSERT INTO book_timeline_rows (
                        book_id, lang, row_order, date, event, reference, confidence, notes
                    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
                    """,
                    (
                        book_id,
                        lang,
                        r_idx,
                        row["date"],
                        row["event"],
                        row["reference"],
                        row["confidence"],
                        row["notes"],
                    ),
                )
                total_rows += 1

            if not args.skip_images:
                src_img = img_src_dir / img_name
                dst_img = img_dst_dir / img_name
                if src_img.exists():
                    if not dst_img.exists() or dst_img.stat().st_size != src_img.stat().st_size:
                        shutil.copy2(src_img, dst_img)

    conn.commit()
    cur.execute("VACUUM")
    conn.close()
    tmp_db.replace(db_path)

    print(
        f"Built {db_path} ({db_path.stat().st_size / 1024:.1f} KB): "
        f"{total_events} events, {total_books} book timelines, {total_rows} timeline rows."
    )
    if not args.skip_images:
        for lang, _, _ in LANG_MAP:
            d = data_dir / "timelines" / "books" / lang
            cnt = len(list(d.glob("*.png")))
            print(f"  {d}: {cnt} PNGs")


if __name__ == "__main__":
    main()
