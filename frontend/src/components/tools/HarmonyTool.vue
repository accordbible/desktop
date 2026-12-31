<template>
  <div class="column full-height no-wrap">
    <!-- Top toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn-toggle
        v-model="corpus"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('Gospels'), value: 'gospel' },
          { label: store.t('Old Testament'), value: 'ot' },
        ]"
      />
      <q-btn-toggle
        v-model="viewMode"
        dense
        no-caps
        toggle-color="secondary"
        :options="[
          { label: store.t('Pericope'), value: 'pericope' },
          { label: store.t('Matrix'), value: 'matrix' },
        ]"
      />
      <q-input
        v-model="query"
        dense
        outlined
        clearable
        class="col"
        style="min-width: 110px"
        :placeholder="store.t('Search harmony or reference (e.g. Matt 3:13)')"
        enterkeyhint="search"
        @keydown.enter.prevent="loadList"
        @clear="loadList"
      />
      <q-btn color="primary" dense icon="search" :loading="loadingList" @click="loadList">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn
        v-if="viewMode === 'pericope'"
        flat
        dense
        round
        :icon="showSidebar ? 'menu_open' : 'menu'"
        @click="showSidebar = !showSidebar"
      >
        <q-tooltip>{{ store.t(showSidebar ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-btn
        v-if="viewMode === 'pericope'"
        flat
        dense
        round
        icon="content_copy"
        :disable="!detail || !detail.streams.length"
        @click="copyPericope"
      >
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn
        v-if="viewMode === 'pericope'"
        flat
        dense
        round
        icon="download"
        :disable="!detail || !detail.streams.length"
      >
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportPericope('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportPericope('docx')"><q-item-section>DOCX</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportPericope('xlsx')"><q-item-section>XLSX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Filter bar -->
    <div class="row items-center q-gutter-xs q-px-xs q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
      <q-select
        v-model="eraFilter"
        :options="eraOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 170px; max-width: 260px"
      />
      <q-btn-toggle
        v-model="scopeFilter"
        dense
        no-caps
        flat
        toggle-color="primary"
        :options="[
          { label: store.t('All'), value: 'all' },
          { label: store.t('Parallels'), value: 'parallel' },
          { label: store.t('Unique'), value: 'unique' },
        ]"
      />
      <div class="row items-center q-gutter-xs">
        <q-chip
          v-for="src in sourceOptions"
          :key="src.key"
          clickable
          dense
          :outline="sourceFilter !== src.key"
          :color="sourceFilter === src.key ? 'primary' : 'grey-7'"
          :text-color="sourceFilter === src.key ? 'white' : undefined"
          @click="sourceFilter = sourceFilter === src.key ? '' : src.key"
        >
          {{ src.label }}
        </q-chip>
      </div>
      <q-space />
      <span class="text-caption text-secondary q-pr-xs">{{ filteredItems.length }} {{ store.t('entries') }}</span>
    </div>

    <!-- MATRIX VIEW: Compact Chronological Synopsis Table -->
    <div v-if="viewMode === 'matrix'" class="col column no-wrap" style="min-height: 0">
      <q-scroll-area class="col">
        <table class="bm-harmony-matrix full-width">
          <thead>
            <tr>
              <th style="width: 48px">#</th>
              <th>{{ store.t('Pericope') }}</th>
              <template v-if="corpus === 'gospel'">
                <th style="width: 14%">{{ store.t('Matthew') }}</th>
                <th style="width: 14%">{{ store.t('Mark') }}</th>
                <th style="width: 14%">{{ store.t('Luke') }}</th>
                <th style="width: 14%">{{ store.t('John') }}</th>
              </template>
              <template v-else>
                <th style="width: 18%">{{ store.t('Samuel–Kings') }}</th>
                <th style="width: 18%">{{ store.t('Chronicles') }}</th>
                <th style="width: 18%">{{ store.t('Other Passages') }}</th>
              </template>
            </tr>
          </thead>
          <tbody>
            <template v-for="(item, idx) in filteredItems" :key="item.id">
              <tr v-if="idx === 0 || filteredItems[idx - 1].era !== item.era" class="bm-matrix-era-row">
                <td :colspan="corpus === 'gospel' ? 6 : 5">{{ item.era }}</td>
              </tr>
              <tr
                class="bm-matrix-row cursor-pointer"
                :class="{ 'bm-matrix-active': item.id === activeId }"
                @click="openFromMatrix(item)"
              >
                <td class="text-caption text-secondary text-center">{{ item.order }}</td>
                <td>
                  <div class="text-weight-medium">{{ item.topic }}</div>
                  <div class="text-caption text-secondary">
                    {{ item.parallel_type }}
                    <span v-if="corpus === 'gospel' && item.extra" class="q-ml-xs text-primary">· {{ item.extra }}</span>
                  </div>
                </td>
                <template v-if="corpus === 'gospel'">
                  <td class="bm-matrix-ref">{{ item.col1 || '—' }}</td>
                  <td class="bm-matrix-ref">{{ item.col2 || '—' }}</td>
                  <td class="bm-matrix-ref">{{ item.col3 || '—' }}</td>
                  <td class="bm-matrix-ref">{{ item.col4 || '—' }}</td>
                </template>
                <template v-else>
                  <td class="bm-matrix-ref">{{ item.col1 || '—' }}</td>
                  <td class="bm-matrix-ref">{{ item.col2 || '—' }}</td>
                  <td class="bm-matrix-ref">{{ item.col3 || '—' }}</td>
                </template>
              </tr>
            </template>
          </tbody>
        </table>
        <div v-if="!loadingList && !filteredItems.length" class="text-grey text-center q-pa-lg">
          {{ store.t('No entries match this filter.') }}
        </div>
      </q-scroll-area>
    </div>

    <!-- PERICOPE VIEW: Master-Detail + True Synoptic Columns -->
    <div v-else class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showSidebar }" style="min-height: 0">
      <div
        v-show="showSidebar"
        class="column bm-entry-list"
        style="width: 290px; min-width: 210px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)"
      >
        <q-virtual-scroll class="col" :items="filteredItems" :virtual-scroll-item-size="52" v-slot="{ item }">
          <q-item
            clickable
            dense
            :active="item.id === activeId"
            active-class="bg-primary text-white"
            @click="selectItem(item)"
          >
            <q-item-section>
              <q-item-label lines="1">
                <span class="text-caption q-mr-xs" :class="item.id === activeId ? 'text-white' : 'text-secondary'">#{{ item.order }}</span>
                {{ item.topic }}
              </q-item-label>
              <q-item-label caption lines="1" :class="item.id === activeId ? 'text-white' : ''">
                {{ item.era }} · {{ item.parallel_type }}
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </div>

      <div class="column col full-height no-wrap" style="min-width: 0">
        <!-- Pericope header -->
        <div v-if="detail" class="q-px-sm q-pt-sm q-pb-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
          <div class="row items-center q-gutter-xs no-wrap">
            <q-btn flat dense round size="sm" icon="chevron_left" :disable="activeIndex <= 0" @click="stepItem(-1)">
              <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
            </q-btn>
            <q-btn flat dense round size="sm" icon="chevron_right" :disable="activeIndex < 0 || activeIndex >= filteredItems.length - 1" @click="stepItem(1)">
              <q-tooltip>{{ store.t('Next') }}</q-tooltip>
            </q-btn>
            <div class="text-subtitle1 text-weight-medium col ellipsis">
              <span class="text-secondary q-mr-xs">#{{ detail.item.order }}</span>{{ detail.item.topic }}
            </div>
          </div>
          <div class="row items-center q-gutter-xs q-mt-xs">
            <q-chip dense outline color="primary" size="sm">{{ detail.item.era }}</q-chip>
            <q-chip dense outline color="secondary" size="sm">{{ detail.item.parallel_type }}</q-chip>
            <q-chip v-if="detail.item.extra" dense color="accent" text-color="white" size="sm">{{ detail.item.extra }}</q-chip>
            <q-space />
            <q-toggle v-if="detail.streams.length > 1" v-model="diffMode" dense :label="store.t('Highlight Differences')" />
            <q-toggle v-if="detail.streams.length > 1" v-model="sideBySide" dense :label="store.t('Side by Side')" />
          </div>
        </div>

        <q-scroll-area class="col q-pa-sm">
          <div v-if="loadingDetail" class="row justify-center q-pa-lg">
            <q-spinner color="primary" size="28px" />
          </div>
          <div
            v-else-if="detail && detail.streams.length"
            :class="sideBySide && detail.streams.length > 1 ? `bm-harmony-cols cols-${Math.min(detail.streams.length, 4)}` : 'column q-gutter-sm'"
          >
            <q-card v-for="(stream, sIdx) in detail.streams" :key="stream.idx" flat bordered class="bm-stream-card">
              <q-card-section class="q-py-xs bm-stream-header row items-center no-wrap">
                <div class="col min-w-0">
                  <div class="text-subtitle2 text-primary ellipsis">{{ stream.label }}</div>
                  <div class="text-caption text-secondary ellipsis">{{ stream.ref }}</div>
                </div>
                <q-btn
                  v-if="diffMode && detail.streams.length > 1"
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
                  @click="openStreamInBible(stream)"
                >
                  <q-tooltip>{{ store.t('Open in Bible') }}</q-tooltip>
                </q-btn>
              </q-card-section>
              <q-separator />
              <q-card-section class="q-py-xs q-gutter-xs">
                <div v-for="v in stream.verses" :key="`${v.b}-${v.c}-${v.v}`" class="bm-harmony-verse">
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
                        <q-item clickable v-close-popup @click="askChatVerse(v)">
                          <q-item-section>{{ store.t('Ask Chat') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="quoteVerse(v)">
                          <q-item-section>{{ store.t('Quote in Agents') }}</q-item-section>
                        </q-item>
                      </q-list>
                    </q-menu>
                  </q-chip>
                  <span class="bm-chapter" v-html="renderStreamVerse(v, sIdx)" />
                </div>
                <div v-if="!stream.verses.length" class="text-caption text-grey q-pa-xs">
                  {{ store.t('No verses in active Bible.') }}
                </div>
              </q-card-section>
            </q-card>
          </div>
          <div v-else class="text-grey text-center q-pa-lg">
            {{ store.t('Select an entry to view details.') }}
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
import { TabItem, useAppStore } from '../../stores/appStore'
import { renameBible, verseComparisonBibles } from '../../utils/bibleOptions'
import { wordDiff } from '../../utils/wordDiff'

interface HarmonyItem {
  id: string
  corpus: 'gospel' | 'ot'
  order: number
  era: string
  era_en: string
  parallel_type: string
  parallel_type_en: string
  topic: string
  topic_en: string
  is_unique: boolean
  stream_count: number
  col1: string
  col2: string
  col3: string
  col4: string
  extra: string
  refs: string
}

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

interface HarmonyDetail {
  item: HarmonyItem
  streams: CollectionStream[]
  verses: Verse[]
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

function inferInitialCorpus(): 'gospel' | 'ot' {
  const q = (props.tab.query || '').trim().toUpperCase()
  if (q.startsWith('OTH')) return 'ot'
  if (q.startsWith('GH')) return 'gospel'
  const b = props.tab.b || store.currentBCV.b
  if (b >= 1 && b <= 39) return 'ot'
  return 'gospel'
}

const corpus = ref<'gospel' | 'ot'>(inferInitialCorpus())
const viewMode = ref<'pericope' | 'matrix'>(props.tab.query ? 'pericope' : 'matrix')
const query = ref(props.tab.query && !/^(GH|OTH)\d+$/i.test(props.tab.query.trim()) ? props.tab.query : '')
const items = ref<HarmonyItem[]>([])
const loadingList = ref(false)
const activeId = ref('')
const detail = ref<HarmonyDetail | null>(null)
const loadingDetail = ref(false)
const showSidebar = ref(true)
const eraFilter = ref('')
const scopeFilter = ref<'all' | 'parallel' | 'unique'>('all')
const sourceFilter = ref('')
const sideBySide = ref(true)
const diffMode = ref(false)
const diffBaseIdx = ref(0)

function harmonyBible() {
  return renameBible(store.currentBible) || store.windowBible()
}

const eraOptions = computed(() => {
  const seen = new Set<string>()
  const opts: { label: string; value: string }[] = [{ label: store.t('All Eras'), value: '' }]
  for (const it of items.value) {
    if (it.era && !seen.has(it.era)) {
      seen.add(it.era)
      opts.push({ label: it.era, value: it.era })
    }
  }
  return opts
})

const sourceOptions = computed(() => {
  if (corpus.value === 'gospel') {
    return [
      { key: 'col1', label: store.t('Matthew') },
      { key: 'col2', label: store.t('Mark') },
      { key: 'col3', label: store.t('Luke') },
      { key: 'col4', label: store.t('John') },
    ]
  }
  return [
    { key: 'col1', label: store.t('Samuel–Kings') },
    { key: 'col2', label: store.t('Chronicles') },
    { key: 'col3', label: store.t('Other') },
  ]
})

const filteredItems = computed(() => {
  return items.value.filter((it) => {
    if (eraFilter.value && it.era !== eraFilter.value) return false
    if (scopeFilter.value === 'parallel' && it.is_unique) return false
    if (scopeFilter.value === 'unique' && !it.is_unique) return false
    if (sourceFilter.value) {
      const val = (it as any)[sourceFilter.value]
      if (!val) return false
    }
    return true
  })
})

const activeIndex = computed(() => filteredItems.value.findIndex((it) => it.id === activeId.value))

const baseStreamPlain = computed(() => {
  if (!detail.value || !detail.value.streams.length) return ''
  const idx = Math.min(diffBaseIdx.value, detail.value.streams.length - 1)
  return detail.value.streams[idx].verses.map((v) => plain(v.content)).join(' ')
})

function plain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html
  return tmp.innerText
}

function renderStreamVerse(v: Verse, sIdx: number) {
  if (!diffMode.value || sIdx === diffBaseIdx.value || !baseStreamPlain.value) {
    return v.content
  }
  return wordDiff(baseStreamPlain.value, v.content, (w) => `<mark class="bm-diff">${w}</mark>`)
}

async function loadList() {
  loadingList.value = true
  try {
    const res = await callGo<HarmonyItem[]>('ListHarmony', corpus.value, (query.value || '').trim())
    items.value = res || []
  } finally {
    loadingList.value = false
  }
}

async function loadDetail(id: string) {
  if (!id) return
  activeId.value = id
  diffBaseIdx.value = 0
  loadingDetail.value = true
  try {
    detail.value = await callGo<HarmonyDetail | null>('GetHarmonyDetail', id, harmonyBible())
  } finally {
    loadingDetail.value = false
  }
}

function selectItem(item: HarmonyItem) {
  if (window.innerWidth < 720) showSidebar.value = false
  void loadDetail(item.id)
}

function openFromMatrix(item: HarmonyItem) {
  viewMode.value = 'pericope'
  if (window.innerWidth < 720) showSidebar.value = false
  void loadDetail(item.id)
}

function stepItem(delta: number) {
  const next = filteredItems.value[activeIndex.value + delta]
  if (next) void loadDetail(next.id)
}

function openStreamInBible(stream: CollectionStream) {
  const first = stream.verses[0]
  if (!first) return
  store.openInArea1(first.bible || store.currentBible, first.b, first.c, first.v)
}

function openHere(v: Verse, newTab: boolean) {
  const bible = v.bible || store.currentBible
  store.openInArea2('Bible', { bible, b: v.b, c: v.c, v: v.v, label: `${bible} ${store.bookName(v.b)} ${v.c}` }, newTab || props.tab.id.includes('__'))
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

async function askChatVerse(v: Verse) {
  const bible = v.bible || store.currentBible
  const body = await fetchVersePlain(v)
  store.focusChat({
    quotes: [{ label: `${bible} ${v.ref}`, text: `[${bible} ${v.ref}] ${body}` }],
  })
}

async function quoteVerse(v: Verse) {
  const bible = v.bible || store.currentBible
  const body = await fetchVersePlain(v)
  store.focusAgents({
    quotes: [{ label: `${bible} ${v.ref}`, text: `[${bible} ${v.ref}] ${body}` }],
  })
}

async function formatPericopePlain() {
  if (!detail.value) return ''
  const it = detail.value.item
  const blocks: string[] = [`# #${it.order} ${it.topic}`, `${it.era} · ${it.parallel_type}`]
  for (const s of detail.value.streams) {
    const lines = await Promise.all(s.verses.map(async (v) => `[${v.ref}] ${await fetchVersePlain(v)}`))
    blocks.push(`\n## ${s.label} (${s.ref})\n` + lines.join('\n'))
  }
  return blocks.join('\n')
}

async function copyPericope() {
  const text = await formatPericopePlain()
  if (!text) return
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportPericope(fmt: 'txt' | 'docx' | 'xlsx') {
  if (!detail.value) return
  const name = `Harmony_${detail.value.item.id}`
  let saved = ''
  if (fmt === 'xlsx') {
    const rows: string[][] = [['Stream', 'Reference', 'Verse']]
    for (const s of detail.value.streams) {
      for (const v of s.verses) {
        rows.push([s.label, v.ref, await fetchVersePlain(v)])
      }
    }
    saved = await callGo<string>('ExportXLSX', name, rows)
  } else {
    const text = await formatPericopePlain()
    saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, text)
  }
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function syncWithBCV(b: number, c: number, v: number) {
  if (!b || !c) return
  try {
    const res = await callGo<Record<string, { id: string; corpus?: string }[]>>('GetVerseCollectionsV2', b, c, v || 0)
    const hits = res?.harmony || []
    if (!hits.length) return
    const first = hits[0]
    if (first.corpus === 'gospel' || first.corpus === 'ot') {
      if (corpus.value !== first.corpus) {
        corpus.value = first.corpus
        await loadList()
      }
    }
    viewMode.value = 'pericope'
    await loadDetail(first.id)
  } catch {}
}

watch(corpus, async () => {
  eraFilter.value = ''
  sourceFilter.value = ''
  await loadList()
  if (viewMode.value === 'pericope' && filteredItems.value.length && !filteredItems.value.some((it) => it.id === activeId.value)) {
    void loadDetail(filteredItems.value[0].id)
  }
})

watch(() => store.currentBible, () => {
  if (activeId.value) void loadDetail(activeId.value)
})

watch(() => store.settings.ui_language, async () => {
  await loadList()
  if (activeId.value) void loadDetail(activeId.value)
})

watch(() => props.tab.query, async (q) => {
  const trimmed = (q || '').trim()
  if (!trimmed) return
  if (/^(GH|OTH)\d+$/i.test(trimmed)) {
    const nextCorpus = trimmed.toUpperCase().startsWith('OTH') ? 'ot' : 'gospel'
    if (corpus.value !== nextCorpus) corpus.value = nextCorpus
    viewMode.value = 'pericope'
    await loadList()
    await loadDetail(trimmed.toUpperCase())
    return
  }
  query.value = trimmed
  await loadList()
  if (filteredItems.value.length) {
    viewMode.value = 'pericope'
    await loadDetail(filteredItems.value[0].id)
  }
})

watch(
  () => `${store.currentBCV.b}.${store.currentBCV.c}.${store.currentBCV.v}`,
  () => {
    if (!store.syncScrollEnabled) return
    void syncWithBCV(store.currentBCV.b, store.currentBCV.c, store.currentBCV.v)
  }
)

onMounted(async () => {
  if (window.innerWidth < 720) showSidebar.value = false
  await loadList()
  const q = (props.tab.query || '').trim()
  if (/^(GH|OTH)\d+$/i.test(q)) {
    viewMode.value = 'pericope'
    await loadDetail(q.toUpperCase())
  } else if (q && filteredItems.value.length) {
    viewMode.value = 'pericope'
    await loadDetail(filteredItems.value[0].id)
  } else if (store.syncScrollEnabled && store.currentBCV.b > 0) {
    await syncWithBCV(store.currentBCV.b, store.currentBCV.c, store.currentBCV.v)
  } else if (filteredItems.value.length && viewMode.value === 'pericope') {
    await loadDetail(filteredItems.value[0].id)
  }
})
</script>

<style scoped>
.bm-harmony-matrix {
  border-collapse: collapse;
  font-size: 0.88rem;
}
.bm-harmony-matrix th {
  position: sticky;
  top: 0;
  z-index: 2;
  text-align: left;
  padding: 6px 8px;
  background: var(--q-dark-page, #f5f5f5);
  border-bottom: 2px solid rgba(128, 128, 128, 0.3);
}
.body--light .bm-harmony-matrix th {
  background: #f5f5f5;
}
.body--dark .bm-harmony-matrix th {
  background: #1e1e1e;
}
.bm-harmony-matrix td {
  padding: 6px 8px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.16);
  vertical-align: top;
}
.bm-matrix-era-row td {
  font-weight: 700;
  font-size: 0.82rem;
  letter-spacing: 0.02em;
  background: rgba(128, 128, 128, 0.1);
  color: var(--q-primary);
}
.bm-matrix-row:hover {
  background: rgba(128, 128, 128, 0.08);
}
.bm-matrix-active {
  background: rgba(25, 118, 210, 0.14);
}
.bm-matrix-ref {
  font-size: 0.82rem;
  white-space: nowrap;
}
.bm-harmony-cols {
  display: grid;
  gap: 8px;
  align-items: start;
}
.bm-harmony-cols.cols-2 {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}
.bm-harmony-cols.cols-3 {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}
.bm-harmony-cols.cols-4 {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}
@media (max-width: 900px) {
  .bm-harmony-cols.cols-3,
  .bm-harmony-cols.cols-4 {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 640px) {
  .bm-harmony-cols.cols-2,
  .bm-harmony-cols.cols-3,
  .bm-harmony-cols.cols-4 {
    grid-template-columns: 1fr;
  }
}
.bm-stream-header {
  background: rgba(128, 128, 128, 0.06);
}
.bm-harmony-verse {
  line-height: 1.55;
}
.bm-chapter :deep(.bm-diff) {
  background: rgba(255, 213, 79, 0.45);
  color: inherit;
  border-radius: 2px;
  padding: 0 2px;
}
</style>
