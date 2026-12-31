<template>
  <div class="column full-height no-wrap">
    <!-- Top toolbar -->
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn-toggle
        v-model="viewMode"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('Map'), value: 'viewer' },
          { label: store.t('Gallery'), value: 'gallery' },
        ]"
      />
      <q-input
        v-model="query"
        dense
        outlined
        clearable
        class="col"
        style="min-width: 110px"
        :placeholder="store.t('Search atlas, place, or reference (e.g. Acts 13)')"
        enterkeyhint="search"
        @keydown.enter.prevent="loadList"
        @clear="loadList"
      />
      <q-btn color="primary" dense icon="search" :loading="loading" @click="loadList">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn-toggle
        v-model="imgLang"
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
      <q-btn v-if="viewMode === 'viewer'" flat dense round :icon="showSidebar ? 'menu_open' : 'menu'" @click="showSidebar = !showSidebar">
        <q-tooltip>{{ store.t(showSidebar ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-btn
        v-if="viewMode === 'viewer' && activeItem && activeItem.stops.length"
        flat
        dense
        round
        :color="showStops ? 'primary' : undefined"
        icon="pin_drop"
        @click="showStops = !showStops"
      >
        <q-tooltip>{{ store.t('Key Places & Stops') }}</q-tooltip>
      </q-btn>
    </div>

    <!-- Filter bar -->
    <div class="row items-center q-gutter-xs q-px-xs q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
      <q-select
        v-model="volumeFilter"
        :options="volumeOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 180px; max-width: 280px"
      />
      <q-select
        v-model="bookFilter"
        :options="bookOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 135px; max-width: 195px"
      />
      <q-space />
      <span class="text-caption text-secondary q-pr-xs">{{ filteredItems.length }} {{ store.t('maps') }}</span>
    </div>

    <!-- GALLERY VIEW -->
    <q-scroll-area v-if="viewMode === 'gallery'" class="col q-pa-sm">
      <div class="bm-visual-grid">
        <q-card
          v-for="item in filteredItems"
          :key="item.id"
          flat
          bordered
          class="bm-visual-card cursor-pointer"
          :class="{ 'bm-visual-active': activeItem?.id === item.id }"
          @click="openItem(item)"
        >
          <div class="bm-thumb-box">
            <img :src="mediaUrl(item.image_url)" :alt="item.title" loading="lazy" />
          </div>
          <q-card-section class="q-pa-xs">
            <div class="text-body2 text-weight-medium ellipsis-2-lines">{{ item.title }}</div>
            <div class="text-caption text-secondary ellipsis q-mt-xs">
              {{ item.volume }} · {{ item.stops_count }} {{ store.t('stops') }}
            </div>
          </q-card-section>
        </q-card>
      </div>
      <div v-if="!loading && !filteredItems.length" class="text-grey text-center q-pa-lg">
        {{ store.t('No entries match this filter.') }}
      </div>
    </q-scroll-area>

    <!-- VIEWER VIEW -->
    <div v-else class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showSidebar }" style="min-height: 0">
      <!-- Left map list -->
      <div
        v-show="showSidebar"
        class="column bm-entry-list"
        style="width: 280px; min-width: 200px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)"
      >
        <q-virtual-scroll class="col" :items="filteredItems" :virtual-scroll-item-size="54" v-slot="{ item }">
          <q-item
            clickable
            dense
            :active="activeItem?.id === item.id"
            active-class="bg-primary text-white"
            @click="selectItem(item)"
          >
            <q-item-section>
              <q-item-label lines="1">{{ item.title }}</q-item-label>
              <q-item-label caption lines="1" :class="activeItem?.id === item.id ? 'text-white' : ''">
                {{ item.volume }}
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </div>

      <!-- Center 4K canvas + optional Stops panel -->
      <div class="column col full-height no-wrap" style="min-width: 0">
        <!-- Synced passage strip -->
        <div
          v-if="syncedMatches.length > 1"
          class="row items-center q-gutter-xs q-px-sm q-py-xs"
          style="border-bottom: 1px solid rgba(128,128,128,0.15); overflow-x: auto; flex-wrap: nowrap"
        >
          <span class="text-caption text-secondary no-wrap">{{ store.t('For this passage') }}:</span>
          <q-chip
            v-for="m in syncedMatches"
            :key="m.id"
            clickable
            dense
            :outline="activeItem?.id !== m.id"
            color="primary"
            :text-color="activeItem?.id === m.id ? 'white' : undefined"
            @click="activeItem = m; resetZoom()"
          >
            <span class="ellipsis" style="max-width: 220px">{{ m.title }}</span>
          </q-chip>
        </div>

        <!-- Map header + zoom controls -->
        <div v-if="activeItem" class="row items-center q-px-sm q-py-xs q-gutter-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
          <div class="col min-w-0">
            <div class="text-subtitle1 text-weight-medium ellipsis">{{ activeItem.title }}</div>
            <div class="text-caption text-secondary ellipsis">
              {{ activeItem.volume }} · {{ activeItem.subtitle }}
            </div>
          </div>
          <q-btn flat dense round size="sm" icon="zoom_out" @click="adjustZoom(-0.3)">
            <q-tooltip>{{ store.t('Zoom out') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense no-caps size="sm" :label="`${Math.round(zoom * 100)}%`" @click="resetZoom">
            <q-tooltip>{{ store.t('Reset zoom') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round size="sm" icon="zoom_in" @click="adjustZoom(0.3)">
            <q-tooltip>{{ store.t('Zoom in') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round size="sm" icon="menu_book" @click="openInBible(activeItem)">
            <q-tooltip>{{ store.t('Open in Bible') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round size="sm" icon="chat" color="primary" @click="discussInChat(activeItem)">
            <q-tooltip>{{ store.t('Ask Chat') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round size="sm" icon="smart_toy" color="secondary" @click="discussInAgents(activeItem)">
            <q-tooltip>{{ store.t('Quote in Agents') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round size="sm" icon="download" @click="downloadImage(activeItem)">
            <q-tooltip>{{ store.t('Download') }}</q-tooltip>
          </q-btn>
        </div>

        <!-- Main split: 4K Map + Stops Sidebar -->
        <div class="col row no-wrap bm-atlas-body" style="min-height: 0">
          <div
            v-if="activeItem"
            ref="stageRef"
            class="col bm-canvas-stage"
            :class="{ 'is-zoomed': zoom > 1, 'is-dragging': isDragging }"
            @wheel.prevent="onWheel"
            @pointerdown="onDragStart"
            @pointermove="onDragMove"
            @pointerup="onDragEnd"
            @pointercancel="onDragEnd"
            @dblclick="toggleZoom"
          >
            <img
              :src="mediaUrl(activeItem.image_url)"
              :alt="activeItem.title"
              class="bm-stage-img"
              :style="imgStyle"
              draggable="false"
            />
          </div>
          <div v-else class="col flex flex-center text-grey">
            {{ store.t('Select an entry to view details.') }}
          </div>

          <!-- Key Places & Stops panel -->
          <div
            v-if="activeItem && showStops && activeItem.stops.length"
            class="column bm-stops-panel"
          >
            <div class="q-px-sm q-py-xs text-subtitle2 text-primary" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
              {{ activeItem.sidebar_title || store.t('Key Places & Stops') }}
            </div>
            <q-scroll-area class="col q-pa-xs">
              <q-card v-for="st in activeItem.stops" :key="`${st.num}-${st.name}`" flat bordered class="q-mb-xs">
                <q-card-section class="q-pa-xs">
                  <div class="row items-center no-wrap q-gutter-xs">
                    <q-badge color="primary" rounded>{{ st.num }}</q-badge>
                    <div class="text-body2 text-weight-medium col ellipsis">{{ st.name }}</div>
                    <q-btn
                      v-if="st.bl_id"
                      flat
                      dense
                      round
                      size="xs"
                      icon="place"
                      color="secondary"
                      @click="openLocation(st)"
                    >
                      <q-tooltip>{{ store.t('Open in Locations') }} ({{ st.bl_id }})</q-tooltip>
                    </q-btn>
                  </div>
                  <div v-if="st.note" class="text-caption text-secondary q-mt-xs">{{ st.note }}</div>
                  <div v-if="st.refs && st.refs.length" class="row q-gutter-xs q-mt-xs">
                    <q-chip
                      v-for="(r, rIdx) in st.refs"
                      :key="rIdx"
                      clickable
                      dense
                      outline
                      size="sm"
                      color="primary"
                      icon="menu_book"
                      @click="store.openInArea1(store.currentBible, r.b, r.c, r.v)"
                    >
                      {{ r.label }}
                    </q-chip>
                  </div>
                </q-card-section>
              </q-card>
            </q-scroll-area>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface AtlasStopRef {
  b: number
  c: number
  v: number
  label: string
}

interface AtlasStop {
  num: number
  name: string
  note: string
  bl_id: string
  refs: AtlasStopRef[]
}

interface AtlasItem {
  id: string
  sort_order: number
  filename: string
  volume: string
  volume_en: string
  book: number
  chapter: number
  verse: number
  stops_count: number
  title: string
  title_en: string
  subtitle: string
  sidebar_title: string
  stops: AtlasStop[]
  image_url: string
  priority?: number
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const mediaUrl = (path: string) => `${store.mediaBaseURL}${path}`

const viewMode = ref<'viewer' | 'gallery'>('viewer')
const query = ref(props.tab.query && !/^\d{3}_\d{3}_\d{3}$/.test(props.tab.query.trim()) ? props.tab.query : '')
const imgLang = ref<'en' | 'tc' | 'sc'>((store.settings.ui_language === 'tc' || store.settings.ui_language === 'sc') ? store.settings.ui_language : 'en')
const items = ref<AtlasItem[]>([])
const syncedMatches = ref<AtlasItem[]>([])
const activeItem = ref<AtlasItem | null>(null)
const loading = ref(false)
const showSidebar = ref(true)
const showStops = ref(true)
const volumeFilter = ref('')
const bookFilter = ref(0)

// Crisp native-resolution Pan & Zoom state (avoids GPU scale() blur on 4K PNGs)
const stageRef = ref<HTMLElement | null>(null)
const zoom = ref(1)
const isDragging = ref(false)
let startX = 0
let startY = 0
let startScrollLeft = 0
let startScrollTop = 0

const imgStyle = computed(() => {
  if (zoom.value <= 1) {
    return {
      maxWidth: '100%',
      maxHeight: '100%',
      width: zoom.value < 1 ? `${Math.round(zoom.value * 100)}%` : 'auto',
      height: 'auto',
      cursor: 'zoom-in',
    }
  }
  return {
    width: `${Math.round(zoom.value * 100)}%`,
    maxWidth: 'none',
    maxHeight: 'none',
    height: 'auto',
    cursor: isDragging.value ? 'grabbing' : 'grab',
  }
})

function resetZoom() {
  zoom.value = 1
  if (stageRef.value) {
    stageRef.value.scrollLeft = 0
    stageRef.value.scrollTop = 0
  }
}

function setZoomCentered(next: number) {
  const clamped = Math.min(4.0, Math.max(0.5, +next.toFixed(2)))
  const el = stageRef.value
  if (!el) {
    zoom.value = clamped
    return
  }
  const prev = zoom.value
  const cx = (el.scrollLeft + el.clientWidth / 2) / Math.max(1, el.scrollWidth)
  const cy = (el.scrollTop + el.clientHeight / 2) / Math.max(1, el.scrollHeight)
  zoom.value = clamped
  if (clamped !== prev) {
    requestAnimationFrame(() => {
      if (!stageRef.value) return
      stageRef.value.scrollLeft = Math.max(0, cx * stageRef.value.scrollWidth - stageRef.value.clientWidth / 2)
      stageRef.value.scrollTop = Math.max(0, cy * stageRef.value.scrollHeight - stageRef.value.clientHeight / 2)
    })
  }
}

function adjustZoom(delta: number) {
  setZoomCentered(zoom.value + delta)
}

function toggleZoom() {
  if (zoom.value > 1.05) resetZoom()
  else setZoomCentered(2.5)
}

function onWheel(ev: WheelEvent) {
  adjustZoom(ev.deltaY < 0 ? 0.3 : -0.3)
}

function onDragStart(ev: PointerEvent) {
  if (zoom.value <= 1 || !stageRef.value || ev.pointerType === 'touch') return
  isDragging.value = true
  startX = ev.clientX
  startY = ev.clientY
  startScrollLeft = stageRef.value.scrollLeft
  startScrollTop = stageRef.value.scrollTop
  stageRef.value.setPointerCapture?.(ev.pointerId)
}

function onDragMove(ev: PointerEvent) {
  if (!isDragging.value || !stageRef.value) return
  stageRef.value.scrollLeft = startScrollLeft - (ev.clientX - startX)
  stageRef.value.scrollTop = startScrollTop - (ev.clientY - startY)
}

function onDragEnd() {
  isDragging.value = false
}

const volumeOptions = computed(() => {
  const seen = new Set<string>()
  const opts: { label: string; value: string }[] = [{ label: store.t('All Volumes'), value: '' }]
  for (const it of items.value) {
    if (it.volume && !seen.has(it.volume)) {
      seen.add(it.volume)
      opts.push({ label: it.volume, value: it.volume })
    }
  }
  return opts
})

const bookOptions = computed(() => {
  const opts: { label: string; value: number }[] = [{ label: store.t('All Books'), value: 0 }]
  for (let b = 1; b <= 66; b++) {
    opts.push({ label: store.bookName(b), value: b })
  }
  return opts
})

const filteredItems = computed(() => {
  return items.value.filter((it) => {
    if (volumeFilter.value && it.volume !== volumeFilter.value) return false
    if (bookFilter.value > 0 && it.book !== bookFilter.value) return false
    return true
  })
})

async function loadList() {
  loading.value = true
  try {
    const res = await callGo<AtlasItem[]>('ListAtlasMaps', (query.value || '').trim(), imgLang.value, bookFilter.value)
    items.value = res || []
    if (activeItem.value) {
      const updated = items.value.find((it) => it.id === activeItem.value?.id)
      if (updated) activeItem.value = updated
    }
  } finally {
    loading.value = false
  }
}

async function syncWithBCV(b: number, c: number, v: number) {
  if (!b || !c) return
  try {
    const hits = (await callGo<AtlasItem[]>('GetAtlasForPassage', b, c, v || 1, imgLang.value)) || []
    syncedMatches.value = hits
    if (hits.length) {
      activeItem.value = hits[0]
      resetZoom()
    }
  } catch {}
}

function selectItem(item: AtlasItem) {
  activeItem.value = item
  resetZoom()
  if (window.innerWidth < 720) showSidebar.value = false
}

function openItem(item: AtlasItem) {
  activeItem.value = item
  viewMode.value = 'viewer'
  resetZoom()
  if (window.innerWidth < 720) showSidebar.value = false
}

function openInBible(item: AtlasItem) {
  store.openInArea1(store.currentBible, item.book, item.chapter || 1, item.verse || 1)
}

function buildAtlasQuote(item: AtlasItem) {
  const label = `${store.t('Atlas')}: ${item.title}`
  const stopsText = (item.stops || []).map((s) => `${s.num}. ${s.name}${s.note ? ` — ${s.note}` : ''}`).join('\n')
  const text = [item.title, item.subtitle, item.volume, stopsText].filter(Boolean).join('\n')
  return { label, text }
}

function discussInChat(item: AtlasItem) {
  store.focusChat({ quotes: [buildAtlasQuote(item)] })
}

function discussInAgents(item: AtlasItem) {
  store.focusAgents({ quotes: [buildAtlasQuote(item)] })
}

function openLocation(st: AtlasStop) {
  if (!st.bl_id) return
  store.openInArea2('Encyclopedias', { query: st.bl_id, label: st.name || st.bl_id }, true)
}

function downloadImage(item: AtlasItem) {
  const a = document.createElement('a')
  a.href = mediaUrl(item.image_url)
  a.download = `atlas_${imgLang.value}_${item.filename}`
  document.body.appendChild(a)
  a.click()
  a.remove()
}

watch(imgLang, async () => {
  await loadList()
  if (syncedMatches.value.length && store.currentBCV.b > 0) {
    const prevId = activeItem.value?.id
    const hits = (await callGo<AtlasItem[]>('GetAtlasForPassage', store.currentBCV.b, store.currentBCV.c, store.currentBCV.v || 1, imgLang.value)) || []
    syncedMatches.value = hits
    if (prevId) {
      const m = hits.find((h) => h.id === prevId) || items.value.find((it) => it.id === prevId)
      if (m) activeItem.value = m
    }
  }
})

watch(bookFilter, () => { void loadList() })

watch(() => store.settings.ui_language, async (lang) => {
  if (lang === 'tc' || lang === 'sc' || lang === 'en') imgLang.value = lang
  await loadList()
})

watch(() => props.tab.query, async (q) => {
  const trimmed = (q || '').trim()
  if (!trimmed) return
  if (/^\d{3}_\d{3}_\d{3}$/.test(trimmed)) {
    const found = items.value.find((it) => it.id === trimmed)
    if (found) {
      openItem(found)
      return
    }
  }
  query.value = trimmed
  await loadList()
  if (filteredItems.value.length) openItem(filteredItems.value[0])
})

watch(
  () => `${store.currentBCV.b}.${store.currentBCV.c}.${store.currentBCV.v}`,
  () => {
    if (!store.syncScrollEnabled) return
    void syncWithBCV(store.currentBCV.b, store.currentBCV.c, store.currentBCV.v)
  }
)

onMounted(async () => {
  if (window.innerWidth < 960) {
    showSidebar.value = false
    showStops.value = false
  }
  await loadList()
  const q = (props.tab.query || '').trim()
  if (/^\d{3}_\d{3}_\d{3}$/.test(q)) {
    const found = items.value.find((it) => it.id === q)
    if (found) {
      activeItem.value = found
      return
    }
  }
  if (props.tab.b && props.tab.c) {
    await syncWithBCV(props.tab.b, props.tab.c, props.tab.v || 1)
  } else if (store.syncScrollEnabled && store.currentBCV.b > 0) {
    await syncWithBCV(store.currentBCV.b, store.currentBCV.c, store.currentBCV.v)
  } else if (filteredItems.value.length) {
    activeItem.value = filteredItems.value[0]
  }
})
</script>

<style scoped>
.bm-visual-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}
.bm-visual-card {
  transition: border-color 0.15s ease;
}
.bm-visual-card:hover {
  border-color: var(--q-primary);
}
.bm-visual-active {
  border-color: var(--q-primary);
  box-shadow: 0 0 0 1px var(--q-primary);
}
.bm-thumb-box {
  background: #11141b;
  height: 150px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.bm-thumb-box img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
}
.bm-canvas-stage {
  background: #11141b;
  overflow: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  user-select: none;
  -webkit-overflow-scrolling: touch;
}
.bm-canvas-stage.is-zoomed {
  align-items: flex-start;
  justify-content: flex-start;
}
.bm-stage-img {
  display: block;
  object-fit: contain;
}
.bm-stops-panel {
  width: 280px;
  min-width: 220px;
  border-left: 1px solid rgba(128, 128, 128, 0.25);
  min-height: 0;
}
@media (max-width: 900px) {
  .bm-atlas-body {
    flex-direction: column;
  }
  .bm-stops-panel {
    width: 100%;
    height: 42%;
    border-left: none;
    border-top: 1px solid rgba(128, 128, 128, 0.25);
  }
}
</style>
