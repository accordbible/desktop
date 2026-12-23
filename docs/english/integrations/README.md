# Integrations & API

AccordBible is designed as an interconnected ecosystem: every verse, word, tool, custom module, deep link, and local API endpoint speaks the same language.

## Guides in This Section

- [Custom Resources (`~/accordbible/data_custom/`)](custom_resources.md) — Adding your own custom `.bible`, `.commentary`, `.book`, `.clause`, audio, and podcast files without touching core libraries
- [Deep Links (`accordbible://`) & Local HTTP API](deep_links_and_local_api.md) — `accordbible://` deep links, QR code sharing, single-instance routing, local REST API (`127.0.0.1:33355`), and the triple-colon (`:::`) query engine
- [Google Drive Notes Sync — Setup & Troubleshooting](google_drive_sync.md) — Complete Google Cloud OAuth 2.0 setup, direct Console links, fixing blocked auth URLs (`access_denied`, `redirect_uri_mismatch`, `invalid_grant`, `invalid_client`), and rotating/resetting existing keys

---

## Built-In Cross-Tool Integration Map

From any passage in the Bible pane, you are one click away from:
1. **Verse Number / Context Menu** → *Commentary*, *Cross-References*, *Treasury (TSKe)*, *Morphology*, *Verse Indexes*, *Verse Comparison*, *Notes*, *Highlight*, *Quote in Agents*.
2. **Original-Language Word Hover** → *Morphology*, *Strong's Lexicon*, *BHS5/OGNT Audio*, *Mutual Clause & Lexical Highlighting*.
3. **Chapter & Book Menus** → *Chapter Summary*, *Chapter Indexes*, *Chapter Comparison*, *Book Analysis*, *Book Indexes*, *Audio*, *Podcast*.
4. **Toolbar Share** → *`accordbible://` Deep Link* & *QR Code*.
