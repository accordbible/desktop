export interface ChatProviderConfig {
  endpoint?: string
  api_key?: string
  model?: string
  deployment?: string
  api_version?: string
}

export interface ChatProviderMeta {
  id: string
  label: string
  needsKey: boolean
  needsEndpoint: boolean
  optionalEndpoint?: boolean
  isAzure?: boolean
  isOllama?: boolean
  defaultEndpoint?: string
  defaultModel: string
  defaultApiVersion?: string
  modelPlaceholder: string
  endpointPlaceholder?: string
}

export const CHAT_PROVIDERS: ChatProviderMeta[] = [
  {
    id: 'anthropic',
    label: 'Anthropic Claude',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'claude-sonnet-4-20250514',
    modelPlaceholder: 'claude-sonnet-4-20250514, claude-3-5-haiku-latest',
  },
  {
    id: 'azure',
    label: 'Azure OpenAI',
    needsKey: true,
    needsEndpoint: true,
    isAzure: true,
    defaultModel: '',
    defaultApiVersion: '2024-10-21',
    modelPlaceholder: 'Deployment name (e.g. gpt-4o)',
    endpointPlaceholder: 'https://<resource>.openai.azure.com',
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'deepseek-chat',
    modelPlaceholder: 'deepseek-chat, deepseek-reasoner',
  },
  {
    id: 'gemini',
    label: 'Google Gemini',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'gemini-2.5-flash',
    modelPlaceholder: 'gemini-2.5-flash, gemini-2.5-pro',
  },
  {
    id: 'groq',
    label: 'Groq',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'llama-3.3-70b-versatile',
    modelPlaceholder: 'llama-3.3-70b-versatile',
  },
  {
    id: 'mistral',
    label: 'Mistral',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'mistral-large-latest',
    modelPlaceholder: 'mistral-large-latest',
  },
  {
    id: 'ollama_local',
    label: 'Ollama (Local)',
    needsKey: false,
    needsEndpoint: true,
    isOllama: true,
    defaultEndpoint: 'http://localhost:11434',
    defaultModel: 'llama3.2',
    modelPlaceholder: 'llama3.2, qwen2.5, gemma3',
    endpointPlaceholder: 'http://localhost:11434',
  },
  {
    id: 'ollama_remote',
    label: 'Ollama (Remote API)',
    needsKey: true,
    needsEndpoint: true,
    isOllama: true,
    defaultEndpoint: 'https://ollama.com',
    defaultModel: '',
    modelPlaceholder: 'e.g. gpt-oss:120b, qwen3:32b',
    endpointPlaceholder: 'https://ollama.com or custom Ollama URL',
  },
  {
    id: 'openai',
    label: 'OpenAI',
    needsKey: true,
    needsEndpoint: false,
    optionalEndpoint: true,
    defaultModel: 'gpt-4o-mini',
    modelPlaceholder: 'gpt-4o-mini, gpt-4o',
    endpointPlaceholder: 'https://api.openai.com/v1 (optional)',
  },
  {
    id: 'openai_compat',
    label: 'OpenAI-Compatible (Custom)',
    needsKey: false,
    needsEndpoint: true,
    defaultModel: '',
    modelPlaceholder: 'model-id',
    endpointPlaceholder: 'https://your-server/v1',
  },
  {
    id: 'openrouter',
    label: 'OpenRouter',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'openai/gpt-4o-mini',
    modelPlaceholder: 'openai/gpt-4o-mini, anthropic/claude-3.5-sonnet',
  },
  {
    id: 'xai',
    label: 'xAI Grok',
    needsKey: true,
    needsEndpoint: false,
    defaultModel: 'grok-3-mini',
    modelPlaceholder: 'grok-3-mini, grok-3-latest',
  },
]

export function providerMeta(id: string): ChatProviderMeta {
  return CHAT_PROVIDERS.find((p) => p.id === id) || CHAT_PROVIDERS.find((p) => p.id === 'ollama_local') || CHAT_PROVIDERS[0]
}

export function isProviderConfigured(id: string, map?: Record<string, ChatProviderConfig>): boolean {
  const meta = providerMeta(id)
  const cfg = map?.[id] || {}
  if (id === 'ollama_local') return true
  if (meta.isAzure) return !!(cfg.endpoint?.trim() && cfg.api_key?.trim() && (cfg.deployment?.trim() || cfg.model?.trim()))
  if (id === 'openai_compat') return !!(cfg.endpoint?.trim() && cfg.model?.trim())
  if (id === 'ollama_remote') return !!(cfg.endpoint?.trim() && cfg.api_key?.trim())
  return !!cfg.api_key?.trim()
}
