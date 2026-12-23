# Sequence of Events Surrounding the Parousia

The **Parousia** view (`ParousiaView.vue`) is a built-in, bilingual (**English / 中文**) interactive eschatology study guide presenting a **Premillennial & Post-tribulation** sequence of events surrounding the return of Christ, anchored to *1 Corinthians 15:23–27*, the Pauline Epistles, and *Revelation 20*.

---

## User Guide (Step-by-Step)

1. **Open the View**: Select the Parousia teaching link from the app menu or deep link (`parousia` / `parousia_zh`).
2. **Switch Languages**: Use the **English / 中文** toggle in the top-right corner at any time. The starting language automatically follows your UI language (or `tab.query` when explicitly passed as `eng` or `zh`).
3. **Explore Foundational Blocks**: Expand or collapse the thematic summary sections at the top (e.g., *The Return of Jesus*, *Witnesses Surrounding the Parousia Event*).
4. **Walk Through the Visual Timeline**:
   - **Stage 1: Resurrection of Jesus** (*The Firstfruits*)
   - **Prelude: Post-tribulation** (*Tribulation before the Parousia*)
   - **Stage 2: The Parousia** (*Resurrection & Messianic Reign*)
   - **Stage 3: The End** (*General Resurrection, Final Judgment, Renewal of Creation*)
5. **Jump to Any Verse**: Click any outlined Scripture chip (e.g., `1 Cor 15:23`, `Rev 20:4-6`, `Rom 8:19-20`) — AccordBible resolves the reference in either English or Chinese and opens it straight in the Bible pane.

---

## Developer Reference

### Key Files
- `frontend/src/components/teachings/ParousiaView.vue` — Self-contained Quasar `q-expansion-item` + `q-timeline` view with bilingual structured datasets (`eng`, `zh`).

### RPC Methods (`callGo<T>(...)`)
- `ResolveReference(text)` → parses both English and Chinese Scripture references (`{ b, c, v }`) and opens them via `store`.

### Notes for Contributors
- All verse chips route through `ResolveReference`, so adding new sections or stages only requires updating the structured `eng` / `zh` arrays in `ParousiaView.vue`.
