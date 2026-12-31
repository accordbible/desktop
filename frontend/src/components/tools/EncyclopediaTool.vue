<template>
  <div class="column full-height no-wrap">
    <!-- Top toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn-toggle
        v-model="mode"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('Browse'), value: 'browse' },
          { label: store.t('Passage'), value: 'passage' },
        ]"
      />
      <q-input
        v-model="query"
        dense
        outlined
        clearable
        class="col"
        style="min-width: 110px"
        :placeholder="store.t('Search encyclopedia, person, place, or reference')"
        enterkeyhint="search"
        @keydown.enter.prevent="runSearch"
        @clear="runSearch"
      />
      <q-btn color="primary" dense icon="search" :loading="searching" @click="runSearch">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn-toggle
        v-model="articleLang"
        dense
        no-caps
        flat
        toggle-color="primary"
        :options="[
          { label: 'EN', value: 'en' },
          { label: '繁', value: 'tc' },
          { label: '简', value: 'sc' },
        ]"
      />
      <q-btn flat dense round size="sm" icon="arrow_back" :disable="historyIdx <= 0" @click="goHistory(-1)">
        <q-tooltip>{{ store.t('Back') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round size="sm" icon="arrow_forward" :disable="historyIdx < 0 || historyIdx >= history.length - 1" @click="goHistory(1)">
        <q-tooltip>{{ store.t('Forward') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round :icon="showSidebar ? 'menu_open' : 'menu'" @click="showSidebar = !showSidebar">
        <q-tooltip>{{ store.t(showSidebar ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :disable="!article" @click="copyArticle">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" :disable="!article">
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportArticle('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportArticle('docx')"><q-item-section>DOCX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Filter bar -->
    <div class="row items-center q-gutter-xs q-px-xs q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
      <q-select
        v-model="categoryFilter"
        :options="categoryOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 175px; max-width: 260px"
      />
      <q-toggle v-model="flagshipOnly" dense :label="store.t('Flagship')" />
      <q-space />
      <span v-if="mode === 'passage'" class="text-caption text-primary q-pr-xs">
        {{ store.bookName(store.currentBCV.b, true) }} {{ store.currentBCV.c }}
      </span>
      <span class="text-caption text-secondary q-pr-xs">{{ entries.length }} {{ store.t('entries') }}</span>
    </div>

    <!-- Master-Detail -->
    <div class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showSidebar }" style="min-height: 0">
      <!-- Entry list -->
      <div
        v-show="showSidebar"
        class="column bm-entry-list"
        style="width: 280px; min-width: 205px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)"
      >
        <q-virtual-scroll class="col" :items="entries" :virtual-scroll-item-size="54" v-slot="{ item }">
          <q-item
            clickable
            dense
            :active="article?.entry.id === item.id"
            active-class="bg-primary text-white"
            @click="selectEntry(item)"
          >
            <q-item-section>
              <q-item-label lines="1">
                <q-icon
                  v-if="item.tier === 1"
                  name="star"
                  size="13px"
                  :color="article?.entry.id === item.id ? 'amber-3' : 'amber'"
                  class="q-mr-xs"
                />
                {{ item.headword }}
              </q-item-label>
              <q-item-label caption lines="1" :class="article?.entry.id === item.id ? 'text-white' : ''">
                {{ item.category }}
                <template v-if="item.meaning"> · {{ item.meaning }}</template>
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
        <div v-if="mode === 'browse' && hasMore" class="q-pa-xs text-center" style="border-top: 1px solid rgba(128,128,128,0.15)">
          <q-btn flat dense no-caps size="sm" color="primary" :label="store.t('Load more')" :loading="searching" @click="loadMore" />
        </div>
      </div>

      <!-- Article reader -->
      <div class="column col full-height no-wrap" style="min-width: 0">
        <!-- Contextual metadata & actions strip -->
        <div v-if="article" class="q-px-sm q-py-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
          <div class="row items-center q-gutter-xs">
            <q-chip dense outline color="primary" size="sm">{{ article.entry.category }}</q-chip>
            <q-chip v-if="article.entry.tier === 1" dense color="amber-8" text-color="white" icon="star" size="sm">{{ store.t('Flagship') }}</q-chip>
            <q-chip
              v-for="st in strongList"
              :key="st"
              clickable
              dense
              outline
              color="secondary"
              size="sm"
              icon="translate"
              @click="store.openInArea2('Lexicons', { query: st, label: `${store.t('Lexicon')}: ${st}` }, true)"
            >
              {{ st }}
            </q-chip>
            <q-chip
              v-if="hasCoords"
              clickable
              dense
              :outline="!mapExpanded"
              color="teal"
              :text-color="mapExpanded ? 'white' : undefined"
              size="sm"
              icon="place"
              @click="toggleMiniMap"
            >
              {{ store.t('Map') }}
            </q-chip>
            <q-chip
              v-if="firstPersonId"
              clickable
              dense
              outline
              color="deep-purple"
              size="sm"
              icon="hub"
              @click="store.openInArea2('Relationships', { query: String(firstPersonId), label: article.entry.headword }, true)"
            >
              {{ store.t('Relationships') }}
            </q-chip>
            <q-space />
            <q-btn flat dense round size="sm" icon="smart_toy" color="secondary" @click="quoteInAgents">
              <q-tooltip>{{ store.t('Quote in Agents') }}</q-tooltip>
            </q-btn>
          </div>

          <!-- Sticky section jump bar -->
          <div v-if="sections.length" class="row items-center q-gutter-xs q-mt-xs" style="overflow-x: auto; flex-wrap: nowrap">
            <q-btn
              v-for="(sec, sIdx) in sections"
              :key="sIdx"
              flat
              dense
              no-caps
              size="sm"
              color="primary"
              class="no-wrap"
              :label="sec"
              @click="scrollToSection(sIdx)"
            />
          </div>
        </div>

        <!-- Inline Leaflet mini-map for geocoded places -->
        <div v-if="article && hasCoords && mapExpanded" class="bm-abe-minimap-wrap">
          <div ref="miniMapEl" class="bm-abe-minimap" />
          <div class="row items-center q-px-sm q-py-xs text-caption" style="background: rgba(128,128,128,0.08)">
            <span>{{ article.entry.headword }} ({{ article.entry.lat }}, {{ article.entry.lng }})</span>
            <q-space />
            <q-btn flat dense no-caps size="sm" color="primary" icon="map" :label="store.t('Open in Maps')" @click="openInMaps" />
          </div>
        </div>

        <!-- Article HTML body -->
        <q-scroll-area ref="scrollRef" class="col q-pa-md">
          <div v-if="loadingArticle" class="row justify-center q-pa-lg">
            <q-spinner color="primary" size="28px" />
          </div>
          <div
            v-else-if="article"
            ref="articleBodyRef"
            class="bm-abe-article bm-study-html"
            v-html="article.html"
            @click="onArticleClick"
          />
          <div v-else class="text-grey text-center q-pa-lg">
            {{ store.t('Select an entry to view details.') }}
          </div>
        </q-scroll-area>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface ABEEntry {
  id: string
  headword: string
  headword_en: string
  category: string
  category_en: string
  index_group: string
  tier: number
  lexeme: string
  transliteration: string
  strongs: string
  meaning: string
  first_occ: string
  occurrences: number
  lat: string
  lng: string
  rel_count: number
  passages: string
  person_ids: string
  exlbl_ids: string
}

interface ABEArticle {
  entry: ABEEntry
  html: string
  lang: string
}

interface ABECategoryCount {
  key: string
  label: string
  count: number
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const mode = ref<'browse' | 'passage'>(props.tab.query ? 'browse' : (store.syncScrollEnabled ? 'passage' : 'browse'))
const query = ref(props.tab.query && !/^ABE\d{5}$/i.test(props.tab.query.trim()) ? props.tab.query : '')
const articleLang = ref<'en' | 'tc' | 'sc'>((store.settings.ui_language === 'tc' || store.settings.ui_language === 'sc') ? store.settings.ui_language : 'en')
const categories = ref<ABECategoryCount[]>([])
const categoryFilter = ref('')
const flagshipOnly = ref(false)
const entries = ref<ABEEntry[]>([])
const hasMore = ref(false)
const searching = ref(false)
const article = ref<ABEArticle | null>(null)
const loadingArticle = ref(false)
const showSidebar = ref(true)
const sections = ref<string[]>([])
const articleBodyRef = ref<HTMLElement | null>(null)
const scrollRef = ref<any>(null)

// Back/forward history
const history = ref<string[]>([])
const historyIdx = ref(-1)

// Inline mini-map
const mapExpanded = ref(false)
const miniMapEl = ref<HTMLElement | null>(null)
let miniMap: L.Map | null = null

const categoryOptions = computed(() => {
  const opts: { label: string; value: string }[] = [{ label: store.t('All Categories'), value: '' }]
  for (const c of categories.value) {
    opts.push({ label: `${c.label} (${c.count})`, value: c.key })
  }
  return opts
})

const strongList = computed(() => {
  const raw = article.value?.entry.strongs || ''
  return raw.split(/[;|,\s]+/).map((s) => s.trim()).filter((s) => /^[HG]\d+/i.test(s)).slice(0, 4)
})

const hasCoords = computed(() => {
  const lat = Number(article.value?.entry.lat)
  const lng = Number(article.value?.entry.lng)
  return Number.isFinite(lat) && Number.isFinite(lng) && (lat !== 0 || lng !== 0)
})

const firstPersonId = computed(() => {
  const raw = article.value?.entry.person_ids || ''
  const m = raw.match(/BP?(\d+)/i)
  return m ? Number(m[1]) : 0
})

function destroyMiniMap() {
  if (miniMap) {
    miniMap.remove()
    miniMap = null
  }
}

async function toggleMiniMap() {
  mapExpanded.value = !mapExpanded.value
  if (!mapExpanded.value) {
    destroyMiniMap()
    return
  }
  await nextTick()
  renderMiniMap()
}

function renderMiniMap() {
  destroyMiniMap()
  if (!miniMapEl.value || !article.value || !hasCoords.value) return
  const lat = Number(article.value.entry.lat)
  const lng = Number(article.value.entry.lng)
  miniMap = L.map(miniMapEl.value, { zoomControl: true, attributionControl: false }).setView([lat, lng], 8)
  L.tileLayer(`${store.mediaBaseURL}/maptile/{z}/{x}/{y}.png`, { maxZoom: 12 }).addTo(miniMap)
  L.circleMarker([lat, lng], { radius: 7, color: '#1976d2', fillColor: '#42a5f5', fillOpacity: 0.9 }).addTo(miniMap)
}

function openInMaps() {
  if (!article.value) return
  store.openInArea2('Maps', { query: article.value.entry.headword, label: article.value.entry.headword }, true)
}

function extractSections() {
  if (!articleBodyRef.value) {
    sections.value = []
    return
  }
  const h2s = Array.from(articleBodyRef.value.querySelectorAll('h2'))
  sections.value = h2s.map((el) => (el.textContent || '').trim()).filter(Boolean)
}

function scrollToSection(idx: number) {
  if (!articleBodyRef.value) return
  const h2s = articleBodyRef.value.querySelectorAll('h2')
  const target = h2s[idx] as HTMLElement | undefined
  if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function loadCategories() {
  categories.value = (await callGo<ABECategoryCount[]>('ListABECategories')) || []
}

async function runSearch() {
  mode.value = 'browse'
  searching.value = true
  try {
    const res = (await callGo<ABEEntry[]>('SearchABE', (query.value || '').trim(), categoryFilter.value, flagshipOnly.value, 0, 120)) || []
    entries.value = res
    hasMore.value = res.length >= 120
    if (res.length && !article.value) {
      await openArticle(res[0].id, true)
    }
  } finally {
    searching.value = false
  }
}

async function loadMore() {
  searching.value = true
  try {
    const res = (await callGo<ABEEntry[]>('SearchABE', (query.value || '').trim(), categoryFilter.value, flagshipOnly.value, entries.value.length, 120)) || []
    entries.value = [...entries.value, ...res]
    hasMore.value = res.length >= 120
  } finally {
    searching.value = false
  }
}

async function loadPassageEntries(b: number, c: number) {
  if (!b || !c) return
  searching.value = true
  try {
    const grouped = await callGo<Record<string, ABEEntry[]>>('GetABEForScope', b, c, 0)
    const flat: ABEEntry[] = [
      ...(grouped?.people || []),
      ...(grouped?.locations || []),
      ...(grouped?.topics || []),
    ].filter((e) => {
      if (categoryFilter.value && e.category_en !== categoryFilter.value) return false
      if (flagshipOnly.value && e.tier !== 1) return false
      return true
    })
    entries.value = flat
    hasMore.value = false
    if (flat.length && (!article.value || !flat.some((e) => e.id === article.value?.entry.id))) {
      await openArticle(flat[0].id, true)
    }
  } finally {
    searching.value = false
  }
}

async function openArticle(idOrQuery: string, pushHistory = true) {
  if (!idOrQuery) return
  loadingArticle.value = true
  mapExpanded.value = false
  destroyMiniMap()
  try {
    const res = await callGo<ABEArticle | null>('GetABEArticle', idOrQuery, articleLang.value)
    if (res) {
      article.value = res
      if (pushHistory) {
        if (history.value[historyIdx.value] !== res.entry.id) {
          history.value = history.value.slice(0, historyIdx.value + 1)
          history.value.push(res.entry.id)
          historyIdx.value = history.value.length - 1
        }
      }
      await nextTick()
      extractSections()
      scrollRef.value?.setScrollPosition?.('vertical', 0)
    }
  } finally {
    loadingArticle.value = false
  }
}

function selectEntry(item: ABEEntry) {
  if (window.innerWidth < 720) showSidebar.value = false
  void openArticle(item.id, true)
}

function goHistory(delta: number) {
  const next = historyIdx.value + delta
  if (next < 0 || next >= history.value.length) return
  historyIdx.value = next
  void openArticle(history.value[next], false)
}

function onArticleClick(ev: MouseEvent) {
  const target = (ev.target as HTMLElement | null)?.closest?.('[onclick]') as HTMLElement | null
  if (!target) return
  const oc = target.getAttribute('onclick') || ''
  const m = oc.match(/searchEntry\(\s*['"]([^'"]+)['"]\s*,\s*['"]([^'"]+)['"]\s*\)/i)
  if (m) {
    ev.preventDefault()
    ev.stopPropagation()
    void openArticle(m[2], true)
  }
}

function plainArticleText() {
  if (!article.value) return ''
  const tmp = document.createElement('div')
  tmp.innerHTML = article.value.html
  return (tmp.innerText || '').trim()
}

async function copyArticle() {
  const text = plainArticleText()
  if (!text) return
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportArticle(fmt: 'txt' | 'docx') {
  if (!article.value) return
  const name = `Encyclopedia_${article.value.entry.id}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, plainArticleText())
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function quoteInAgents() {
  if (!article.value) return
  const text = plainArticleText().slice(0, 3000)
  store.focusAgents({
    quotes: [{ label: `${store.t('Encyclopedia')}: ${article.value.entry.headword}`, text }],
  })
}

watch(mode, () => {
  if (mode.value === 'passage') {
    void loadPassageEntries(store.currentBCV.b, store.currentBCV.c)
  } else {
    void runSearch()
  }
})

watch([categoryFilter, flagshipOnly], () => {
  if (mode.value === 'passage') {
    void loadPassageEntries(store.currentBCV.b, store.currentBCV.c)
  } else {
    void runSearch()
  }
})

watch(articleLang, () => {
  if (article.value) void openArticle(article.value.entry.id, false)
})

watch(() => store.settings.ui_language, async (lang) => {
  if (lang === 'tc' || lang === 'sc' || lang === 'en') articleLang.value = lang
  await loadCategories()
  if (mode.value === 'passage') await loadPassageEntries(store.currentBCV.b, store.currentBCV.c)
  else await runSearch()
  if (article.value) await openArticle(article.value.entry.id, false)
})

watch(() => props.tab.query, async (q) => {
  const trimmed = (q || '').trim()
  if (!trimmed) return
  query.value = /^ABE\d{5}$/i.test(trimmed) ? '' : trimmed
  mode.value = 'browse'
  await runSearch()
  await openArticle(trimmed, true)
})

watch(
  () => `${store.currentBCV.b}.${store.currentBCV.c}`,
  () => {
    if (mode.value === 'passage' && store.syncScrollEnabled) {
      void loadPassageEntries(store.currentBCV.b, store.currentBCV.c)
    }
  }
)

onMounted(async () => {
  if (window.innerWidth < 720) showSidebar.value = false
  await loadCategories()
  const q = (props.tab.query || '').trim()
  if (q) {
    mode.value = 'browse'
    await runSearch()
    await openArticle(q, true)
  } else if (mode.value === 'passage' && store.currentBCV.b > 0) {
    await loadPassageEntries(store.currentBCV.b, store.currentBCV.c)
  } else {
    await runSearch()
  }
})

onBeforeUnmount(destroyMiniMap)
</script>

<style scoped>
.bm-abe-minimap-wrap {
  border-bottom: 1px solid rgba(128, 128, 128, 0.25);
}
.bm-abe-minimap {
  width: 100%;
  height: 200px;
}
.bm-abe-article :deep(h1.window) {
  font-size: 1.55rem;
  font-weight: 700;
  margin: 0 0 10px 0;
  line-height: 1.25;
}
.bm-abe-article :deep(.abe-infobox) {
  padding: 10px 14px;
  margin-bottom: 14px;
  border-radius: 8px;
  border: 1px solid rgba(128, 128, 128, 0.25);
  background: rgba(128, 128, 128, 0.08);
  font-size: 0.92rem;
}
.bm-abe-article :deep(.abe-infobox p) {
  margin: 3px 0;
}
.bm-abe-article :deep(.abe-body h2) {
  font-size: 1.15rem;
  font-weight: 700;
  margin: 18px 0 8px 0;
  padding-bottom: 4px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.22);
  color: var(--q-primary);
}
.bm-abe-article :deep(.abe-body p) {
  line-height: 1.68;
  margin: 0 0 10px 0;
}
.bm-abe-article :deep(.abe-body blockquote) {
  margin: 8px 0 12px 0;
  padding: 8px 12px;
  border-left: 3px solid var(--q-primary);
  background: rgba(128, 128, 128, 0.06);
  border-radius: 0 6px 6px 0;
}
</style>
