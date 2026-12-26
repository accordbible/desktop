<template>
  <div class="column full-height no-wrap bm-timelines-root">
    <!-- Top mode & navigation toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide bm-tl-bar">
      <q-btn-toggle
        v-model="mode"
        dense
        no-caps
        size="sm"
        toggle-color="primary"
        :options="[
          { label: store.t('Book Timeline'), value: 'book' },
          { label: store.t('Era Overviews'), value: 'era' },
        ]"
      />

      <!-- Book mode controls -->
      <template v-if="mode === 'book'">
        <q-btn flat dense round size="sm" icon="chevron_left" :disable="bookId <= 1" @click="stepBook(-1)">
          <q-tooltip>{{ store.t('Previous Book') }}</q-tooltip>
        </q-btn>
        <q-select
          v-model="bookId"
          :options="filteredBooks"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          options-dense
          class="col"
          style="min-width: 140px; max-width: 260px"
          @filter="filterBookOptions"
          @update:model-value="loadBookTimeline"
        />
        <q-btn flat dense round size="sm" icon="chevron_right" :disable="bookId >= 66" @click="stepBook(1)">
          <q-tooltip>{{ store.t('Next Book') }}</q-tooltip>
        </q-btn>

        <q-btn-toggle
          v-model="viewMode"
          dense
          no-caps
          size="sm"
          toggle-color="secondary"
          :options="[
            { label: store.t('Table'), value: 'table' },
            { label: store.t('Infographic'), value: 'image' },
            { label: store.t('Split'), value: 'split' },
          ]"
        />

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
          v-if="bookTimeline?.has_image"
          flat
          dense
          round
          size="sm"
          icon="image"
          @click="exportBookImage"
        >
          <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
        </q-btn>

        <q-btn flat dense round size="sm" icon="download" :disable="!bookTimeline">
          <q-tooltip>{{ store.t('Export') }}</q-tooltip>
          <q-menu>
            <q-list dense>
              <q-item clickable v-close-popup @click="exportBook('txt')"><q-item-section>TXT</q-item-section></q-item>
              <q-item clickable v-close-popup @click="exportBook('docx')"><q-item-section>DOCX</q-item-section></q-item>
              <q-item clickable v-close-popup @click="exportBook('xlsx')"><q-item-section>XLSX</q-item-section></q-item>
            </q-list>
          </q-menu>
        </q-btn>
      </template>

      <!-- Era Overviews mode controls -->
      <template v-else>
        <q-btn flat dense round size="sm" icon="chevron_left" :disable="eraIndex <= 0" @click="eraIndex = Math.max(0, eraIndex - 1)">
          <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
        </q-btn>
        <q-select
          v-model="eraIndex"
          :options="eraPeriods.map((p, i) => ({ label: p.title, value: i }))"
          emit-value
          map-options
          dense
          outlined
          options-dense
          class="col"
          style="min-width: 160px; max-width: 360px"
        />
        <q-btn flat dense round size="sm" icon="chevron_right" :disable="eraIndex >= eraPeriods.length - 1" @click="eraIndex = Math.min(eraPeriods.length - 1, eraIndex + 1)">
          <q-tooltip>{{ store.t('Next') }}</q-tooltip>
        </q-btn>
        <q-btn
          flat
          dense
          no-caps
          size="sm"
          :icon="fitEra ? 'zoom_in' : 'fit_screen'"
          :label="store.t(fitEra ? 'Actual Size' : 'Fit')"
          @click="fitEra = !fitEra"
        />
        <q-btn flat dense round size="sm" icon="image" :disable="!currentEraPeriod" @click="exportEraImage">
          <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
        </q-btn>
      </template>
    </div>

    <!-- BOOK TIMELINE BODY -->
    <q-scroll-area v-if="mode === 'book'" class="col q-pa-md">
      <div v-if="loading" class="text-center q-pa-lg">
        <q-spinner color="primary" size="28px" />
      </div>

      <div v-else-if="!bookTimeline" class="text-center text-grey q-pa-lg">
        {{ store.t('Book timeline data is not available. Switch to Era Overviews or update your library.') }}
      </div>

      <div v-else class="column q-gutter-md" style="max-width: 1080px; margin: 0 auto">
        <!-- Header & Metadata -->
        <q-card flat bordered>
          <q-card-section class="q-py-sm">
            <div class="row items-center q-gutter-sm">
              <div class="text-h6 text-primary text-weight-bold">{{ bookTimeline.title }}</div>
              <q-badge :color="confidenceColor(bookTimeline.overall_confidence)">
                {{ bookTimeline.overall_confidence }}
              </q-badge>
              <q-space />
              <q-btn
                flat
                dense
                no-caps
                size="sm"
                color="primary"
                icon="menu_book"
                :label="store.t('Open Book')"
                @click="store.openInArea1(store.currentBible, bookTimeline.book_id, 1, 1)"
              />
            </div>

            <div class="row q-col-gutter-sm q-mt-xs text-body2">
              <div v-if="bookTimeline.canon_order" class="col-12 col-md-6">
                <span class="text-weight-bold text-secondary">{{ store.t('Canon Order') }}:</span>
                {{ bookTimeline.canon_order }}
              </div>
              <div v-if="bookTimeline.date_range" class="col-12 col-md-6">
                <span class="text-weight-bold text-secondary">{{ store.t('Date Range') }}:</span>
                {{ bookTimeline.date_range }}
              </div>
              <div v-if="bookTimeline.composition" class="col-12">
                <span class="text-weight-bold text-secondary">{{ store.t('Composition') }}:</span>
                {{ bookTimeline.composition }}
              </div>
              <div v-if="bookTimeline.anchors" class="col-12">
                <span class="text-weight-bold text-secondary">{{ store.t('Key Anchors') }}:</span>
                {{ bookTimeline.anchors }}
              </div>
            </div>

            <div v-if="bookTimeline.overview && viewMode !== 'image'" class="q-mt-sm text-body2 bm-tl-overview">
              {{ bookTimeline.overview }}
            </div>
          </q-card-section>
        </q-card>

        <!-- Infographic PNG Section -->
        <q-card v-if="bookTimeline.has_image && (viewMode === 'image' || viewMode === 'split')" flat bordered>
          <q-card-section class="row items-center q-py-xs bm-tl-img-bar">
            <span class="text-caption text-weight-bold text-secondary">{{ store.t('Infographic') }}</span>
            <q-space />
            <q-btn flat dense round size="xs" icon="remove" :disable="imgZoom <= 50" @click="imgZoom = Math.max(50, imgZoom - 25)" />
            <span class="text-caption q-px-xs">{{ fitBookImg ? store.t('Fit') : `${imgZoom}%` }}</span>
            <q-btn flat dense round size="xs" icon="add" :disable="imgZoom >= 250" @click="fitBookImg = false; imgZoom = Math.min(250, imgZoom + 25)" />
            <q-btn
              flat
              dense
              no-caps
              size="xs"
              class="q-ml-xs"
              :icon="fitBookImg ? 'zoom_in' : 'fit_screen'"
              :label="store.t(fitBookImg ? '100%' : 'Fit')"
              @click="fitBookImg = !fitBookImg; if (!fitBookImg) imgZoom = 100"
            />
          </q-card-section>
          <div class="bm-tl-img-wrap">
            <img
              :src="`${store.mediaBaseURL}${bookTimeline.image_url}`"
              :alt="bookTimeline.title"
              :style="fitBookImg ? 'width: 100%; height: auto; display: block;' : `width: ${imgZoom}%; max-width: none; height: auto; display: block;`"
            />
          </div>
        </q-card>

        <!-- Detailed Timeline Table -->
        <template v-if="viewMode === 'table' || viewMode === 'split'">
          <div class="row items-center q-gutter-xs">
            <q-input
              v-model="rowFilter"
              dense
              outlined
              clearable
              class="col"
              style="max-width: 320px"
              :placeholder="store.t('Filter timeline events...')"
            >
              <template #prepend><q-icon name="filter_list" size="xs" /></template>
            </q-input>
            <q-space />
            <q-badge color="primary" outline>{{ filteredRows.length }} / {{ bookTimeline.rows.length }}</q-badge>
          </div>

          <div class="column q-gutter-xs">
            <q-card v-for="r in filteredRows" :key="r.row_order" flat bordered class="bm-tl-row-card">
              <q-card-section class="q-py-xs q-px-sm">
                <div class="row items-center q-gutter-xs">
                  <q-badge :color="confidenceColor(r.confidence)" class="text-weight-bold">{{ r.date }}</q-badge>
                  <q-badge outline :color="confidenceColor(r.confidence)">{{ r.confidence }}</q-badge>
                  <span class="text-subtitle2 text-weight-medium">{{ r.event }}</span>
                </div>
                <div v-if="r.reference" class="row items-center q-gutter-xs q-mt-xs">
                  <template v-for="(part, idx) in splitRefs(r.reference)" :key="idx">
                    <q-chip
                      v-if="r.linked"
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
                <div v-if="r.notes" class="text-body2 text-grey-7 q-mt-xs bm-tl-notes">{{ r.notes }}</div>
              </q-card-section>
            </q-card>
          </div>

          <!-- Debates -->
          <q-expansion-item
            v-if="bookTimeline.debates"
            dense
            bordered
            icon="balance"
            header-class="text-weight-bold text-secondary"
            :label="store.t('Alternative Dates & Chronological Debates')"
          >
            <div class="q-pa-sm column q-gutter-xs text-body2">
              <div v-for="(line, i) in bulletLines(bookTimeline.debates)" :key="i" class="bm-tl-bullet">
                • {{ line }}
              </div>
            </div>
          </q-expansion-item>

          <!-- Cross-References -->
          <q-expansion-item
            v-if="bookTimeline.cross_refs"
            dense
            bordered
            icon="link"
            header-class="text-weight-bold text-secondary"
            :label="store.t('Cross-References')"
          >
            <div class="q-pa-sm column q-gutter-xs text-body2">
              <div v-for="(line, i) in bulletLines(bookTimeline.cross_refs)" :key="i" class="row items-center q-gutter-xs">
                <span>• {{ stripBookLinks(line) }}</span>
              </div>
              <div v-if="linkedBooks.length" class="row q-gutter-xs q-mt-xs">
                <q-chip
                  v-for="lb in linkedBooks"
                  :key="lb.id"
                  clickable
                  dense
                  color="secondary"
                  text-color="dark"
                  icon="timeline"
                  @click="jumpToBook(lb.id)"
                >
                  {{ lb.label }}
                </q-chip>
              </div>
            </div>
          </q-expansion-item>
        </template>
      </div>
    </q-scroll-area>

    <!-- ERA OVERVIEWS (CLASSIC) BODY -->
    <q-scroll-area v-else class="col q-pa-md">
      <div v-if="currentEraPeriod" :class="fitEra ? 'column items-center full-width' : 'bm-timeline-actual'">
        <img
          :src="`${store.mediaBaseURL}/timelines/${currentEraPeriod.file}`"
          :alt="currentEraPeriod.title"
          :style="fitEra ? 'width: 100%; height: auto; display: block;' : 'width: auto; max-width: none; display: block;'"
        />
        <div class="text-caption text-grey q-mt-sm">{{ currentEraPeriod.title }}</div>
      </div>
      <div v-else class="text-center text-grey q-pa-lg">
        {{ store.t('No era overview timelines found.') }}
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { activeTranslation } from '../../utils/bibleOptions'

interface BookTimelineSummary {
  book_id: number
  title: string
  date_range: string
  overall_confidence: string
  image_file: string
  row_count: number
}

interface BookTimelineRow {
  row_order: number
  date: string
  event: string
  reference: string
  linked: boolean
  confidence: string
  notes: string
}

interface BookTimeline {
  book_id: number
  lang: string
  title: string
  canon_order: string
  date_range: string
  composition: string
  anchors: string
  overall_confidence: string
  overview: string
  debates: string
  cross_refs: string
  image_file: string
  image_url: string
  has_image: boolean
  rows: BookTimelineRow[]
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

function uiToLang(ui?: string): 'en' | 'tc' | 'sc' {
  if (ui === 'tc') return 'tc'
  if (ui === 'sc') return 'sc'
  return 'en'
}

const mode = ref<'book' | 'era'>('book')
const viewMode = ref<'table' | 'image' | 'split'>('split')
const lang = ref<'en' | 'tc' | 'sc'>(uiToLang(store.settings.ui_language))
const bookId = ref<number>(props.tab.b >= 1 && props.tab.b <= 66 ? props.tab.b : (store.currentBCV.b >= 1 && store.currentBCV.b <= 66 ? store.currentBCV.b : 1))
const summaries = ref<BookTimelineSummary[]>([])
const bookFilterText = ref('')
const bookTimeline = ref<BookTimeline | null>(null)
const loading = ref(false)
const rowFilter = ref('')
const fitBookImg = ref(true)
const imgZoom = ref(100)

// Classic era overviews
const eraMap = ref<Record<string, string[]>>({})
const eraIndex = ref(0)
const fitEra = ref(true)

const eraPeriods = computed(() => {
  const out: { title: string; file: string }[] = []
  for (const [k, v] of Object.entries(eraMap.value)) {
    if (!Array.isArray(v) || v.length < 2) continue
    out.push({ title: v[0] || k, file: v[1] })
  }
  return out
})

const currentEraPeriod = computed(() => eraPeriods.value[eraIndex.value] || null)

const allBookOptions = computed(() => {
  if (summaries.value.length) {
    return summaries.value.map((s) => ({ label: s.title, value: s.book_id }))
  }
  return Array.from({ length: 66 }, (_, i) => {
    const id = i + 1
    return { label: `${String(id).padStart(2, '0')} — ${store.bookName(id, true) || `Book ${id}`}`, value: id }
  })
})

const filteredBooks = computed(() => {
  const q = bookFilterText.value.trim().toLowerCase()
  if (!q) return allBookOptions.value
  return allBookOptions.value.filter((o) => o.label.toLowerCase().includes(q))
})

function filterBookOptions(val: string, update: (fn: () => void) => void) {
  update(() => {
    bookFilterText.value = val
  })
}

const filteredRows = computed(() => {
  const rows = bookTimeline.value?.rows || []
  const q = rowFilter.value.trim().toLowerCase()
  if (!q) return rows
  return rows.filter((r) =>
    (r.date + ' ' + r.event + ' ' + r.reference + ' ' + r.notes + ' ' + r.confidence).toLowerCase().includes(q)
  )
})

const linkedBooks = computed(() => {
  const raw = bookTimeline.value?.cross_refs || ''
  const out: { id: number; label: string }[] = []
  const seen = new Set<number>()
  const re = /\[([^\]]+)\]\(book:(\d+)\)/g
  let m: RegExpExecArray | null
  while ((m = re.exec(raw)) !== null) {
    const id = Number(m[2])
    if (id >= 1 && id <= 66 && !seen.has(id)) {
      seen.add(id)
      out.push({ id, label: m[1].replace(/\.md$/i, '').replace(/_/g, ' ') })
    }
  }
  return out
})

function stripBookLinks(line: string): string {
  return line
    .replace(/\[([^\]]+)\]\(book:\d+\)/g, '$1')
    .replace(/\*\*([^*]+)\*\*/g, '$1')
    .replace(/`([^`]+)`/g, '$1')
}

function bulletLines(text: string): string[] {
  return (text || '')
    .split('\n')
    .map((l) => l.trim().replace(/^[-*•]\s*/, ''))
    .filter(Boolean)
}

function splitRefs(refStr: string): string[] {
  return (refStr || '')
    .split(';')
    .map((s) => s.trim())
    .filter(Boolean)
}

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

function stepBook(delta: -1 | 1) {
  const next = Math.min(66, Math.max(1, bookId.value + delta))
  if (next !== bookId.value) {
    bookId.value = next
    void loadBookTimeline()
  }
}

function jumpToBook(id: number) {
  bookId.value = id
  void loadBookTimeline()
}

async function loadSummaries() {
  summaries.value = (await callGo<BookTimelineSummary[]>('ListBookTimelines', lang.value)) || []
}

async function loadBookTimeline() {
  loading.value = true
  try {
    bookTimeline.value = await callGo<BookTimeline | null>('GetBookTimeline', bookId.value, lang.value)
    if (!bookTimeline.value && eraPeriods.value.length) {
      mode.value = 'era'
    }
  } finally {
    loading.value = false
  }
}

async function onLangChange() {
  await loadSummaries()
  await loadBookTimeline()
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

async function exportBookImage() {
  const bt = bookTimeline.value
  if (!bt?.image_file) return
  try {
    const saved = await callGo<string>('ExportTimeline', `books/${bt.lang}/${bt.image_file}`)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch {
    $q.notify({ message: store.t('Could not export the timeline'), type: 'warning' })
  }
}

async function exportEraImage() {
  const p = currentEraPeriod.value
  if (!p?.file) return
  try {
    const saved = await callGo<string>('ExportTimeline', p.file)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch {
    $q.notify({ message: store.t('Could not export the timeline'), type: 'warning' })
  }
}

async function exportBook(fmt: 'txt' | 'docx' | 'xlsx') {
  const bt = bookTimeline.value
  if (!bt) return
  const baseName = `Timeline_${String(bt.book_id).padStart(2, '0')}`
  let saved = ''
  if (fmt === 'xlsx') {
    const rows = bt.rows.map((r) => [r.date, r.event, r.reference, r.confidence, r.notes])
    saved = await callGo<string>('ExportXLSX', baseName, ['Date', 'Event', 'Reference', 'Confidence', 'Notes'], rows, bt.title)
  } else {
    const body = [
      bt.title,
      `Date Range: ${bt.date_range}`,
      `Composition: ${bt.composition}`,
      `Anchors: ${bt.anchors}`,
      `Confidence: ${bt.overall_confidence}`,
      '',
      bt.overview,
      '',
      ...bt.rows.map((r) => `${r.date} | ${r.event} (${r.reference}) [${r.confidence}]\n  ${r.notes}`),
    ].join('\n')
    saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', baseName, body)
  }
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

// Live sync with active Bible book when Sync is ON
watch(
  () => [props.tab.b, store.currentBCV.b, store.syncScrollEnabled] as const,
  ([tabB, curB, syncOn]) => {
    if (!syncOn) return
    const target = tabB >= 1 && tabB <= 66 ? tabB : curB
    if (target >= 1 && target <= 66 && target !== bookId.value) {
      bookId.value = target
      if (mode.value === 'book') void loadBookTimeline()
    }
  }
)

watch(
  () => store.settings.ui_language,
  (ui) => {
    const next = uiToLang(ui)
    if (next !== lang.value) {
      lang.value = next
      void onLangChange()
    }
  }
)

onMounted(async () => {
  eraMap.value = (await callGo<Record<string, string[]>>('GetTimelines')) || {}
  await loadSummaries()
  await loadBookTimeline()
})
</script>

<style scoped>
.bm-tl-bar {
  border-bottom: 1px solid rgba(128, 128, 128, 0.2);
}
.bm-tl-img-bar {
  border-bottom: 1px solid rgba(128, 128, 128, 0.15);
}
.bm-tl-img-wrap {
  overflow: auto;
  max-height: 62vh;
}
.bm-tl-overview,
.bm-tl-notes,
.bm-tl-bullet {
  line-height: 1.55;
}
.bm-tl-row-card {
  border-left: 3px solid var(--q-secondary);
}
.bm-timeline-actual {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: max-content;
  min-width: 100%;
}
</style>
