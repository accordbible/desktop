<template>
  <div class="column full-height no-wrap bm-chron-root">
    <!-- Top toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide bm-chron-bar">
      <q-input
        v-model="query"
        dense
        outlined
        clearable
        class="col"
        style="min-width: 140px"
        :placeholder="store.t('Filter year, event, reference, or analysis')"
        enterkeyhint="search"
        @update:model-value="scheduleLoad"
        @keydown.enter.prevent="loadEvents"
      >
        <template #prepend><q-icon name="search" size="xs" /></template>
      </q-input>

      <q-btn-toggle
        v-model="lang"
        dense
        no-caps
        size="sm"
        toggle-color="primary"
        :options="[
          { label: 'EN', value: 'en' },
          { label: '繁', value: 'tc' },
          { label: '简', value: 'sc' },
        ]"
        @update:model-value="onLangChange"
      />

      <q-btn
        flat
        dense
        round
        icon="menu_book"
        :color="filterCurrentBook ? 'primary' : undefined"
        @click="filterCurrentBook = !filterCurrentBook"
      >
        <q-tooltip>{{ store.t('Filter to current Bible book') }} ({{ currentBookLabel }})</q-tooltip>
      </q-btn>

      <q-btn flat dense round icon="content_copy" :disable="!displayedEvents.length" @click="copyAll">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>

      <q-btn flat dense round icon="download" :disable="!displayedEvents.length">
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportAs('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('docx')"><q-item-section>DOCX</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('xlsx')"><q-item-section>XLSX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Filter row -->
    <div v-if="meta.available" class="row items-center q-gutter-xs q-px-xs q-pb-xs bm-minimal-hide bm-chron-filters">
      <q-btn-toggle
        v-model="scope"
        dense
        no-caps
        size="sm"
        toggle-color="primary"
        :options="[
          { label: store.t('All'), value: 'all' },
          { label: 'OT', value: 'OT' },
          { label: 'LXX', value: 'LXX' },
          { label: 'NT', value: 'NT' },
        ]"
        @update:model-value="loadEvents"
      />

      <q-select
        v-model="era"
        :options="eraOptions"
        emit-value
        map-options
        dense
        outlined
        options-dense
        style="min-width: 150px; max-width: 240px"
        :label="store.t('Era')"
        @update:model-value="loadEvents"
      />

      <q-select
        v-model="confidence"
        :options="confidenceOptions"
        emit-value
        map-options
        dense
        outlined
        options-dense
        style="min-width: 120px; max-width: 160px"
        :label="store.t('Confidence')"
        @update:model-value="loadEvents"
      />

      <q-space />
      <q-badge color="primary" outline>{{ displayedEvents.length }}</q-badge>
      <q-btn
        v-if="hasActiveFilters"
        flat
        dense
        no-caps
        size="sm"
        icon="filter_alt_off"
        :label="store.t('Reset')"
        @click="resetFilters"
      />
    </div>

    <!-- Chronology list -->
    <q-scroll-area class="col q-px-sm q-py-xs">
      <div v-if="loading" class="text-center q-pa-lg">
        <q-spinner color="primary" size="28px" />
      </div>

      <div v-else-if="!displayedEvents.length" class="text-center text-grey q-pa-lg">
        {{ store.t('No events match that filter.') }}
      </div>

      <div v-else class="column q-gutter-sm q-pb-md" style="max-width: 960px; margin: 0 auto">
        <q-card
          v-for="ev in displayedEvents"
          :key="ev.id"
          flat
          bordered
          class="bm-chron-card"
        >
          <q-card-section class="q-py-sm q-px-md">
            <div class="row items-center q-gutter-xs no-wrap">
              <q-badge :color="confidenceColor(ev.confidence)" class="text-weight-bold">
                {{ ev.year }}
              </q-badge>
              <q-badge v-if="ev.scope" outline :color="scopeColor(ev.scope)">
                {{ ev.scope }}
              </q-badge>
              <q-badge v-if="ev.confidence" outline :color="confidenceColor(ev.confidence)">
                {{ ev.confidence }}
              </q-badge>
              <span v-if="ev.era" class="text-caption text-grey-6 ellipsis">{{ ev.era }}</span>
              <q-space />
              <q-btn
                v-if="ev.analysis || ev.alt_dates || ev.anchor_evidence"
                flat
                dense
                round
                size="sm"
                :icon="expanded[ev.id] ? 'expand_less' : 'expand_more'"
                @click="toggleExpand(ev.id)"
              >
                <q-tooltip>{{ store.t(expanded[ev.id] ? 'Hide details' : 'Show analysis & anchors') }}</q-tooltip>
              </q-btn>
            </div>

            <div
              class="text-subtitle2 text-weight-bold q-mt-xs cursor-pointer"
              @click="toggleExpand(ev.id)"
            >
              {{ ev.event }}
            </div>

            <div v-if="ev.reference" class="row items-center q-gutter-xs q-mt-xs">
              <template v-for="(part, idx) in splitRefs(ev.reference)" :key="idx">
                <q-chip
                  v-if="ev.linked"
                  clickable
                  dense
                  outline
                  size="sm"
                  color="primary"
                  icon="menu_book"
                  @click="openRef(part)"
                >
                  {{ part }}
                </q-chip>
                <span v-else class="text-caption text-grey-7">{{ part }}</span>
              </template>
            </div>

            <q-slide-transition>
              <div v-show="expanded[ev.id]" class="q-mt-sm q-pt-sm bm-chron-details">
                <div v-if="ev.alt_dates" class="q-mb-xs text-body2">
                  <span class="text-weight-bold text-secondary">{{ store.t('Alternative Dates') }}:</span>
                  {{ ev.alt_dates }}
                </div>
                <div v-if="ev.anchor_evidence" class="q-mb-xs text-body2">
                  <span class="text-weight-bold text-secondary">{{ store.t('Anchor Evidence') }}:</span>
                  {{ ev.anchor_evidence }}
                </div>
                <div v-if="ev.analysis" class="text-body2 bm-chron-analysis">
                  <span class="text-weight-bold text-secondary">{{ store.t('Analysis') }}:</span>
                  {{ ev.analysis }}
                </div>
              </div>
            </q-slide-transition>
          </q-card-section>
        </q-card>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { activeTranslation } from '../../utils/bibleOptions'

interface ChronologyEvent {
  id: number
  year: string
  year_sort: number
  era: string
  scope: string
  event: string
  reference: string
  linked: boolean
  alt_dates: string
  anchor_evidence: string
  confidence: string
  analysis: string
  dataset: string
}

interface ChronologyMeta {
  available: boolean
  eras: string[]
  scopes: string[]
  confidences: string[]
  total: number
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

function uiToChronLang(ui?: string): 'en' | 'tc' | 'sc' {
  if (ui === 'tc') return 'tc'
  if (ui === 'sc') return 'sc'
  return 'en'
}

const lang = ref<'en' | 'tc' | 'sc'>(uiToChronLang(store.settings.ui_language))
const query = ref(props.tab.query || '')
const scope = ref('all')
const era = ref('all')
const confidence = ref('all')
const filterCurrentBook = ref(false)
const loading = ref(false)
const events = ref<ChronologyEvent[]>([])
const meta = ref<ChronologyMeta>({ available: false, eras: [], scopes: [], confidences: [], total: 0 })
const expanded = reactive<Record<number, boolean>>({})
let timer: ReturnType<typeof setTimeout> | null = null

const currentBookLabel = computed(() => store.bookName(store.currentBCV.b, true) || store.bookName(store.currentBCV.b))

const eraOptions = computed(() => [
  { label: store.t('All Eras'), value: 'all' },
  ...meta.value.eras.map((e) => ({ label: e, value: e })),
])

const confidenceOptions = computed(() => [
  { label: store.t('All'), value: 'all' },
  { label: 'High', value: 'High' },
  { label: 'Medium', value: 'Medium' },
  { label: 'Low', value: 'Low' },
  { label: 'Debated', value: 'Debated' },
])

const hasActiveFilters = computed(
  () =>
    !!(query.value && query.value.trim()) ||
    scope.value !== 'all' ||
    era.value !== 'all' ||
    confidence.value !== 'all' ||
    filterCurrentBook.value
)

const displayedEvents = computed(() => {
  if (!filterCurrentBook.value) return events.value
  const b = store.currentBCV.b
  const names = new Set<string>()
  const shortName = store.bookName(b, false)
  const fullName = store.bookName(b, true)
  if (shortName) names.add(shortName.toLowerCase())
  if (fullName) names.add(fullName.toLowerCase())
  const abbrev = store.booksData?.abbrev?.[String(b)]
  if (Array.isArray(abbrev)) {
    for (const a of abbrev) {
      if (a) names.add(String(a).toLowerCase())
    }
  }
  const needles = Array.from(names).filter((n) => n.length >= 2)
  if (!needles.length) return events.value
  return events.value.filter((ev) => {
    const refLow = (ev.reference || '').toLowerCase()
    return needles.some((n) => refLow.includes(n))
  })
})

function confidenceColor(c: string): string {
  switch ((c || '').toLowerCase()) {
    case 'high':
      return 'positive'
    case 'medium':
      return 'primary'
    case 'low':
      return 'warning'
    default:
      return 'grey-7'
  }
}

function scopeColor(s: string): string {
  switch ((s || '').toUpperCase()) {
    case 'LXX':
      return 'deep-purple'
    case 'NT':
      return 'teal'
    default:
      return 'secondary'
  }
}

function splitRefs(refStr: string): string[] {
  return (refStr || '')
    .split(';')
    .map((s) => s.trim())
    .filter(Boolean)
}

function toggleExpand(id: number) {
  expanded[id] = !expanded[id]
}

function resetFilters() {
  query.value = ''
  scope.value = 'all'
  era.value = 'all'
  confidence.value = 'all'
  filterCurrentBook.value = false
  void loadEvents()
}

function scheduleLoad() {
  if (timer) clearTimeout(timer)
  timer = setTimeout(() => void loadEvents(), 150)
}

async function loadMeta() {
  const m = await callGo<ChronologyMeta>('GetChronologyMeta', lang.value)
  if (m) meta.value = m
}

async function loadEvents() {
  loading.value = true
  try {
    const res = await callGo<ChronologyEvent[]>(
      'GetChronologyEvents',
      lang.value,
      (query.value || '').trim(),
      scope.value,
      era.value,
      confidence.value
    )
    events.value = res || []
  } finally {
    loading.value = false
  }
}

async function onLangChange() {
  era.value = 'all'
  await loadMeta()
  await loadEvents()
}

async function openRef(refText: string) {
  const bible = activeTranslation(
    store.currentBible,
    store.settings.primary_bible || 'NET',
    store.resources.bibles || []
  )
  const hit = await callGo<{ b?: number; c?: number; v?: number }>('ResolveReference', refText)
  if (hit && hit.b) {
    store.openInArea1(bible, hit.b, hit.c || 1, hit.v || 1)
    return
  }
  store.openInArea2('Verses', { query: `${bible}:::${refText}`, label: refText }, false)
}

function formatPlainText(): string {
  return displayedEvents.value
    .map((ev) => {
      const lines = [`${ev.year} | ${ev.event}`]
      if (ev.era || ev.scope || ev.confidence) {
        lines.push(`  [${[ev.era, ev.scope, ev.confidence].filter(Boolean).join(' · ')}]`)
      }
      if (ev.reference) lines.push(`  Ref: ${ev.reference}`)
      if (ev.alt_dates) lines.push(`  Alt Dates: ${ev.alt_dates}`)
      if (ev.anchor_evidence) lines.push(`  Anchor: ${ev.anchor_evidence}`)
      if (ev.analysis) lines.push(`  Analysis: ${ev.analysis}`)
      return lines.join('\n')
    })
    .join('\n\n')
}

async function copyAll() {
  try {
    await navigator.clipboard.writeText(formatPlainText())
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch {
    $q.notify({ message: store.t('Copy failed'), type: 'warning' })
  }
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx') {
  let saved = ''
  if (fmt === 'xlsx') {
    const rows = displayedEvents.value.map((ev) => [
      ev.year,
      ev.era,
      ev.scope,
      ev.event,
      ev.reference,
      ev.confidence,
      ev.alt_dates,
      ev.anchor_evidence,
      ev.analysis,
    ])
    saved = await callGo<string>(
      'ExportXLSX',
      'BibleChronology',
      ['Year', 'Era', 'Scope', 'Event', 'Reference', 'Confidence', 'Alt Dates', 'Anchor Evidence', 'Analysis'],
      rows,
      'Chronology'
    )
  } else if (fmt === 'docx') {
    saved = await callGo<string>('ExportDOCX', 'BibleChronology', formatPlainText())
  } else {
    saved = await callGo<string>('ExportTXT', 'BibleChronology', formatPlainText())
  }
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(
  () => store.settings.ui_language,
  (ui) => {
    const next = uiToChronLang(ui)
    if (next !== lang.value) {
      lang.value = next
      void onLangChange()
    }
  }
)

onMounted(async () => {
  await loadMeta()
  await loadEvents()
})
</script>

<style scoped>
.bm-chron-bar {
  border-bottom: 1px solid rgba(128, 128, 128, 0.2);
}
.bm-chron-filters {
  border-bottom: 1px solid rgba(128, 128, 128, 0.15);
}
.bm-chron-card {
  border-left: 3px solid var(--q-primary);
}
.bm-chron-details {
  border-top: 1px dashed rgba(128, 128, 128, 0.3);
}
.bm-chron-analysis {
  line-height: 1.55;
}
</style>
