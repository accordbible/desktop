import { selectionForSearch } from '../composables/useBibleEvents'
import { verseComparisonBibles } from './bibleOptions'

// Same sequence as the left menu: study tools, then search, then AccordBible Agents.
export const toolOptions = [
  'BookIndex', 'ChapterIndex', 'Indexes', 'Analysis', 'Summary',
  'Xrefs', 'Treasury', 'Commentary', 'Morphology', 'CompareChapter',
  'VerseComparison', 'Timelines', 'Chronology', 'Audio', 'Podcast',
  'ReadingPlan', 'Books', 'BookNote', 'ChapterNote', 'VerseNote', 'Notepad', 'StudyHub', 'MultiTool',
  'Verses', 'Harmony', 'Parallels', 'Promises', 'BibleLists', 'Relationships',
  'Infographics', 'Atlas', 'Maps', 'Journey',
  'Encyclopedias', 'WordStudy', 'Lexicons', 'Chat', 'Agents',
]

export const searchToolIds = [
  'Verses', 'Harmony', 'Parallels', 'Promises', 'BibleLists', 'Relationships',
  'Infographics', 'Atlas', 'Maps', 'Journey',
  'Encyclopedias', 'WordStudy', 'Lexicons',
]

export function isSearchTool(id: string) {
  return (searchToolIds as readonly string[]).includes(id)
}

export const studyToolIds = toolOptions.filter((id) => !isSearchTool(id) && id !== 'Agents' && id !== 'Chat')

// A pane cannot contain the workspace that holds the panes.
export const paneToolOptions = toolOptions.filter((id) => id !== 'MultiTool')

export function isNoteToolId(id: string): id is 'BookNote' | 'ChapterNote' | 'VerseNote' {
  return id === 'BookNote' || id === 'ChapterNote' || id === 'VerseNote'
}

export function noteTabPayload(
  id: 'BookNote' | 'ChapterNote' | 'VerseNote',
  bcv: { b: number; c: number; v?: number },
  bookName: string,
  labelSuffix: string,
) {
  if (id === 'BookNote') {
    return { b: bcv.b, c: 0, v: 0, label: `${bookName} ${labelSuffix}` }
  }
  if (id === 'ChapterNote') {
    return { b: bcv.b, c: bcv.c, v: 0, label: `${bookName} ${bcv.c} ${labelSuffix}` }
  }
  const v = bcv.v || 1
  return { b: bcv.b, c: bcv.c, v, label: `${bookName} ${bcv.c}:${v} ${labelSuffix}` }
}

export const toolLabel: Record<string, string> = {
  Commentary: 'Commentary',
  Morphology: 'Morphology',
  Xrefs: 'Cross-references',
  Treasury: 'Treasury',
  Summary: 'Chapter Summary',
  Indexes: 'Verse Indexes',
  ChapterIndex: 'Chapter Indexes',
  BookIndex: 'Book Indexes',
  CompareChapter: 'Chapter Comparison',
  VerseComparison: 'Verse Comparison',
  Audio: 'Bible Audio',
  Podcast: 'Bible Podcast',
  Analysis: 'Book Analysis',
  Timelines: 'Bible Timelines',
  Chronology: 'Bible Chronology',
  Books: 'Books',
  ReadingPlan: 'Bible Reading Plan',
  Notes: 'Notes',
  BookNote: 'Book Note',
  ChapterNote: 'Chapter Note',
  VerseNote: 'Verse Note',
  Notepad: 'Notepad',
  StudyHub: 'Study Hub',
  MultiTool: 'Multi-Tool Workspace',
  Verses: 'Verses',
  WordStudy: 'Word Study',
  Lexicons: 'Lexicons',
  Dictionaries: 'Dictionaries',
  Encyclopedias: 'Encyclopedia',
  Topics: 'Topics',
  Characters: 'Characters',
  Locations: 'Locations',
  Infographics: 'Infographics',
  Atlas: 'Atlas',
  Maps: 'Maps',
  Journey: 'Journey',
  Names: 'Names',
  Relationships: 'Relationships',
  Promises: 'Promises',
  BibleLists: 'Bible Lists',
  Parallels: 'Parallels',
  Harmony: 'Harmony',
  Chat: 'Chat',
  Agents: 'Agents',
}

export const toolIcon: Record<string, string> = {
  BookIndex: 'collections_bookmark',
  ChapterIndex: 'list_alt',
  Indexes: 'format_list_numbered',
  Analysis: 'analytics',
  Summary: 'summarize',
  Xrefs: 'link',
  Treasury: 'menu_book',
  Commentary: 'comment',
  Morphology: 'spellcheck',
  CompareChapter: 'compare',
  VerseComparison: 'difference',
  Timelines: 'timeline',
  Chronology: 'history',
  Audio: 'headphones',
  Podcast: 'podcasts',
  ReadingPlan: 'event_available',
  Books: 'book',
  BookNote: 'edit_note',
  ChapterNote: 'edit_note',
  VerseNote: 'edit_note',
  Notepad: 'note_alt',
  StudyHub: 'workspaces',
  MultiTool: 'dashboard',
  Verses: 'search',
  Harmony: 'view_column',
  Parallels: 'compare_arrows',
  Promises: 'verified',
  BibleLists: 'fact_check',
  Topics: 'topic',
  Relationships: 'hub',
  Characters: 'person',
  Names: 'badge',
  Infographics: 'auto_awesome_mosaic',
  Atlas: 'public',
  Maps: 'map',
  Journey: 'route',
  Locations: 'place',
  Dictionaries: 'import_contacts',
  Encyclopedias: 'school',
  WordStudy: 'insights',
  Lexicons: 'translate',
  Agents: 'smart_toy',
  Chat: 'chat',
}

export function favoriteToolTabTitle(id: string) {
  if (id === 'VerseComparison') return 'Verses'
  if (isNoteToolId(id)) return 'Notes'
  return id || 'Xrefs'
}

export function openQuickTool(store: any, id: string) {
  if (!id || id === 'Agents') {
    store.focusAgents()
    return
  }
  if (id === 'VerseComparison') {
    const bcv = store.currentBCV
    const versions = verseComparisonBibles({
      bibles: store.resources.bibles || [],
      mode: store.settings.verse_comparison_mode,
      custom: store.settings.verse_comparison_bibles || [],
      active: store.currentBible,
      primary: store.settings.primary_bible,
    })
    const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
    store.openInArea2('Verses', {
      b: bcv.b,
      c: bcv.c,
      v: bcv.v,
      query: versions.length ? `${versions.join(',')}:::${ref}` : ref,
      label: store.t('Verse Comparison'),
    }, false)
    return
  }
  if (isNoteToolId(id)) {
    const bcv = store.currentBCV
    store.focusNotes(noteTabPayload(id, bcv, store.bookName(bcv.b), store.t(toolLabel[id])))
    return
  }
  const query = isSearchTool(id) ? selectionForSearch() : ''
  store.openInArea2(id, query ? { query } : {}, false)
}
