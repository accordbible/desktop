<template>
  <div class="column full-height no-wrap">
    <!-- Top toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="query"
        dense
        outlined
        clearable
        class="col"
        style="min-width: 110px"
        :placeholder="store.t(isParallels ? 'Search parallels or reference (e.g. Ps 14)' : 'Search bible promises or reference')"
        enterkeyhint="search"
        @keydown.enter.prevent="loadList"
        @clear="loadList"
      />
      <q-btn color="primary" dense icon="search" :loading="searching" @click="loadList">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round :icon="showEntries ? 'menu_open' : 'menu'" @click="showEntries = !showEntries">
        <q-tooltip>{{ store.t(showEntries ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :disable="!hasContent" @click="copyVisible">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" :disable="!hasContent && !activeKey">
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item-label header>{{ store.t('Displayed verses') }}</q-item-label>
            <q-item clickable v-close-popup @click="exportAs('txt', false)"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('docx', false)"><q-item-section>DOCX</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('xlsx', false)"><q-item-section>XLSX</q-item-section></q-item>
            <template v-if="!isParallels">
              <q-separator />
              <q-item-label header>{{ store.t('All matches') }}</q-item-label>
              <q-item clickable v-close-popup @click="exportAs('txt', true)"><q-item-section>TXT</q-item-section></q-item>
              <q-item clickable v-close-popup @click="exportAs('docx', true)"><q-item-section>DOCX</q-item-section></q-item>
              <q-item clickable v-close-popup @click="exportAs('xlsx', true)"><q-item-section>XLSX</q-item-section></q-item>
            </template>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Category & filter strip -->
    <div class="row items-center q-gutter-xs q-px-xs q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
      <q-select
        v-model="categoryFilter"
        :options="categoryOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 170px; max-width: 260px"
      />
      <q-select
        v-if="isParallels"
        v-model="typeFilter"
        :options="typeOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 150px; max-width: 230px"
      />
      <q-btn-toggle
        v-if="!isParallels && verses.length"
        v-model="testamentFilter"
        dense
        no-caps
        flat
        toggle-color="primary"
        :options="[
          { label: store.t('All'), value: 'all' },
          { label: store.t('OT'), value: 'ot' },
          { label: store.t('NT'), value: 'nt' },
        ]"
      />
      <q-space />
      <span class="text-caption text-secondary q-pr-xs">{{ filteredItems.length }} {{ store.t('topics') }}</span>
    </div>

    <!-- Master-Detail -->
    <div class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showEntries }" style="min-height: 0">
      <div
        v-show="showEntries"
        class="column bm-entry-list"
        style="width: 290px; min-width: 210px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)"
      >
        <q-virtual-scroll class="col" :items="filteredItems" :virtual-scroll-item-size="52" v-slot="{ item }">
          <q-item
            clickable
            dense
            :active="item.id === activeKey"
            active-class="bg-primary text-white"
            @click="openItem(item)"
          >
            <q-item-section>
              <q-item-label lines="1">{{ item.topic }}</q-item-label>
              <q-item-label caption lines="1" :class="item.id === activeKey ? 'text-white' : ''">
                {{ item.category }}
                <template v-if="isParallels"> · {{ item.parallel_type }} ({{ item.stream_count }}×)</template>
                <template v-else> · {{ item.verse_count }} {{ store.t('verses') }}</template>
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </div>

      <div class="column col full-height no-wrap" style="min-width: 0">
        <!-- Detail header -->
        <div class="row items-center q-px-sm q-pt-sm q-gutter-sm">
          <div class="col min-w-0">
            <div class="text-subtitle1 text-weight-medium ellipsis">{{ topicTitle || store.t('Select an entry to view details.') }}</div>
            <div v-if="topicMeta" class="text-caption text-secondary ellipsis">{{ topicMeta }}</div>
          </div>
          <q-input
            v-if="verses.length"
            v-model="filter"
            dense
            outlined
            clearable
            class="col-4"
            style="min-width: 120px"
            :placeholder="store.t('Filter verses')"
          />
        </div>

        <!-- Controls bar -->
        <div v-if="verses.length" class="row items-center q-px-sm q-py-xs q-gutter-xs">
          <q-btn flat dense no-caps icon="bar_chart" :label="showChart ? store.t('Hide') : store.t('Distribution')" @click="showChart = !showChart" />
          <q-btn v-if="showChart && chartBars.length" flat dense round icon="image" @click="exportChart">
            <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
          </q-btn>
          <span class="text-caption text-secondary">
            {{ visible.length }}<template v-if="limited"> / {{ matchCount }}</template> {{ store.t('verses') }}
          </span>
          <q-btn v-if="bookFilter != null" flat dense no-caps icon="filter_alt_off" :label="store.t('Reset Filter')" @click="clearChartFilter" />
          <q-space />
          <q-toggle v-if="isParallels && streams.length > 1" v-model="diffMode" dense :label="store.t('Highlight Differences')" />
          <q-toggle v-if="isParallels && streams.length > 1" v-model="sideBySide" dense :label="store.t('Side by Side')" />
        </div>

        <!-- Distribution bar chart -->
        <div v-if="showChart && chartBars.length" class="q-px-md q-pb-sm" style="max-height: 180px; overflow: auto">
          <div v-for="bar in chartBars" :key="bar.key" class="row items-center no-wrap q-mb-xs cursor-pointer" @click="clickBar(bar)">
            <div class="text-caption bm-xref-label q-pr-sm">{{ bar.label }}</div>
            <div class="col bm-xref-track"><div class="bm-xref-fill" :style="{ width: bar.pct + '%' }" /></div>
            <div class="text-caption bm-xref-count q-pl-sm">{{ bar.count }}</div>
          </div>
        </div>

        <!-- Content area -->
        <q-scroll-area class="col q-pa-sm">
          <div v-if="loading" class="row justify-center q-pa-lg">
            <q-spinner color="primary" size="28px" />
          </div>

          <!-- PARALLELS: True Stream-Column View -->
          <div
            v-else-if="isParallels && filteredStreams.length"
            :class="sideBySide && filteredStreams.length > 1 ? `bm-parallel-cols cols-${Math.min(filteredStreams.length, 4)}` : 'column q-gutter-sm'"
          >
            <q-card v-for="(stream, sIdx) in filteredStreams" :key="stream.idx" flat bordered>
              <q-card-section class="q-py-xs bm-stream-header row items-center no-wrap">
                <div class="text-subtitle2 text-primary col ellipsis">{{ stream.label }}</div>
                <q-btn
                  v-if="diffMode && filteredStreams.length > 1"
                  flat
                  dense
                  no-caps
                  size="sm"
                  :color="diffBaseIdx === sIdx ? 'primary' : 'grey'"
                  :label="diffBaseIdx === sIdx ? store.t('Base') : store.t('Set Base')"
                  @click="diffBaseIdx = sIdx"
                />
                <q-btn
                  v-if="stream.verses.length"
                  flat
                  dense
                  round
                  size="sm"
                  icon="open_in_new"
                  @click="store.openInArea1(stream.verses[0].bible || store.currentBible, stream.verses[0].b, stream.verses[0].c, stream.verses[0].v)"
                >
                  <q-tooltip>{{ store.t('Open in Bible') }}</q-tooltip>
                </q-btn>
              </q-card-section>
              <q-separator />
              <q-card-section class="q-py-xs q-gutter-xs">
                <div v-for="v in stream.verses" :key="`${v.b}-${v.c}-${v.v}`" class="bm-parallel-verse">
                  <q-chip clickable dense size="sm" color="primary" text-color="white" class="q-mr-xs">
                    {{ v.ref }}
                    <q-menu>
                      <q-list dense style="min-width: 165px">
                        <q-item clickable v-close-popup @click="store.openInArea1(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, false)">
                          <q-item-section>{{ store.t('Open here') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, true)">
                          <q-item-section>{{ store.t('Open in new tab') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="compareVerse(v)">
                          <q-item-section>{{ store.t('Compare Translations') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="copyVerse(v)">
                          <q-item-section>{{ store.t('Copy') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="quoteVerse(v)">
                          <q-item-section>{{ store.t('Quote in Agents') }}</q-item-section>
                        </q-item>
                      </q-list>
                    </q-menu>
                  </q-chip>
                  <span class="bm-chapter" v-html="renderParallelVerse(v, sIdx)" />
                </div>
              </q-card-section>
            </q-card>
          </div>

          <!-- PROMISES: Devotional Verse Cards -->
          <div v-else-if="!isParallels && visible.length">
            <q-card v-for="v in visible" :key="`${v.b}-${v.c}-${v.v}`" flat bordered class="q-mb-sm">
              <q-card-section class="q-py-xs">
                <div class="row items-center">
                  <q-chip clickable dense color="primary" text-color="white" icon="menu_book">
                    {{ v.ref }}
                    <q-menu>
                      <q-list dense style="min-width: 165px">
                        <q-item clickable v-close-popup @click="store.openInArea1(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, false)">
                          <q-item-section>{{ store.t('Open here') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="store.openBibleInNextTab(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in next tab') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, true)">
                          <q-item-section>{{ store.t('Open in new tab') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="compareVerse(v)">
                          <q-item-section>{{ store.t('Compare Translations') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="copyVerse(v)">
                          <q-item-section>{{ store.t('Copy') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="quoteVerse(v)">
                          <q-item-section>{{ store.t('Quote in Agents') }}</q-item-section>
                        </q-item>
                      </q-list>
                    </q-menu>
                  </q-chip>
                  <q-space />
                  <q-btn flat dense round size="sm" icon="content_copy" @click="copyVerse(v)">
                    <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
                  </q-btn>
                  <q-btn flat dense round size="sm" icon="close" @click="removeVerse(v)">
                    <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
                  </q-btn>
                </div>
                <div class="q-mt-xs bm-chapter" v-html="v.content" />
              </q-card-section>
            </q-card>
          </div>

          <div v-else-if="!loading && !verses.length" class="text-grey text-center q-pa-lg">
            {{ store.t('Select an entry to view details.') }}
          </div>
          <div v-else-if="!loading" class="text-grey text-center q-pa-lg">
            {{ store.t('No verses match this filter.') }}
          </div>
        </q-scroll-area>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { downloadBarChart } from '../../utils/chartImage'
import { TabItem, useAppStore } from '../../stores/appStore'
import { renameBible, verseComparisonBibles } from '../../utils/bibleOptions'
import { containsFolded } from '../../utils/textFold'
import { wordDiff } from '../../utils/wordDiff'

interface Verse {
  ref: string
  content: string
  bible: string
  b: number
  c: number
  v: number
}

interface CollectionStream {
  idx: number
  label: string
  ref: string
  verses: Verse[]
}

interface ListItem {
  id: string
  category: string
  category_en: string
  topic: string
  topic_en: string
  parallel_type?: string
  stream_count?: number
  book_count?: number
  verse_count?: number
  refs?: string
  passages?: string
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const isParallels = computed(() => props.tab.title === 'Parallels')
const query = ref(props.tab.query && !/^(PAR|PR)\d+$/i.test(props.tab.query.trim()) ? props.tab.query : '')
const items = ref<ListItem[]>([])
const searching = ref(false)
const activeKey = ref('')
const topicTitle = ref('')
const topicMeta = ref('')
const verses = ref<Verse[]>([])
const streams = ref<CollectionStream[]>([])
const filter = ref('')
const loading = ref(false)
const showEntries = ref(true)
const showChart = ref(false)
const diffMode = ref(false)
const sideBySide = ref(true)
const diffBaseIdx = ref(0)
const limited = ref(false)
const categoryFilter = ref('')
const typeFilter = ref('')
const testamentFilter = ref<'all' | 'ot' | 'nt'>('all')
const bookFilter = ref<number | null>(null)
const chapterFilter = ref<number | null>(null)
const fullBookCounts = ref<Record<string, number>>({})
const fullChapterCounts = ref<Record<string, number>>({})

function collectionBible() {
  return renameBible(store.currentBible) || store.windowBible()
}

const categoryOptions = computed(() => {
  const seen = new Set<string>()
  const opts: { label: string; value: string }[] = [{ label: store.t('All Categories'), value: '' }]
  for (const it of items.value) {
    if (it.category && !seen.has(it.category)) {
      seen.add(it.category)
      opts.push({ label: it.category, value: it.category })
    }
  }
  return opts
})

const typeOptions = computed(() => {
  const seen = new Set<string>()
  const opts: { label: string; value: string }[] = [{ label: store.t('All Types'), value: '' }]
  for (const it of items.value) {
    if (it.parallel_type && !seen.has(it.parallel_type)) {
      seen.add(it.parallel_type)
      opts.push({ label: it.parallel_type, value: it.parallel_type })
    }
  }
  return opts
})

const filteredItems = computed(() => {
  return items.value.filter((it) => {
    if (categoryFilter.value && it.category !== categoryFilter.value) return false
    if (isParallels.value && typeFilter.value && it.parallel_type !== typeFilter.value) return false
    return true
  })
})

function plain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html
  return tmp.innerText
}

function matchesVerseFilter(v: Verse) {
  if (!isParallels.value) {
    if (testamentFilter.value === 'ot' && v.b > 39) return false
    if (testamentFilter.value === 'nt' && v.b <= 39) return false
  }
  if (bookFilter.value != null && v.b !== bookFilter.value) return false
  if (chapterFilter.value != null && v.c !== chapterFilter.value) return false
  const q = (filter.value || '').trim()
  if (!q) return true
  return containsFolded(v.ref, q) || containsFolded(plain(v.content), q)
}

const visible = computed(() => verses.value.filter(matchesVerseFilter))

const filteredStreams = computed(() => {
  return streams.value
    .map((s) => ({ ...s, verses: s.verses.filter(matchesVerseFilter) }))
    .filter((s) => s.verses.length > 0)
})

const hasContent = computed(() => (isParallels.value ? filteredStreams.value.length > 0 : visible.value.length > 0))

const baseStreamPlain = computed(() => {
  if (!filteredStreams.value.length) return ''
  const idx = Math.min(diffBaseIdx.value, filteredStreams.value.length - 1)
  return filteredStreams.value[idx].verses.map((v) => plain(v.content)).join(' ')
})

function renderParallelVerse(v: Verse, sIdx: number) {
  if (!diffMode.value || sIdx === diffBaseIdx.value || !baseStreamPlain.value) {
    return v.content
  }
  return wordDiff(baseStreamPlain.value, v.content, (w) => `<mark class="bm-diff">${w}</mark>`)
}

const matchCount = computed(() => Object.values(fullBookCounts.value).reduce((sum, n) => sum + (Number(n) || 0), 0))

const chartBars = computed(() => {
  const pairs: { key: string; label: string; count: number; book?: number; chapter?: number }[] = []
  if ((filter.value || '').trim() || testamentFilter.value !== 'all') {
    const rows = visible.value
    const books = new Set(rows.map((row) => row.b))
    if ((books.size <= 1 || chapterFilter.value != null) && rows.length) {
      const book = bookFilter.value ?? rows[0].b
      const counts = new Map<number, number>()
      for (const row of rows) {
        if (row.b !== book) continue
        if (chapterFilter.value != null && row.c !== chapterFilter.value) continue
        counts.set(row.c, (counts.get(row.c) || 0) + 1)
      }
      for (const [chapter, count] of [...counts.entries()].sort((a, b) => a[0] - b[0])) {
        pairs.push({ key: `c${chapter}`, label: `${store.bookName(book)} ${chapter}`, count, book, chapter })
      }
    } else {
      const counts = new Map<number, number>()
      for (const row of rows) counts.set(row.b, (counts.get(row.b) || 0) + 1)
      for (const [book, count] of [...counts.entries()].sort((a, b) => a[0] - b[0])) {
        pairs.push({ key: `b${book}`, label: store.bookName(book), count, book })
      }
    }
  } else {
    const activeBooks = Object.entries(fullBookCounts.value)
      .filter(([, count]) => Number(count) > 0)
      .map(([b]) => Number(b))
    if (bookFilter.value != null || activeBooks.length === 1) {
      const book = bookFilter.value ?? activeBooks[0]
      for (const [key, count] of Object.entries(fullChapterCounts.value)) {
        const [bStr, cStr] = key.split('.')
        if (Number(bStr) !== book || !count) continue
        const chapter = Number(cStr)
        if (chapterFilter.value != null && chapter !== chapterFilter.value) continue
        pairs.push({ key: `c${chapter}`, label: `${store.bookName(book)} ${chapter}`, count: Number(count), book, chapter })
      }
      pairs.sort((a, b) => (a.chapter || 0) - (b.chapter || 0))
    } else {
      for (const [bookStr, count] of Object.entries(fullBookCounts.value)) {
        if (!count) continue
        const book = Number(bookStr)
        pairs.push({ key: `b${book}`, label: store.bookName(book), count: Number(count), book })
      }
      pairs.sort((a, b) => (a.book || 0) - (b.book || 0))
    }
  }
  const top = Math.max(1, ...pairs.map((p) => p.count))
  return pairs.map((p) => ({ ...p, pct: Math.max(4, Math.round((p.count / top) * 100)) }))
})

function clickBar(bar: { book?: number; chapter?: number }) {
  if (bar.chapter != null) {
    chapterFilter.value = chapterFilter.value === bar.chapter ? null : bar.chapter
    if (bar.book != null) bookFilter.value = bar.book
  } else if (bar.book != null) {
    bookFilter.value = bar.book
    chapterFilter.value = null
  }
}

function clearChartFilter() {
  bookFilter.value = null
  chapterFilter.value = null
}

async function loadList() {
  searching.value = true
  try {
    const q = (query.value || '').trim()
    const res = await callGo<ListItem[]>(isParallels.value ? 'ListParallels' : 'ListPromises', q)
    items.value = res || []
  } finally {
    searching.value = false
  }
}

async function loadDetail(id: string) {
  if (!id) return
  activeKey.value = id
  loading.value = true
  diffBaseIdx.value = 0
  bookFilter.value = null
  chapterFilter.value = null
  try {
    if (isParallels.value) {
      const res = await callGo<{
        item: ListItem
        streams: CollectionStream[]
        verses: Verse[]
        book_counts: Record<string, number>
        chapter_counts: Record<string, number>
      } | null>('GetParallelDetail', id, collectionBible())
      if (res) {
        topicTitle.value = res.item.topic
        topicMeta.value = `${res.item.category} · ${res.item.parallel_type} · ${res.item.refs || ''}`
        streams.value = res.streams || []
        verses.value = res.verses || []
        fullBookCounts.value = res.book_counts || {}
        fullChapterCounts.value = res.chapter_counts || {}
        limited.value = false
      }
    } else {
      const res = await callGo<{
        item: ListItem
        verses: Verse[]
        book_counts: Record<string, number>
        chapter_counts: Record<string, number>
        limit_reached: boolean
      } | null>('GetPromiseDetail', id, collectionBible(), false)
      if (res) {
        topicTitle.value = res.item.topic
        topicMeta.value = `${res.item.category} · ${res.item.verse_count || res.verses.length} ${store.t('verses')}`
        streams.value = []
        verses.value = res.verses || []
        fullBookCounts.value = res.book_counts || {}
        fullChapterCounts.value = res.chapter_counts || {}
        limited.value = !!res.limit_reached
      }
    }
  } finally {
    loading.value = false
  }
}

function openItem(item: ListItem) {
  if (window.innerWidth < 720) showEntries.value = false
  void loadDetail(item.id)
}

function removeVerse(v: Verse) {
  verses.value = verses.value.filter((x) => !(x.b === v.b && x.c === v.c && x.v === v.v))
}

function openHere(v: Verse, newTab: boolean) {
  const bible = v.bible || store.currentBible
  store.openInArea2('Bible', { bible, b: v.b, c: v.c, v: v.v, label: `${bible} ${store.bookName(v.b)} ${v.c}` }, newTab || props.tab.id.includes('__'))
}

async function fetchVersePlain(v: Verse) {
  const bible = v.bible || store.currentBible
  try {
    const text = await callGo<string>('GetBibleVersePlain', bible, v.b, v.c, v.v)
    if (text && text.trim()) return text.trim()
  } catch {}
  return plain(v.content)
}

async function copyVerse(v: Verse) {
  const body = await fetchVersePlain(v)
  await navigator.clipboard.writeText(`[${v.ref}] ${body}`)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function quoteVerse(v: Verse) {
  const bible = v.bible || store.currentBible
  const body = await fetchVersePlain(v)
  store.focusAgents({
    quotes: [{ label: `${bible} ${v.ref}`, text: `[${bible} ${v.ref}] ${body}` }],
  })
}

function compareVerse(v: Verse) {
  const versions = verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: v.bible || store.currentBible,
    primary: store.settings.primary_bible,
  })
  store.openInArea2('Verses', {
    bible: versions[0] || v.bible || store.currentBible,
    b: v.b, c: v.c, v: v.v,
    query: versions.length ? `${versions.join(',')}:::${v.ref}` : v.ref,
    label: `${store.t('Compare Translations')} ${v.ref}`,
  }, true)
}

async function copyVisible() {
  if (isParallels.value) {
    if (!filteredStreams.value.length) return
    const blocks: string[] = [`# ${topicTitle.value}`]
    for (const s of filteredStreams.value) {
      const lines = await Promise.all(s.verses.map(async (v) => `[${v.ref}] ${await fetchVersePlain(v)}`))
      blocks.push(`\n## ${s.label}\n` + lines.join('\n'))
    }
    await navigator.clipboard.writeText(blocks.join('\n'))
  } else {
    const rows = visible.value
    if (!rows.length) return
    const parts = await Promise.all(rows.map(async (v) => `${v.ref}\n${await fetchVersePlain(v)}`))
    const body = `# ${topicTitle.value}\n\n` + parts.join('\n\n')
    await navigator.clipboard.writeText(body)
  }
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportChart() {
  const saved = await downloadBarChart({
    title: `${topicTitle.value} (${chartBars.value.reduce((sum, bar) => sum + bar.count, 0)})`,
    bars: chartBars.value.map((bar) => ({ label: bar.label, count: bar.count })),
    filename: `${props.tab.title}_${(activeKey.value || 'topic').replace(/[^\w\-]+/g, '_')}`,
    dark: !!store.settings.dark_mode,
  })
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx', all: boolean) {
  let rows = visible.value
  if (all && !isParallels.value && activeKey.value) {
    const res = await callGo<{ verses: Verse[] } | null>('GetPromiseDetail', activeKey.value, collectionBible(), true)
    rows = res?.verses || rows
  }
  if (!rows.length) return
  const name = `${props.tab.title}_${(activeKey.value || 'verses').replace(/[^\w\-]+/g, '_')}`
  let saved = ''
  if (fmt === 'xlsx') {
    const sheet: string[][] = [['Reference', 'Verse']]
    for (const v of rows) {
      sheet.push([v.ref, await fetchVersePlain(v)])
    }
    saved = await callGo<string>('ExportXLSX', name, sheet)
  } else {
    const parts = await Promise.all(rows.map(async (v) => `${v.ref}\n${await fetchVersePlain(v)}`))
    const text = `# ${topicTitle.value}\n\n` + parts.join('\n\n')
    saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, text)
  }
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(() => store.currentBible, () => {
  if (activeKey.value) void loadDetail(activeKey.value)
})

watch(() => store.settings.ui_language, async () => {
  await loadList()
  if (activeKey.value) void loadDetail(activeKey.value)
})

watch(() => props.tab.query, async (q) => {
  const trimmed = (q || '').trim()
  if (!trimmed) return
  if (/^(PAR|PR)\d+$/i.test(trimmed)) {
    await loadDetail(trimmed.toUpperCase())
    return
  }
  query.value = trimmed
  await loadList()
  if (filteredItems.value.length) await loadDetail(filteredItems.value[0].id)
})

onMounted(async () => {
  if (window.innerWidth < 720) showEntries.value = false
  await loadList()
  const q = (props.tab.query || '').trim()
  if (/^(PAR|PR)\d+$/i.test(q)) {
    await loadDetail(q.toUpperCase())
  } else if (filteredItems.value.length) {
    await loadDetail(filteredItems.value[0].id)
  }
})
</script>

<style scoped>
.bm-xref-label { width: 110px; flex-shrink: 0; text-align: right; }
.bm-xref-track { height: 14px; background: rgba(128,128,128,0.16); border-radius: 3px; overflow: hidden; }
.bm-xref-fill { height: 100%; background: var(--q-primary); border-radius: 3px; }
.bm-xref-count { width: 34px; flex-shrink: 0; }
.bm-parallel-cols {
  display: grid;
  gap: 8px;
  align-items: start;
}
.bm-parallel-cols.cols-2 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.bm-parallel-cols.cols-3 { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.bm-parallel-cols.cols-4 { grid-template-columns: repeat(4, minmax(0, 1fr)); }
@media (max-width: 900px) {
  .bm-parallel-cols.cols-3,
  .bm-parallel-cols.cols-4 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 640px) {
  .bm-parallel-cols.cols-2,
  .bm-parallel-cols.cols-3,
  .bm-parallel-cols.cols-4 { grid-template-columns: 1fr; }
}
.bm-stream-header {
  background: rgba(128, 128, 128, 0.06);
}
.bm-parallel-verse {
  line-height: 1.55;
}
.bm-chapter :deep(.bm-diff) {
  background: rgba(255, 213, 79, 0.45);
  color: inherit;
  border-radius: 2px;
  padding: 0 2px;
}
</style>
