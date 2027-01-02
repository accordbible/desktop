<template>
  <div class="column full-height no-wrap">
    <div class="row items-center no-wrap q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="inputQuery"
        dense
        outlined
        class="col"
        :placeholder="store.t('Enter word (EN/中文/עברית/Ελληνικά) or ID (ABHL, ABGL, H, G)...')"
        @keydown.enter.prevent="loadStudy(inputQuery)"
      />
      <q-btn color="primary" dense icon="search" :loading="loading" @click="loadStudy(inputQuery)">
        <q-tooltip>{{ store.t('Word Study') }}</q-tooltip>
      </q-btn>
      <q-btn-toggle
        v-model="studyLang"
        dense
        flat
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
      <q-btn v-if="report && report.totalCount + report.lxxCount > 0" flat dense round icon="chat" color="primary" size="sm" @click="quoteStudyInChat">
        <q-tooltip>{{ store.t('Ask Chat') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="report && report.totalCount + report.lxxCount > 0" flat dense round icon="smart_toy" color="secondary" size="sm" @click="quoteStudyInAgents">
        <q-tooltip>{{ store.t('Quote in Agents') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="report && report.totalCount + report.lxxCount > 0" flat dense round icon="download" size="sm">
        <q-tooltip>{{ store.t('Download') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportReport('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportReport('docx')"><q-item-section>DOCX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Candidate lemma selector when searching by English / Chinese word -->
    <div v-if="candidates.length > 1" class="row items-center q-gutter-xs q-px-sm q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.16)">
      <span class="text-caption text-grey-6 q-mr-xs">{{ store.t('Matches') }}:</span>
      <q-chip
        v-for="cand in candidates"
        :key="cand.id"
        clickable
        dense
        :outline="report?.primaryId !== cand.id"
        :color="report?.primaryId === cand.id ? 'primary' : 'secondary'"
        :text-color="report?.primaryId === cand.id ? 'white' : undefined"
        @click="pickCandidate(cand)"
      >
        <heb v-if="cand.language === 'hebrew'" style="font-size: 1.05rem; margin-right: 4px">{{ cand.lexeme || cand.id }}</heb>
        <grk v-else style="font-size: 1.05rem; margin-right: 4px">{{ cand.lexeme || cand.id }}</grk>
        <span class="text-caption">{{ cand.gloss ? `${cand.gloss} · ` : '' }}{{ cand.count }}×</span>
      </q-chip>
    </div>

    <q-scroll-area class="col q-pa-md">
      <div v-if="loading" class="text-center q-pa-lg text-grey">{{ store.t('Loading...') }}</div>
      <div v-else-if="!report || (!report.totalCount && !report.lxxCount)" class="text-center q-pa-lg text-grey">
        {{ store.t('Enter an English, Chinese, Hebrew, or Greek word, or a lexical ID (e.g. ABHL7767, ABGL7753, H2617, G26) to generate a Word Study.') }}
      </div>
      <div v-else class="column q-gutter-md">
        <!-- Header Card -->
        <q-card flat bordered class="q-pa-md">
          <div class="row items-baseline q-gutter-sm">
            <heb v-if="report.language === 'hebrew'">{{ report.lexeme }}</heb>
            <grk v-else>{{ report.lexeme }}</grk>
            <q-btn v-if="report.lexeme" flat dense round size="sm" icon="volume_up" @click="speakText(report.lexeme)">
              <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
            </q-btn>
            <span v-if="report.transliteration" class="text-subtitle2 text-grey-6">{{ report.transliteration }}</span>
            <span v-if="report.pronunciation" class="text-caption text-grey-6">/{{ report.pronunciation }}/</span>
            <q-space />
            <div class="row items-center q-gutter-xs">
              <q-btn v-if="primaryLexId && formsLexModule" outline dense no-caps color="secondary" :label="store.t('Forms')" @click="openLexModule(formsLexModule, primaryLexId)">
                <q-tooltip>{{ store.t('Concordance grouped by form') }}</q-tooltip>
              </q-btn>
              <q-btn v-if="primaryLexId && booksLexModule" outline dense no-caps color="secondary" :label="store.t('Books')" @click="openLexModule(booksLexModule, primaryLexId)">
                <q-tooltip>{{ store.t('Concordance grouped by book') }}</q-tooltip>
              </q-btn>
              <q-btn v-if="primaryLexId" outline dense no-caps color="secondary" icon="translate" :label="store.t('Lexicon')" @click="openLexicon(primaryLexId)" />
              <q-btn outline dense no-caps color="primary" icon="search" :label="store.t('All Occurrences')" @click="searchAllOccurrences" />
            </div>
          </div>
          <div v-if="report.gloss || report.chineseGloss" class="text-body1 q-mt-xs">
            {{ report.gloss }}<span v-if="report.chineseGloss" class="q-ml-sm text-grey-6">{{ report.chineseGloss }}</span>
          </div>
          <div class="row items-center q-gutter-xs q-mt-sm">
            <q-chip v-if="report.otCount" clickable dense color="primary" text-color="white" @click="searchAllOccurrences">MT: {{ report.otCount }}×</q-chip>
            <q-chip v-if="report.ntCount" clickable dense color="primary" text-color="white" @click="searchAllOccurrences">NT: {{ report.ntCount }}×</q-chip>
            <q-chip v-if="report.lxxCount" clickable dense color="secondary" text-color="dark" @click="searchLxxOccurrences">LXX: {{ report.lxxCount }}×</q-chip>
            <q-chip
              v-for="lid in (report.lexicalIds || [])"
              :key="lid"
              clickable
              dense
              outline
              color="primary"
              @click="openLexicon(lid)"
            >
              {{ lid }}
            </q-chip>
          </div>
        </q-card>

        <!-- Translation Breakdown -->
        <q-card v-if="report.translations?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">{{ store.t('Translation Breakdown') }}</div>
          <div v-for="t in report.translations" :key="t.label" class="row items-center no-wrap q-mb-xs q-gutter-xs">
            <div class="ellipsis" style="width: 150px" :title="t.label">{{ t.label }}</div>
            <q-linear-progress :value="t.percent / 100" color="primary" rounded size="10px" class="col" />
            <div class="text-caption text-right" style="width: 78px">{{ t.count }} ({{ t.percent.toFixed(0) }}%)</div>
          </div>
        </q-card>

        <!-- MT <-> LXX Equivalents -->
        <q-card v-if="report.equivalents?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">
            {{ store.t(report.language === 'hebrew' ? 'LXX Greek Equivalents' : 'MT Hebrew Equivalents') }}
          </div>
          <div class="row q-gutter-xs">
            <q-chip
              v-for="(eq, ei) in report.equivalents"
              :key="ei"
              clickable
              outline
              color="primary"
              @click="eq.lexicalEntry ? loadStudy(eq.lexicalEntry) : loadStudy(eq.lexeme || eq.word)"
            >
              <heb v-if="eq.language === 'hebrew'" style="font-size: 1.15rem; margin-right: 6px">{{ eq.lexeme || eq.word }}</heb>
              <grk v-else style="font-size: 1.15rem; margin-right: 6px">{{ eq.lexeme || eq.word }}</grk>
              <span>{{ eq.gloss ? `${eq.gloss} ` : '' }}({{ eq.count }}×)</span>
            </q-chip>
          </div>
        </q-card>

        <!-- Book Distribution -->
        <q-card v-if="report.books?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">{{ store.t('Book Distribution') }}</div>
          <div
            v-for="bk in report.books"
            :key="bk.book"
            class="row items-center no-wrap q-mb-xs q-gutter-xs cursor-pointer"
            @click="searchInBook(bk.book)"
          >
            <div class="ellipsis text-primary" style="width: 110px">{{ store.bookName(bk.book) }}</div>
            <q-linear-progress :value="maxBookCount ? bk.count / maxBookCount : 0" color="secondary" rounded size="10px" class="col" />
            <div class="text-caption text-right" style="width: 44px">{{ bk.count }}×</div>
          </div>
        </q-card>

        <!-- Morphology Forms -->
        <q-card v-if="report.morphologies?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">{{ store.t('Morphological Forms') }}</div>
          <div
            v-for="m in report.morphologies"
            :key="m.label"
            class="row items-center no-wrap q-mb-xs q-gutter-xs cursor-pointer"
            @click="searchMorphForm(m.label)"
          >
            <div class="ellipsis text-caption text-primary" style="width: 55%" :title="m.label">{{ m.label }}</div>
            <q-linear-progress :value="m.percent / 100" color="primary" rounded size="8px" class="col" />
            <div class="text-caption text-right" style="width: 72px">{{ m.count }} ({{ m.percent.toFixed(0) }}%)</div>
          </div>
        </q-card>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { speakText } from '../../utils/tts'
import { isLXXBible } from '../../composables/lxxHighlight'

interface WordStudyCount { label: string; count: number; percent: number }
interface WordStudyEquivalent { language: 'hebrew' | 'greek'; word: string; lexeme?: string; gloss?: string; lexicalEntry?: string; count: number }
interface WordStudyBookCount { book: number; count: number }
interface WordStudyCandidate { id: string; language: 'hebrew' | 'greek'; lexeme: string; gloss?: string; count: number }
interface WordStudyReport {
  query: string
  lang?: string
  language: 'hebrew' | 'greek' | ''
  lexeme: string
  transliteration?: string
  pronunciation?: string
  gloss?: string
  chineseGloss?: string
  lexicalIds?: string[]
  primaryId?: string
  totalCount: number
  otCount: number
  ntCount: number
  lxxCount: number
  translations: WordStudyCount[]
  morphologies: WordStudyCount[]
  books: WordStudyBookCount[]
  equivalents?: WordStudyEquivalent[]
  candidates?: WordStudyCandidate[]
  missing?: boolean
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

function defaultLang(): 'en' | 'tc' | 'sc' {
  const ui = (store.settings.ui_language || '').toLowerCase()
  if (ui === 'tc') return 'tc'
  if (ui === 'sc') return 'sc'
  return 'en'
}

const inputQuery = ref(props.tab.query || '')
const studyLang = ref<'en' | 'tc' | 'sc'>(defaultLang())
const loading = ref(false)
const report = ref<WordStudyReport | null>(null)
const candidates = ref<WordStudyCandidate[]>([])

const maxBookCount = computed(() => {
  const books = report.value?.books || []
  return books.reduce((m, b) => Math.max(m, b.count), 0)
})

const primaryLexId = computed(() => report.value?.primaryId || report.value?.lexicalIds?.[0] || '')

const isLxxOnly = computed(() => !!report.value && report.value.ntCount === 0 && report.value.otCount === 0 && report.value.lxxCount > 0)

function hasLex(name: string) {
  return (store.resources.lexicons || []).includes(name)
}

const formsLexModule = computed(() => {
  const name = isLxxOnly.value ? 'FormsLXX' : 'Forms'
  return hasLex(name) ? name : ''
})

const booksLexModule = computed(() => {
  const name = isLxxOnly.value ? 'BooksLXX' : 'Books'
  return hasLex(name) ? name : ''
})

function preferredLxxBible() {
  const installed = (store.resources.bibles || []).filter((b) => isLXXBible(b))
  for (const name of ['ABT-LXX', 'ABT-LXX-TC', 'ABT-LXX-SC', 'LXX', 'ARLXX']) {
    if (installed.includes(name)) return name
  }
  return installed[0] || ''
}

async function loadStudy(raw: string, preserveCandidates = false) {
  const q = raw.trim()
  if (!q) return
  inputQuery.value = q
  loading.value = true
  try {
    const res = await callGo<WordStudyReport>('GetWordStudyLang', q, studyLang.value)
    report.value = res
    if (!preserveCandidates) {
      candidates.value = res?.candidates || []
    }
  } catch {
    report.value = null
  } finally {
    loading.value = false
  }
}

function pickCandidate(cand: WordStudyCandidate) {
  void loadStudy(cand.id, true)
}

function onLangChange() {
  const target = report.value?.primaryId || inputQuery.value.trim()
  if (target) void loadStudy(target, candidates.value.length > 1)
}

function openLexicon(id: string) {
  store.openInArea2('Lexicons', { query: id, label: `${store.t('Lexicon')}: ${id}` }, true)
}

function openLexModule(module: string, id: string) {
  if (!module || !id) return
  store.openInArea2('Lexicons', { query: `${module}:::${id}`, label: id }, true)
}

function searchAllOccurrences() {
  const id = report.value?.primaryId || inputQuery.value.trim()
  if (!id) return
  if (isLxxOnly.value) {
    searchLxxOccurrences()
    return
  }
  store.openInArea2('Verses', { query: `All:::${id}|%`, label: `${store.t('Search')}: ${id}` }, true)
}

function searchLxxOccurrences() {
  const id = report.value?.primaryId || inputQuery.value.trim()
  if (!id) return
  const lxx = preferredLxxBible()
  store.openInArea2('Verses', { query: `All:::${id}|%`, bible: lxx || undefined, label: `${store.t('Search')}: ${id} (LXX)` }, true)
}

function searchInBook(bookNo: number) {
  const id = report.value?.primaryId || inputQuery.value.trim()
  if (!id) return
  const bookName = store.bookName(bookNo, true)
  store.openInArea2('Verses', { query: `${bookName}:::${id}|%`, label: `${id} (${bookName})` }, true)
}

function searchMorphForm(morphLabel: string) {
  const id = report.value?.primaryId || inputQuery.value.trim()
  if (!id || !morphLabel) return
  const tags = morphLabel.split(',').map((s) => s.trim()).filter(Boolean)
  if (!tags.length) return
  const parts = [id, ...tags.map((t, i) => (i === 0 ? `${t},%` : `%,${t},%`))]
  const q = parts.join('|')
  const bible = isLxxOnly.value ? preferredLxxBible() : ''
  store.openInArea2('Verses', { query: `All:::${q}`, bible: bible || undefined, label: `${id}: ${tags.slice(0, 2).join(', ')}` }, true)
}

function buildReportText(): string {
  const r = report.value
  if (!r) return ''
  return [
    `Word Study: ${r.lexeme} (${r.primaryId || r.query})`,
    [r.transliteration, r.pronunciation ? `/${r.pronunciation}/` : ''].filter(Boolean).join(' '),
    `Gloss: ${r.gloss || ''}${r.chineseGloss ? ` / ${r.chineseGloss}` : ''}`,
    `Occurrences: MT=${r.otCount}, NT=${r.ntCount}, LXX=${r.lxxCount}`,
    '',
    'Translation Breakdown:',
    ...(r.translations || []).map((t) => `  - ${t.label}: ${t.count} (${t.percent.toFixed(1)}%)`),
    '',
    r.language === 'hebrew' ? 'LXX Greek Equivalents:' : 'MT Hebrew Equivalents:',
    ...(r.equivalents || []).map((e) => `  - ${e.lexeme || e.word} (${e.gloss || ''}): ${e.count}x`),
    '',
    'Book Distribution:',
    ...(r.books || []).map((b) => `  - ${store.bookName(b.book)}: ${b.count}x`),
  ].join('\n')
}

function quoteStudyInChat() {
  const r = report.value
  const text = buildReportText().slice(0, 3000)
  if (!r || !text) return
  store.focusChat({ quotes: [{ label: `${store.t('Word Study')}: ${r.lexeme || r.primaryId || r.query}`, text }] })
}

function quoteStudyInAgents() {
  const r = report.value
  const text = buildReportText().slice(0, 3000)
  if (!r || !text) return
  store.focusAgents({ quotes: [{ label: `${store.t('Word Study')}: ${r.lexeme || r.primaryId || r.query}`, text }] })
}

async function exportReport(fmt: 'txt' | 'docx') {
  const r = report.value
  if (!r) return
  const name = `WordStudy_${r.primaryId || r.query}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, buildReportText())
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(() => props.tab.query, (q) => {
  if (q && q !== inputQuery.value) void loadStudy(q)
})

onMounted(() => {
  if (props.tab.query) void loadStudy(props.tab.query)
})
</script>
