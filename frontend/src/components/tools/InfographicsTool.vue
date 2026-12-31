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
          { label: store.t('Viewer'), value: 'viewer' },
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
        :placeholder="store.t('Search infographics or reference (e.g. Ps 23)')"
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
    </div>

    <!-- Filter bar -->
    <div class="row items-center q-gutter-xs q-px-xs q-py-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
      <q-select
        v-model="bookFilter"
        :options="bookOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 140px; max-width: 200px"
      />
      <q-select
        v-model="groupFilter"
        :options="groupOptions"
        emit-value
        map-options
        dense
        outlined
        style="min-width: 160px; max-width: 240px"
      />
      <q-space />
      <span class="text-caption text-secondary q-pr-xs">{{ filteredItems.length }} {{ store.t('infographics') }}</span>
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
              {{ anchorLabel(item) }} · {{ item.group }}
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
                {{ anchorLabel(item) }} · {{ item.group }}
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </div>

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
            :color="m.priority === 3 ? 'secondary' : 'primary'"
            :text-color="activeItem?.id === m.id ? 'white' : undefined"
            @click="activeItem = m; resetZoom()"
          >
            <span class="ellipsis" style="max-width: 220px">{{ m.title }}</span>
          </q-chip>
        </div>

        <!-- Viewer header + zoom controls -->
        <div v-if="activeItem" class="row items-center q-px-sm q-py-xs q-gutter-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
          <div class="col min-w-0">
            <div class="text-subtitle1 text-weight-medium ellipsis">{{ activeItem.title }}</div>
            <div class="text-caption text-secondary ellipsis">
              {{ anchorLabel(activeItem) }} · {{ activeItem.group }}
              <span v-if="activeItem.brief"> · {{ activeItem.brief }}</span>
            </div>
          </div>
          <q-btn flat dense round size="sm" icon="zoom_out" @click="adjustZoom(-0.25)">
            <q-tooltip>{{ store.t('Zoom out') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense no-caps size="sm" :label="`${Math.round(zoom * 100)}%`" @click="resetZoom">
            <q-tooltip>{{ store.t('Reset zoom') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round size="sm" icon="zoom_in" @click="adjustZoom(0.25)">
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

        <!-- Pan-Zoom Canvas -->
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

        <!-- Anchor verse footer -->
        <div
          v-if="activeItem && activeItem.anchor_text"
          class="q-px-sm q-py-xs text-caption"
          style="border-top: 1px solid rgba(128,128,128,0.2); background: rgba(128,128,128,0.05)"
        >
          <span class="text-weight-bold text-primary q-mr-xs">{{ anchorLabel(activeItem) }}</span>
          <span>{{ activeItem.anchor_text }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface InfographicItem {
  id: string
  sort_order: number
  filename: string
  book: number
  chapter: number
  verse: number
  aspect: string
  layout: string
  group: string
  group_en: string
  title: string
  title_en: string
  brief: string
  anchor_text: string
  refs_summary: string
  image_url: string
  priority?: number
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const mediaUrl = (path: string) => `${store.mediaBaseURL}${path}`

const viewMode = ref<'viewer' | 'gallery'>('viewer')
const query = ref(props.tab.query && !/^\d{3}_\d{3}_\d{3}$/.test(props.tab.query.trim()) ? props.tab.query : '')
const imgLang = ref<'en' | 'tc' | 'sc'>((store.settings.ui_language === 'tc' || store.settings.ui_language === 'sc') ? store.settings.ui_language : 'en')
const items = ref<InfographicItem[]>([])
const syncedMatches = ref<InfographicItem[]>([])
const activeItem = ref<InfographicItem | null>(null)
const loading = ref(false)
const showSidebar = ref(true)
const bookFilter = ref(0)
const groupFilter = ref('')

// Crisp native-resolution Pan & Zoom state (avoids GPU scale() blur on high-DPI PNGs)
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
  const clamped = Math.min(3.5, Math.max(0.5, +next.toFixed(2)))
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
  else setZoomCentered(2.0)
}

function onWheel(ev: WheelEvent) {
  adjustZoom(ev.deltaY < 0 ? 0.25 : -0.25)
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

const bookOptions = computed(() => {
  const opts: { label: string; value: number }[] = [{ label: store.t('All Books'), value: 0 }]
  for (let b = 1; b <= 66; b++) {
    opts.push({ label: store.bookName(b), value: b })
  }
  return opts
})

const groupOptions = computed(() => {
  const seen = new Set<string>()
  const opts: { label: string; value: string }[] = [{ label: store.t('All Categories'), value: '' }]
  for (const it of items.value) {
    if (it.group && !seen.has(it.group)) {
      seen.add(it.group)
      opts.push({ label: it.group, value: it.group })
    }
  }
  return opts
})

const filteredItems = computed(() => {
  return items.value.filter((it) => {
    if (bookFilter.value > 0 && it.book !== bookFilter.value) return false
    if (groupFilter.value && it.group !== groupFilter.value) return false
    return true
  })
})

function anchorLabel(item: InfographicItem) {
  const bname = store.bookName(item.book, true)
  if (!item.chapter) return `${bname} · ${store.t('Book Overview')}`
  return `${bname} ${item.chapter}:${item.verse || 1}`
}

async function loadList() {
  loading.value = true
  try {
    const res = await callGo<InfographicItem[]>('ListInfographics', (query.value || '').trim(), imgLang.value, bookFilter.value)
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
    const hits = (await callGo<InfographicItem[]>('GetInfographicsForPassage', b, c, v || 1, imgLang.value)) || []
    syncedMatches.value = hits
    if (hits.length) {
      activeItem.value = hits[0]
      resetZoom()
    }
  } catch {}
}

function selectItem(item: InfographicItem) {
  activeItem.value = item
  resetZoom()
  if (window.innerWidth < 720) showSidebar.value = false
}

function openItem(item: InfographicItem) {
  activeItem.value = item
  viewMode.value = 'viewer'
  resetZoom()
  if (window.innerWidth < 720) showSidebar.value = false
}

function openInBible(item: InfographicItem) {
  store.openInArea1(store.currentBible, item.book, item.chapter || 1, item.verse || 1)
}

function discussInChat(item: InfographicItem) {
  const label = `${item.title} (${anchorLabel(item)})`
  const text = [item.title, item.brief, item.anchor_text].filter(Boolean).join('\n')
  store.focusChat({ quotes: [{ label, text }] })
}

function discussInAgents(item: InfographicItem) {
  const label = `${item.title} (${anchorLabel(item)})`
  const text = [item.title, item.brief, item.anchor_text].filter(Boolean).join('\n')
  store.focusAgents({ quotes: [{ label, text }] })
}

function downloadImage(item: InfographicItem) {
  const a = document.createElement('a')
  a.href = mediaUrl(item.image_url)
  a.download = `${imgLang.value}_${item.filename}`
  document.body.appendChild(a)
  a.click()
  a.remove()
}

watch(imgLang, async () => {
  await loadList()
  if (syncedMatches.value.length && store.currentBCV.b > 0) {
    const prevId = activeItem.value?.id
    const hits = (await callGo<InfographicItem[]>('GetInfographicsForPassage', store.currentBCV.b, store.currentBCV.c, store.currentBCV.v || 1, imgLang.value)) || []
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
  if (window.innerWidth < 720) showSidebar.value = false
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
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}
.bm-visual-card {
  transition: border-color 0.15s ease, transform 0.15s ease;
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
</style>
