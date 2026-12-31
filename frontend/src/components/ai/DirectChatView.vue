<template>
  <div class="column full-height no-wrap bm-direct-chat" @click="onChatLink">
    <!-- Top toolbar -->
    <div class="row items-center no-wrap q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-select
        v-model="providerId"
        :options="providerOptions"
        emit-value
        map-options
        dense
        outlined
        class="bm-one-line"
        style="min-width: 140px; max-width: 210px"
        :disable="streaming"
        @update:model-value="onProviderChange"
      >
        <template #option="scope">
          <q-item v-bind="scope.itemProps">
            <q-item-section avatar style="min-width: 20px; padding-right: 4px">
              <q-icon
                size="10px"
                name="circle"
                :color="scope.opt.configured ? 'positive' : 'grey-6'"
              />
            </q-item-section>
            <q-item-section>
              <q-item-label>{{ scope.opt.label }}</q-item-label>
              <q-item-label v-if="scope.opt.model" caption>{{ scope.opt.model }}</q-item-label>
            </q-item-section>
          </q-item>
        </template>
      </q-select>

      <q-btn flat dense round size="sm" icon="settings" @click="store.settingsDialogOpen = true">
        <q-tooltip>{{ store.t('AI Chat Settings') }}</q-tooltip>
      </q-btn>
      <q-space />
      <q-btn flat dense round size="sm" icon="history">
        <q-tooltip>{{ store.t('History') }}</q-tooltip>
        <q-menu auto-close>
          <q-list dense style="min-width: 250px; max-width: 340px">
            <q-item-label header class="text-caption text-weight-bold">{{ store.t('Chat History') }}</q-item-label>
            <q-item v-if="!historyList.length">
              <q-item-section class="text-caption text-grey">{{ store.t('No conversations yet') }}</q-item-section>
            </q-item>
            <q-item
              v-for="item in historyList"
              :key="item.id"
              clickable
              :active="item.id === activeConvoId"
              @click="loadHistoryItem(item)"
            >
              <q-item-section>
                <q-item-label class="ellipsis">{{ item.title }}</q-item-label>
                <q-item-label caption>{{ providerMeta(item.provider).label }} · {{ formatTime(item.updatedAt) }}</q-item-label>
              </q-item-section>
              <q-item-section side>
                <q-btn flat dense round size="xs" icon="close" @click.stop="deleteHistoryItem(item.id)" />
              </q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
      <q-btn flat dense round size="sm" icon="add_comment" :disable="streaming" @click="newConversation">
        <q-tooltip>{{ store.t('New conversation') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round size="sm" icon="content_copy" :disable="!messages.length" @click="copyAll">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round size="sm" icon="download" :disable="!messages.length">
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportChat('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportChat('docx')"><q-item-section>DOCX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <!-- Unconfigured banner -->
    <q-banner
      v-if="!currentConfigured"
      dense
      class="bg-amber-1 text-grey-10 q-py-xs q-px-sm"
    >
      <template #avatar><q-icon name="vpn_key" color="amber-9" size="sm" /></template>
      <span class="text-caption">
        {{ store.t('Configure an API key or server URL for') }} <strong>{{ providerMeta(providerId).label }}</strong> {{ store.t('in Settings → AI Chat.') }}
      </span>
      <template #action>
        <q-btn flat dense no-caps size="sm" color="primary" :label="store.t('Open Settings')" @click="store.settingsDialogOpen = true" />
      </template>
    </q-banner>

    <!-- Message list -->
    <q-scroll-area ref="scrollArea" class="col">
      <div class="q-pa-md q-gutter-md bm-chat-stream">
        <div v-if="!messages.length" class="text-center q-pa-lg text-secondary">
          <q-icon name="chat" size="42px" color="primary" class="q-mb-sm" />
          <div class="text-subtitle1 text-weight-medium">{{ store.t('AccordBible Chat') }}</div>
          <div class="text-caption q-mt-xs q-mb-md">
            {{ store.t('Fast, Scripture-grounded AI chat powered by your own API key or local Ollama.') }}
          </div>
          <div class="row justify-center q-gutter-xs">
            <q-chip
              v-for="prompt in quickPrompts"
              :key="prompt"
              clickable
              outline
              color="primary"
              icon="auto_awesome"
              @click="sendQuickPrompt(prompt)"
            >
              {{ prompt }}
            </q-chip>
          </div>
        </div>

        <div
          v-for="(m, idx) in messages"
          :key="idx"
          :class="m.role === 'user' ? 'row justify-end' : 'row justify-start'"
        >
          <q-card
            flat
            bordered
            :class="m.role === 'user' ? 'bm-chat-user' : 'bm-chat-assistant'"
            style="max-width: 92%"
          >
            <q-card-section class="q-py-xs q-px-sm">
              <div class="row items-center q-gutter-xs q-mb-xs">
                <q-icon :name="m.role === 'user' ? 'person' : 'chat'" size="14px" :color="m.role === 'user' ? 'primary' : 'teal'" />
                <span class="text-caption text-weight-bold">
                  {{ m.role === 'user' ? store.t('You') : providerMeta(m.provider || providerId).label }}
                </span>
                <q-space />
                <q-btn flat dense round size="xs" icon="content_copy" @click="copyOne(m.content)">
                  <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
                </q-btn>
              </div>
              <div v-if="m.role === 'user'" class="text-body2" style="white-space: pre-wrap; line-height: 1.55">{{ m.content }}</div>
              <div v-else class="text-body2 bm-chat-md" v-html="m.html || renderMarkdown(m.content)" />
            </q-card-section>
          </q-card>
        </div>

        <div v-if="streaming && !streamingText" class="row items-center q-gutter-xs text-secondary q-px-sm">
          <q-spinner-dots color="primary" size="20px" />
          <span class="text-caption">{{ store.t('Thinking...') }}</span>
        </div>
      </div>
    </q-scroll-area>

    <!-- Composer -->
    <div class="q-pa-xs bm-chat-composer" style="border-top: 1px solid rgba(128,128,128,0.2)">
      <!-- Active Passage Context Toggle Chip (must-include) -->
      <div class="row items-center q-gutter-xs q-mb-xs">
        <q-chip
          clickable
          dense
          :color="passageScope === 'off' ? undefined : 'primary'"
          :text-color="passageScope === 'off' ? undefined : 'white'"
          :outline="passageScope === 'off'"
          icon="attach_file"
          @click="cyclePassageScope"
        >
          {{ passageChipLabel }}
          <q-tooltip>{{ store.t('Click to cycle attached context: Active Verse → Active Chapter → Off') }}</q-tooltip>
        </q-chip>
        <q-chip
          v-for="(q, qi) in pendingQuotes"
          :key="qi + ':' + q.label"
          removable
          dense
          color="secondary"
          text-color="white"
          icon="format_quote"
          @remove="pendingQuotes.splice(qi, 1)"
        >
          {{ q.label.slice(0, 42) }}{{ q.label.length > 42 ? '…' : '' }}
          <q-tooltip max-width="360px">{{ q.text.slice(0, 260) }}{{ q.text.length > 260 ? '…' : '' }}</q-tooltip>
        </q-chip>
        <q-space />
        <span class="text-caption text-grey">{{ activeModelLabel }}</span>
      </div>

      <div class="row items-end q-gutter-xs no-wrap">
        <q-input
          v-model="draft"
          type="textarea"
          autogrow
          dense
          outlined
          class="col"
          :placeholder="store.t('Ask about this passage, theology, Greek/Hebrew, or Bible history...  Ctrl/⌘+S or Ctrl/⌘+Enter to send')"
          :disable="streaming"
          @keydown.ctrl.enter.prevent="sendMessage"
          @keydown.meta.enter.prevent="sendMessage"
          @keydown.ctrl.s.prevent="sendMessage"
          @keydown.meta.s.prevent="sendMessage"
        />
        <q-btn
          v-if="streaming"
          color="negative"
          dense
          round
          icon="stop"
          @click="stopStream"
        >
          <q-tooltip>{{ store.t('Stop') }}</q-tooltip>
        </q-btn>
        <q-btn
          v-else
          color="primary"
          dense
          round
          icon="send"
          :disable="!draft.trim()"
          @click="sendMessage"
        >
          <q-tooltip>{{ store.t('Send') }}</q-tooltip>
        </q-btn>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo, onGoEvent } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { CHAT_PROVIDERS, isProviderConfigured, providerMeta } from '../../utils/chatProviders'

interface ChatMsg {
  role: 'user' | 'assistant'
  content: string
  html?: string
  provider?: string
}

interface ChatConvo {
  id: string
  title: string
  provider: string
  updatedAt: number
  messages: { role: 'user' | 'assistant'; content: string; provider?: string }[]
}

const HISTORY_KEY = 'accordbible_direct_chat_history_v1'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const providerId = ref<string>(String(store.settings.chat_provider || 'ollama_local'))
const passageScope = ref<'verse' | 'chapter' | 'off'>(
  (store.settings.chat_include_passage as 'verse' | 'chapter' | 'off') || 'verse'
)
const messages = ref<ChatMsg[]>([])
const draft = ref('')
const pendingQuotes = ref<{ label: string; text: string }[]>([])
const streaming = ref(false)
const streamingText = ref('')
const scrollArea = ref<{ setScrollPercentage?: (axis: string, pct: number, dur?: number) => void } | null>(null)
const historyList = ref<ChatConvo[]>([])
const activeConvoId = ref('')
let currentStreamId = ''
let unsubChatEvent: (() => void) | null = null

const providerOptions = computed(() => {
  const map = store.settings.chat_providers || {}
  return CHAT_PROVIDERS.map((p) => {
    const cfg = map[p.id] || {}
    return {
      label: p.label,
      value: p.id,
      configured: isProviderConfigured(p.id, map),
      model: cfg.deployment || cfg.model || p.defaultModel || '',
    }
  })
})

const currentConfigured = computed(() => isProviderConfigured(providerId.value, store.settings.chat_providers))

const activeModelLabel = computed(() => {
  const cfg = (store.settings.chat_providers || {})[providerId.value] || {}
  const meta = providerMeta(providerId.value)
  return cfg.deployment || cfg.model || meta.defaultModel || ''
})

const activeRefLabel = computed(() => {
  const b = store.currentBCV?.b || props.tab.b || 1
  const c = store.currentBCV?.c || props.tab.c || 1
  const v = store.currentBCV?.v || props.tab.v || 1
  return {
    b,
    c,
    v,
    verse: `${store.bookName(b, true)} ${c}:${v}`,
    chapter: `${store.bookName(b, true)} ${c}`,
  }
})

const passageChipLabel = computed(() => {
  if (passageScope.value === 'verse') return `${store.t('Context')}: ${activeRefLabel.value.verse}`
  if (passageScope.value === 'chapter') return `${store.t('Context')}: ${activeRefLabel.value.chapter}`
  return `${store.t('Context')}: ${store.t('Off')}`
})

const quickPrompts = computed(() => [
  store.t('Explain this verse in context'),
  store.t('Key Hebrew/Greek words here'),
  store.t('Cross-references and theology'),
  store.t('Practical application today'),
])

function cyclePassageScope() {
  if (passageScope.value === 'verse') passageScope.value = 'chapter'
  else if (passageScope.value === 'chapter') passageScope.value = 'off'
  else passageScope.value = 'verse'
  store.settings.chat_include_passage = passageScope.value
  void store.saveSettings()
}

function onProviderChange(val: string) {
  store.settings.chat_provider = val
  void store.saveSettings()
}

function renderMarkdown(md: string): string {
  try {
    return marked.parse(md || '', { breaks: true, async: false }) as string
  } catch {
    return (md || '').replace(/\n/g, '<br>')
  }
}

async function linkMessageHtml(msg: ChatMsg) {
  const rawHtml = renderMarkdown(msg.content)
  try {
    const linked = await callGo<string>('LinkChatHTML', rawHtml)
    msg.html = linked || rawHtml
  } catch {
    msg.html = rawHtml
  }
}

function scrollToBottom() {
  void nextTick(() => {
    scrollArea.value?.setScrollPercentage?.('vertical', 1, 100)
  })
}

function loadHistoryStorage() {
  try {
    const raw = localStorage.getItem(HISTORY_KEY)
    if (raw) historyList.value = JSON.parse(raw)
  } catch {
    historyList.value = []
  }
}

function saveHistoryStorage() {
  try {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(historyList.value.slice(0, 30)))
  } catch {}
}

function persistCurrentConvo() {
  if (!messages.value.length) return
  if (!activeConvoId.value) activeConvoId.value = `chat_${Date.now()}`
  const firstUser = messages.value.find((m) => m.role === 'user')?.content || 'Chat'
  const entry: ChatConvo = {
    id: activeConvoId.value,
    title: firstUser.slice(0, 50),
    provider: providerId.value,
    updatedAt: Date.now(),
    messages: messages.value.map((m) => ({ role: m.role, content: m.content, provider: m.provider })),
  }
  historyList.value = [entry, ...historyList.value.filter((x) => x.id !== entry.id)].slice(0, 30)
  saveHistoryStorage()
}

async function loadHistoryItem(item: ChatConvo) {
  activeConvoId.value = item.id
  providerId.value = item.provider || providerId.value
  messages.value = item.messages.map((m) => ({ ...m }))
  for (const m of messages.value) {
    if (m.role === 'assistant') void linkMessageHtml(m)
  }
  scrollToBottom()
}

function deleteHistoryItem(id: string) {
  historyList.value = historyList.value.filter((x) => x.id !== id)
  saveHistoryStorage()
  if (activeConvoId.value === id) newConversation()
}

function newConversation() {
  if (streaming.value) return
  activeConvoId.value = ''
  messages.value = []
  streamingText.value = ''
}

function formatTime(ts: number) {
  try {
    return new Date(ts).toLocaleDateString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
  } catch {
    return ''
  }
}

async function sendQuickPrompt(text: string) {
  draft.value = text
  await sendMessage()
}

async function sendMessage() {
  const raw = draft.value.trim()
  if ((!raw && !pendingQuotes.value.length) || streaming.value) return
  const quoteBlock = pendingQuotes.value
    .map((q) => `> **${q.label}**\n> ${q.text.replace(/\n/g, '\n> ')}`)
    .join('\n\n')
  const userContent = quoteBlock ? (raw ? `${quoteBlock}\n\n${raw}` : quoteBlock) : raw
  draft.value = ''
  pendingQuotes.value = []

  messages.value.push({ role: 'user', content: userContent })
  const assistantMsg: ChatMsg = { role: 'assistant', content: '', html: '', provider: providerId.value }
  messages.value.push(assistantMsg)
  streaming.value = true
  streamingText.value = ''
  currentStreamId = `cs_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
  scrollToBottom()

  const payloadMsgs = messages.value
    .slice(0, -1)
    .map((m) => ({ role: m.role, content: m.content }))

  const refInfo = activeRefLabel.value
  try {
    await callGo(
      'StreamDirectChat',
      currentStreamId,
      providerId.value,
      '',
      payloadMsgs,
      passageScope.value,
      refInfo.b,
      refInfo.c,
      refInfo.v,
    )
  } catch (err) {
    if (!assistantMsg.content) {
      assistantMsg.content = `Error: ${err instanceof Error ? err.message : String(err)}`
    }
    streaming.value = false
    void linkMessageHtml(assistantMsg)
  }
}

function stopStream() {
  void callGo('CancelDirectChat')
  streaming.value = false
  persistCurrentConvo()
}

function onChatLink(ev: MouseEvent) {
  const target = (ev.target as HTMLElement | null)?.closest('a') as HTMLAnchorElement | null
  if (!target) return
  const href = target.getAttribute('href') || ''
  const onclick = target.getAttribute('onclick') || ''
  const m = (onclick || href).match(/bcv\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)/)
  if (m) {
    ev.preventDefault()
    store.openInArea1(store.currentBible, Number(m[1]), Number(m[2]), Number(m[3]))
  }
}

async function copyOne(text: string) {
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

function formatTranscript() {
  return messages.value
    .map((m) => `### ${m.role === 'user' ? store.t('You') : providerMeta(m.provider || providerId.value).label}\n\n${m.content}`)
    .join('\n\n---\n\n')
}

async function copyAll() {
  if (!messages.value.length) return
  await navigator.clipboard.writeText(formatTranscript())
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportChat(fmt: 'txt' | 'docx') {
  if (!messages.value.length) return
  const name = `AccordBible_Chat_${activeRefLabel.value.verse.replace(/[^\w]+/g, '_')}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, formatTranscript())
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function applyIncomingQuote(q: string) {
  const trimmed = (q || '').trim()
  if (!trimmed) return
  pendingQuotes.value.push({ label: trimmed.slice(0, 40), text: trimmed })
}

function consumeChatInbox() {
  const box = store.chatInbox
  if (!box) return
  if (box.quotes?.length) {
    for (const q of box.quotes) {
      if (q?.text?.trim()) {
        pendingQuotes.value.push({
          label: (q.label || q.text).trim(),
          text: q.text.trim(),
        })
      }
    }
  }
  if (box.prompt?.trim() && !draft.value.trim()) {
    draft.value = box.prompt.trim()
  }
  store.chatInbox = null
}

watch(() => store.chatInbox?.n, () => {
  consumeChatInbox()
})

watch(() => props.tab.query, (q) => {
  if (q && q.trim()) applyIncomingQuote(q)
})

watch(() => store.settings.chat_provider, (p) => {
  if (p && !streaming.value) providerId.value = String(p)
})

onMounted(() => {
  loadHistoryStorage()
  consumeChatInbox()
  if (props.tab.query?.trim()) applyIncomingQuote(props.tab.query)
  unsubChatEvent = onGoEvent('chat:event', (evt: { stream_id?: string; kind?: string; content?: string }) => {
    if (!evt || evt.stream_id !== currentStreamId) return
    const last = messages.value[messages.value.length - 1]
    if (!last || last.role !== 'assistant') return
    if (evt.kind === 'chunk' && evt.content) {
      last.content += evt.content
      streamingText.value = last.content
      scrollToBottom()
    } else if (evt.kind === 'error' && evt.content) {
      last.content = last.content ? `${last.content}\n\n**Error:** ${evt.content}` : `**Error:** ${evt.content}`
      streaming.value = false
      void linkMessageHtml(last)
      persistCurrentConvo()
    } else if (evt.kind === 'done') {
      streaming.value = false
      void linkMessageHtml(last)
      persistCurrentConvo()
      scrollToBottom()
    }
  })
})

onUnmounted(() => {
  if (unsubChatEvent) unsubChatEvent()
})
</script>

<style scoped>
.bm-chat-user {
  background: rgba(130, 126, 103, 0.14);
}
.bm-chat-assistant {
  background: transparent;
}
.bm-chat-md :deep(p) {
  margin: 0 0 8px;
  line-height: 1.6;
}
.bm-chat-md :deep(p:last-child) {
  margin-bottom: 0;
}
.bm-chat-md :deep(h1),
.bm-chat-md :deep(h2),
.bm-chat-md :deep(h3) {
  margin: 10px 0 6px;
  font-size: 1.05em;
  font-weight: 700;
}
.bm-chat-md :deep(ul),
.bm-chat-md :deep(ol) {
  margin: 4px 0 8px 18px;
  padding: 0;
}
.bm-chat-md :deep(a) {
  color: var(--q-secondary);
  text-decoration: underline;
  cursor: pointer;
}
</style>
