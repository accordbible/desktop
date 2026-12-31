<template>
  <div class="column full-height no-wrap">
    <!-- Section tabs -->
    <q-tabs
      v-model="activeTab"
      dense
      no-caps
      inline-label
      outside-arrows
      mobile-arrows
      active-color="primary"
      indicator-color="primary"
      class="bm-minimal-hide"
      style="border-bottom: 1px solid rgba(128,128,128,0.2)"
      @update:model-value="onTabChange"
    >
      <q-tab name="prayer" icon="volunteer_activism" :label="store.t('Prayers')" />
      <q-tab name="miracle" icon="auto_awesome" :label="store.t('Miracles')" />
      <q-tab name="parable" icon="menu_book" :label="store.t('Parables')" />
      <q-tab name="prophecy" icon="stars" :label="store.t('Messianic Prophecies')" />
      <q-tab name="divine_name" icon="badge" :label="store.t('Divine Names')" />
      <q-tab name="structure" icon="account_tree" :label="store.t('Covenants & Feasts')" />
      <q-tab name="speech" icon="record_voice_over" :label="store.t('Direct Speech')" />
    </q-tabs>

    <!-- Search & Action toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="query"
        dense
        outlined
        clearable
        class="col"
        style="min-width: 110px"
        :placeholder="store.t(isSpeech ? 'Search speaker, addressee, speech, or reference' : 'Search list or Bible reference (e.g. Luke 15)')"
        enterkeyhint="search"
        @keydown.enter.prevent="loadCurrent"
        @clear="loadCurrent"
      />
      <q-btn color="primary" dense icon="search" :loading="loading" @click="loadCurrent">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="!isSpeech" flat dense round :icon="showEntries ? 'menu_open' : 'menu'" @click="showEntries = !showEntries">
        <q-tooltip>{{ store.t(showEntries ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :disable="!canCopy" @click="copyActive">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="chat" color="primary" :disable="!canCopy" @click="quoteActiveInChat">
        <q-tooltip>{{ store.t('Ask Chat') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="smart_toy" color="secondary" :disable="!canCopy" @click="quoteActiveInAgents">
        <q-tooltip>{{ store.t('Quote in Agents') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" :disable="!canCopy">
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportActive('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportActive('docx')"><q-item-section>DOCX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Filter strip -->
    <div class="row items-center q-gutter-xs q-px-xs q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
      <template v-if="isSpeech">
        <q-select
          v-model="speechSpeaker"
          :options="speakerOptions"
          emit-value
          map-options
          dense
          outlined
          style="min-width: 150px; max-width: 220px"
          @update:model-value="loadSpeech"
        />
        <q-select
          v-model="speechGenre"
          :options="genreOptions"
          emit-value
          map-options
          dense
          outlined
          style="min-width: 140px; max-width: 200px"
          @update:model-value="loadSpeech"
        />
        <q-toggle
          v-model="speechChapterOnly"
          dense
          :label="`${store.t('This Chapter')} (${store.bookName(props.tab.b, true)} ${props.tab.c})`"
          @update:model-value="loadSpeech"
        />
        <q-space />
        <span class="text-caption text-secondary q-pr-xs">{{ speechItems.length }} {{ store.t('entries') }}</span>
      </template>
      <template v-else>
        <q-select
          v-if="categoryOptions.length > 2"
          v-model="categoryFilter"
          :options="categoryOptions"
          emit-value
          map-options
          dense
          outlined
          style="min-width: 160px; max-width: 240px"
        />
        <q-space />
        <span class="text-caption text-secondary q-pr-xs">{{ filteredTaxonomies.length }} {{ store.t('entries') }}</span>
      </template>
    </div>

    <!-- Direct Speech View -->
    <div v-if="isSpeech" class="col column no-wrap" style="min-height: 0">
      <q-scroll-area class="col">
        <div v-if="loading" class="text-center q-pa-lg"><q-spinner color="primary" size="32px" /></div>
        <div v-else-if="!speechItems.length" class="text-grey text-center q-pa-lg">
          {{ store.t('No entries found for this category.') }}
        </div>
        <div v-else class="q-pa-sm q-gutter-sm">
          <q-card v-for="s in speechItems" :key="s.id" flat bordered>
            <q-card-section class="q-py-xs q-px-sm">
              <div class="row items-center q-gutter-xs q-mb-xs">
                <q-chip
                  dense
                  clickable
                  color="primary"
                  text-color="white"
                  icon="menu_book"
                  @click="store.openInArea1(store.currentBible, s.b, s.c, s.start_verse)"
                >
                  {{ s.ref }}
                </q-chip>
                <span class="text-subtitle2 text-weight-medium">{{ s.speaker || store.t('Unspecified') }}</span>
                <span v-if="s.addressee" class="text-caption text-secondary">→ {{ s.addressee }}</span>
                <q-badge v-if="s.speech_genre" outline color="teal">{{ s.speech_genre.replace(/_/g, ' ') }}</q-badge>
                <q-space />
                <q-btn
                  v-if="s.abe_id"
                  flat
                  dense
                  no-caps
                  size="sm"
                  color="primary"
                  icon="school"
                  :label="store.t('Encyclopedia')"
                  @click="openEncyclopedia(s.abe_id, s.speaker)"
                />
              </div>
              <div class="text-body2 bm-speech-quote">“{{ s.speech_text }}”</div>
            </q-card-section>
          </q-card>
        </div>
      </q-scroll-area>
    </div>

    <!-- Curated Taxonomies Master-Detail -->
    <div v-else class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showEntries }" style="min-height: 0">
      <div
        v-show="showEntries"
        class="column bm-entry-list"
        style="width: 290px; min-width: 210px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)"
      >
        <q-virtual-scroll class="col" :items="filteredTaxonomies" :virtual-scroll-item-size="54" v-slot="{ item }">
          <q-item
            clickable
            dense
            :active="item.id === activeItem?.id"
            active-class="bg-primary text-white"
            @click="selectItem(item)"
          >
            <q-item-section>
              <q-item-label lines="1">{{ item.title }}</q-item-label>
              <q-item-label caption lines="1" :class="item.id === activeItem?.id ? 'text-white' : ''">
                {{ item.ref }}<template v-if="item.ref2"> → {{ item.ref2 }}</template>
                <template v-if="item.category && item.kind !== 'prophecy'"> · {{ item.category }}</template>
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </div>

      <div class="column col full-height no-wrap" style="min-width: 0">
        <q-scroll-area class="col">
          <div v-if="activeItem" class="q-pa-md q-gutter-md">
            <!-- Header -->
            <div class="row items-center q-gutter-xs">
              <div class="text-h6 text-weight-medium">{{ activeItem.title }}</div>
              <q-badge v-if="activeItem.category" color="primary">{{ activeItem.category }}</q-badge>
              <q-space />
              <q-chip
                dense
                clickable
                color="primary"
                text-color="white"
                icon="menu_book"
                @click="store.openInArea1(store.currentBible, activeItem.b, activeItem.c, activeItem.v)"
              >
                {{ activeItem.passage_ref || activeItem.ref }}
              </q-chip>
              <q-chip
                v-if="activeItem.ref2"
                dense
                clickable
                color="teal"
                text-color="white"
                icon="menu_book"
                @click="store.openInArea1(store.currentBible, activeItem.b2 || 40, activeItem.c2 || 1, activeItem.v2 || 1)"
              >
                {{ activeItem.ref2 }}
              </q-chip>
            </div>

            <!-- Action Pills (Atlas / Infographics / MT vs. LXX) -->
            <div v-if="activeItem.atlas_map || activeItem.infographic || activeItem.kind === 'prophecy'" class="row items-center q-gutter-xs">
              <q-btn
                v-if="activeItem.atlas_map"
                outline
                dense
                no-caps
                size="sm"
                color="teal"
                icon="public"
                :label="store.t('Open Atlas Map')"
                @click="openAtlas(activeItem)"
              />
              <q-btn
                v-if="activeItem.infographic"
                outline
                dense
                no-caps
                size="sm"
                color="purple"
                icon="auto_awesome_mosaic"
                :label="store.t('Open Infographic')"
                @click="openInfographic(activeItem)"
              />
              <q-btn
                v-if="activeItem.kind === 'prophecy'"
                outline
                dense
                no-caps
                size="sm"
                color="primary"
                icon="compare"
                :label="store.t('Compare MT vs. LXX')"
                @click="openMTvsLXX(activeItem)"
              />
            </div>

            <!-- Divine Names Original Language Header -->
            <q-card v-if="activeItem.kind === 'divine_name' && (activeItem.original_text || activeItem.transliteration)" flat bordered>
              <q-card-section class="q-py-sm row items-center q-gutter-md">
                <div v-if="activeItem.original_text" class="text-h5 text-primary">{{ activeItem.original_text }}</div>
                <div v-if="activeItem.transliteration" class="text-subtitle1 text-italic text-secondary">{{ activeItem.transliteration }}</div>
              </q-card-section>
            </q-card>

            <!-- Messianic Prophecies: 3-column OT MT | OT LXX | NT Fulfillment -->
            <template v-if="activeItem.kind === 'prophecy'">
              <q-card v-if="activeItem.summary" flat bordered>
                <q-card-section class="q-py-sm">
                  <div class="text-caption text-weight-bold text-primary">{{ store.t('Fulfillment Summary') }}</div>
                  <div class="text-body2 q-mt-xs">{{ activeItem.summary }}</div>
                </q-card-section>
              </q-card>
              <div class="bm-tax-cols-3">
                <q-card flat bordered>
                  <q-card-section class="q-py-xs q-px-sm bm-tax-head text-subtitle2 text-deep-orange">
                    {{ store.t('OT Masoretic (MT)') }} · {{ activeItem.ref }}
                  </q-card-section>
                  <q-separator />
                  <q-card-section class="text-body2">{{ activeItem.text }}</q-card-section>
                </q-card>
                <q-card flat bordered>
                  <q-card-section class="q-py-xs q-px-sm bm-tax-head text-subtitle2 text-teal">
                    {{ store.t('OT Septuagint (LXX)') }}
                  </q-card-section>
                  <q-separator />
                  <q-card-section class="text-body2">{{ activeItem.ot_lxx_text }}</q-card-section>
                </q-card>
                <q-card flat bordered>
                  <q-card-section class="q-py-xs q-px-sm bm-tax-head text-subtitle2 text-primary">
                    {{ store.t('New Testament (ABT)') }} · {{ activeItem.ref2 }}
                  </q-card-section>
                  <q-separator />
                  <q-card-section class="text-body2">{{ activeItem.nt_text }}</q-card-section>
                </q-card>
              </div>
            </template>

            <!-- Structured Metadata Fields for Other Kinds -->
            <template v-else>
              <q-card flat bordered>
                <q-list dense separator>
                  <q-item v-if="activeItem.speaker">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Speaker') }}</q-item-section>
                    <q-item-section>{{ activeItem.speaker }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.agent">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Agent') }}</q-item-section>
                    <q-item-section>{{ activeItem.agent }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.location">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Location') }}</q-item-section>
                    <q-item-section>{{ activeItem.location }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.setting">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Setting') }}</q-item-section>
                    <q-item-section>{{ activeItem.setting }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.petition">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Petition') }}</q-item-section>
                    <q-item-section>{{ activeItem.petition }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.outcome">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Outcome') }}</q-item-section>
                    <q-item-section>{{ activeItem.outcome }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.teaching">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Core Teaching') }}</q-item-section>
                    <q-item-section>{{ activeItem.teaching }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.meaning">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Meaning') }}</q-item-section>
                    <q-item-section>{{ activeItem.meaning }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.detail">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Details') }}</q-item-section>
                    <q-item-section>{{ activeItem.detail }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.fulfillment">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Fulfillment') }}</q-item-section>
                    <q-item-section>{{ activeItem.fulfillment }}</q-item-section>
                  </q-item>
                  <q-item v-if="activeItem.parallels">
                    <q-item-section side class="text-weight-bold" style="min-width: 110px">{{ store.t('Parallels') }}</q-item-section>
                    <q-item-section>{{ activeItem.parallels }}</q-item-section>
                  </q-item>
                </q-list>
              </q-card>

              <q-card v-if="activeItem.text" flat bordered>
                <q-card-section class="q-py-xs q-px-sm bm-tax-head text-caption text-weight-bold text-primary">
                  {{ activeItem.ref }} (ABT)
                </q-card-section>
                <q-separator />
                <q-card-section class="text-body2" style="line-height: 1.6">{{ activeItem.text }}</q-card-section>
              </q-card>
            </template>
          </div>
          <div v-else-if="!loading" class="text-grey text-center q-pa-lg">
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

interface TaxonomyItem {
  id: string
  kind: string
  sort_order: number
  b: number
  c: number
  v: number
  b2?: number
  c2?: number
  v2?: number
  category: string
  title: string
  ref: string
  ref2?: string
  passage_ref?: string
  speaker?: string
  setting?: string
  petition?: string
  outcome?: string
  agent?: string
  location?: string
  parallels?: string
  atlas_map?: string
  infographic?: string
  teaching?: string
  summary?: string
  detail?: string
  fulfillment?: string
  original_text?: string
  transliteration?: string
  meaning?: string
  text?: string
  ot_lxx_text?: string
  nt_text?: string
}

interface DirectSpeechItem {
  id: string
  b: number
  c: number
  start_verse: number
  end_verse: number
  ref: string
  speaker: string
  speaker_en: string
  addressee: string
  speech_genre: string
  abe_id?: string
  is_clean_speaker: boolean
  speech_text: string
}

interface DirectSpeechFacet {
  value: string
  label: string
  count: number
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

function kindFromId(raw: string): string {
  const s = (raw || '').trim().toUpperCase()
  if (s.startsWith('PRY_')) return 'prayer'
  if (s.startsWith('MIR_')) return 'miracle'
  if (s.startsWith('PAR_')) return 'parable'
  if (s.startsWith('PRO_')) return 'prophecy'
  if (s.startsWith('NAM_')) return 'divine_name'
  if (s.startsWith('STR_')) return 'structure'
  if (s.startsWith('SPEECH')) return 'speech'
  return ''
}

const activeTab = ref(kindFromId(props.tab.query || '') || 'miracle')
const isSpeech = computed(() => activeTab.value === 'speech')
const query = ref(kindFromId(props.tab.query || '') ? '' : (props.tab.query || ''))
const loading = ref(false)
const showEntries = ref(true)

const taxItems = ref<TaxonomyItem[]>([])
const activeItem = ref<TaxonomyItem | null>(null)
const categoryFilter = ref('')

const speechItems = ref<DirectSpeechItem[]>([])
const speechSpeaker = ref('')
const speechGenre = ref('')
const speechChapterOnly = ref(false)
const facets = ref<{ speakers: DirectSpeechFacet[]; genres: DirectSpeechFacet[]; total: number }>({
  speakers: [],
  genres: [],
  total: 0,
})

const categoryOptions = computed(() => {
  const seen = new Set<string>()
  const opts: { label: string; value: string }[] = [{ label: store.t('All Categories'), value: '' }]
  for (const it of taxItems.value) {
    if (it.category && !seen.has(it.category)) {
      seen.add(it.category)
      opts.push({ label: it.category, value: it.category })
    }
  }
  return opts
})

const filteredTaxonomies = computed(() => {
  if (!categoryFilter.value) return taxItems.value
  return taxItems.value.filter((it) => it.category === categoryFilter.value)
})

const speakerOptions = computed(() => [
  { label: store.t('All Speakers'), value: '' },
  ...facets.value.speakers.map((s) => ({ label: `${s.label} (${s.count})`, value: s.value })),
])

const genreOptions = computed(() => [
  { label: store.t('All Genres'), value: '' },
  ...facets.value.genres.map((g) => ({ label: `${g.label.replace(/_/g, ' ')} (${g.count})`, value: g.value })),
])

const canCopy = computed(() => (isSpeech.value ? speechItems.value.length > 0 : !!activeItem.value))

function selectItem(item: TaxonomyItem) {
  if (window.innerWidth < 720) showEntries.value = false
  activeItem.value = item
}

async function loadTaxonomies(preferId = '') {
  loading.value = true
  try {
    const res = await callGo<TaxonomyItem[]>('ListTaxonomies', activeTab.value, (query.value || '').trim())
    taxItems.value = res || []
    if (preferId) {
      const hit = taxItems.value.find((x) => x.id.toUpperCase() === preferId.toUpperCase())
      if (hit) {
        activeItem.value = hit
        return
      }
    }
    if (activeItem.value) {
      const same = taxItems.value.find((x) => x.id === activeItem.value?.id)
      if (same) {
        activeItem.value = same
        return
      }
    }
    activeItem.value = filteredTaxonomies.value[0] || null
  } finally {
    loading.value = false
  }
}

async function loadFacets() {
  const res = await callGo<{ speakers: DirectSpeechFacet[]; genres: DirectSpeechFacet[]; total: number }>('GetDirectSpeechFacets')
  if (res) facets.value = res
}

async function loadSpeech() {
  loading.value = true
  try {
    const b = speechChapterOnly.value ? props.tab.b : 0
    const c = speechChapterOnly.value ? props.tab.c : 0
    const res = await callGo<DirectSpeechItem[]>(
      'ListDirectSpeech',
      speechSpeaker.value,
      speechGenre.value,
      (query.value || '').trim(),
      b,
      c,
      200,
    )
    speechItems.value = res || []
  } finally {
    loading.value = false
  }
}

async function loadCurrent() {
  if (isSpeech.value) {
    await loadSpeech()
  } else {
    await loadTaxonomies()
  }
}

async function onTabChange() {
  categoryFilter.value = ''
  if (isSpeech.value) {
    if (!facets.value.speakers.length) await loadFacets()
    await loadSpeech()
  } else {
    await loadTaxonomies()
  }
}

function openAtlas(item: TaxonomyItem) {
  store.openInArea2('Atlas', { b: item.b, c: item.c, v: item.v, query: item.atlas_map || '', label: `${store.t('Atlas')}: ${item.title}` }, true)
}

function openInfographic(item: TaxonomyItem) {
  store.openInArea2('Infographics', { b: item.b, c: item.c, v: item.v, query: item.infographic || '', label: `${store.t('Infographics')}: ${item.title}` }, true)
}

function openMTvsLXX(item: TaxonomyItem) {
  store.openInArea2('CompareChapter', { b: item.b, c: item.c, v: item.v, query: 'MT-LXX', label: `MT vs. LXX · ${item.ref}` }, true)
}

function openEncyclopedia(abeId: string, label: string) {
  store.openInArea2('Encyclopedias', { query: abeId, label: label || abeId }, true)
}

function formatActiveText(): string {
  if (isSpeech.value) {
    return speechItems.value
      .map((s) => `[${s.ref}] ${s.speaker}${s.addressee ? ` → ${s.addressee}` : ''} (${s.speech_genre})\n“${s.speech_text}”`)
      .join('\n\n')
  }
  const it = activeItem.value
  if (!it) return ''
  const lines = [`# ${it.title} (${it.ref}${it.ref2 ? ` → ${it.ref2}` : ''})`]
  if (it.speaker) lines.push(`${store.t('Speaker')}: ${it.speaker}`)
  if (it.agent) lines.push(`${store.t('Agent')}: ${it.agent}`)
  if (it.location) lines.push(`${store.t('Location')}: ${it.location}`)
  if (it.setting) lines.push(`${store.t('Setting')}: ${it.setting}`)
  if (it.petition) lines.push(`${store.t('Petition')}: ${it.petition}`)
  if (it.outcome) lines.push(`${store.t('Outcome')}: ${it.outcome}`)
  if (it.teaching) lines.push(`${store.t('Core Teaching')}: ${it.teaching}`)
  if (it.original_text) lines.push(`${it.original_text} (${it.transliteration || ''})`)
  if (it.meaning) lines.push(`${store.t('Meaning')}: ${it.meaning}`)
  if (it.detail) lines.push(`${store.t('Details')}: ${it.detail}`)
  if (it.fulfillment) lines.push(`${store.t('Fulfillment')}: ${it.fulfillment}`)
  if (it.summary) lines.push(`${store.t('Fulfillment Summary')}: ${it.summary}`)
  if (it.text) lines.push('', it.text)
  if (it.ot_lxx_text) lines.push('', `LXX: ${it.ot_lxx_text}`)
  if (it.nt_text) lines.push('', `NT: ${it.nt_text}`)
  return lines.join('\n')
}

async function copyActive() {
  const txt = formatActiveText()
  if (!txt) return
  await navigator.clipboard.writeText(txt)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

function buildListQuote() {
  const text = formatActiveText().slice(0, 3000)
  if (!text) return null
  const label = isSpeech.value
    ? `${store.t('Direct Speech')}`
    : `${store.t('Bible Lists')}: ${activeItem.value?.title || ''}`
  return { label, text }
}

function quoteActiveInChat() {
  const q = buildListQuote()
  if (q) store.focusChat({ quotes: [q] })
}

function quoteActiveInAgents() {
  const q = buildListQuote()
  if (q) store.focusAgents({ quotes: [q] })
}

async function exportActive(fmt: 'txt' | 'docx') {
  const txt = formatActiveText()
  if (!txt) return
  const name = `BibleLists_${activeTab.value}_${activeItem.value?.id || 'list'}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, txt)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(() => props.tab.query, async (q) => {
  const trimmed = (q || '').trim()
  if (!trimmed) return
  const k = kindFromId(trimmed)
  if (k === 'speech') {
    activeTab.value = 'speech'
    speechChapterOnly.value = true
    if (!facets.value.speakers.length) await loadFacets()
    await loadSpeech()
    return
  }
  if (k) {
    activeTab.value = k
    query.value = ''
    await loadTaxonomies(trimmed)
    return
  }
  query.value = trimmed
  await loadCurrent()
})

watch(() => [props.tab.b, props.tab.c], async () => {
  if (isSpeech.value && speechChapterOnly.value) {
    await loadSpeech()
  }
})

watch(() => store.settings.ui_language, async () => {
  if (isSpeech.value) {
    await loadFacets()
    await loadSpeech()
  } else {
    await loadTaxonomies(activeItem.value?.id || '')
  }
})

onMounted(async () => {
  if (window.innerWidth < 720) showEntries.value = false
  const q = (props.tab.query || '').trim()
  const k = kindFromId(q)
  if (k === 'speech') {
    activeTab.value = 'speech'
    speechChapterOnly.value = true
    await loadFacets()
    await loadSpeech()
  } else if (k) {
    activeTab.value = k
    await loadTaxonomies(q)
  } else {
    await loadTaxonomies()
  }
})
</script>

<style scoped>
.bm-tax-cols-3 {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
@media (max-width: 900px) {
  .bm-tax-cols-3 {
    grid-template-columns: 1fr;
  }
}
.bm-tax-head {
  background: rgba(128, 128, 128, 0.06);
}
.bm-speech-quote {
  line-height: 1.55;
  padding-left: 8px;
  border-left: 2px solid rgba(128, 128, 128, 0.35);
}
</style>
