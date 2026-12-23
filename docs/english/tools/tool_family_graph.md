# Family Tree & Relationship Graphs

The **Relationships** tool (`FamilyTool.vue` + `RelationGraph.vue`) lets you explore biblical genealogy interactively — showing parents, spouse(s), children, full siblings, and half-siblings for biblical figures, plus an embedded visual **Relationship Graph**.

---

## User Guide (Step-by-Step)

1. **Open Relationships**: Choose **Relationships** from the **Left Drawer → Search & Reference**, or click a person from **Indexes → People Relationship Graph**.
2. **Pick a Person**:
   - Click the **Person** dropdown and start typing (debounced search with virtual scrolling for large lists).
   - Selecting a person immediately centers their family card.
3. **Read the Family Card**:
   - **Parents** appear above the center card.
   - **Center Card** highlights the selected person (color-coded by sex) along with **Spouse / Spouses** inside the card.
   - **Children** appear directly below the center card.
   - Collapsible sections expand to show **Siblings**, **Half-Siblings [same father]**, and **Half-Siblings [same mother]** with counts.
   - Click **any relative chip** to re-center the tree on that person and walk across generations.
4. **Explore the Interactive Relationship Graph**:
   - Expand **Relationship Graph** at the bottom of the card.
   - Hover/click nodes to inspect relationships visually and click any node to jump directly to that person.
5. **Jump to Related Study Tools**:
   - **Bible Characters** (`person` icon): Opens the full character biography/entry.
   - **Show All Verses** (`auto_stories` icon): Lists every Scripture verse mentioning the selected person.

---

## Developer Reference

### Key Files
- `frontend/src/components/tools/FamilyTool.vue` — Person selector, structured family card, collapsible sibling groups, quick links to Characters & Verses
- `frontend/src/components/tools/RelationGraph.vue` — Reusable SVG/interactive node-link graph component accepting `{ nodes: RelNode[], links: RelLink[], centerId: number }` and emitting `@select(id)`

### RPC Methods (`callGo<T>(...)`)
- `ListPeople()` → returns `Person[]` (`{ id, name, sex, role? }`)
- `GetFamilyGraph(id)` → returns `Graph`:
  ```ts
  interface Graph {
    id: number
    name: string
    sex: string
    parents: Person[]
    spouses: Person[]
    children: Person[]
    siblings: Person[]
    siblings_same_father: Person[]
    siblings_same_mother: Person[]
  }
  ```

### Notes for Contributors
- `RelationGraph.vue` is reusable — it is also used inside **Indexes** to visualize people connected to a chapter or book.
- `familyNodes` deduplicates node IDs across all relationship arrays before passing them to `RelationGraph`.
