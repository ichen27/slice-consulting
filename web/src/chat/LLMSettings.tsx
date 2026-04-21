import { useEffect, useState } from 'react'
import { getLLMSettings, putLLMSettings, type LLMSettings as Settings } from './api'

interface Props {
  onClose: () => void
  onSaved: () => void
}

const DEFAULT_MODELS: Record<string, string> = {
  openai: 'gpt-4o-mini',
  anthropic: 'claude-sonnet-4-6',
  ollama: 'llama3.2',
  lmstudio: 'local-model',
}

export function LLMSettingsPanel({ onClose, onSaved }: Props) {
  const [settings, setSettings] = useState<Settings | null>(null)
  const [provider, setProvider] = useState('openai')
  const [model, setModel] = useState(DEFAULT_MODELS.openai)
  const [baseURL, setBaseURL] = useState('')
  const [apiKey, setApiKey] = useState('')
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    getLLMSettings().then((s) => {
      setSettings(s)
      if (s.configured) {
        setProvider(s.provider)
        setModel(s.model)
        setBaseURL(s.base_url ?? '')
      }
    }).catch(() => {})
  }, [])

  const needsKey = provider === 'openai' || provider === 'anthropic'
  const showBaseURL = provider === 'ollama' || provider === 'lmstudio' || provider === 'openai'

  async function save() {
    setSaving(true)
    setErr(null)
    try {
      const body: { provider: string; model: string; base_url?: string; api_key?: string } = {
        provider,
        model,
      }
      if (showBaseURL && baseURL) body.base_url = baseURL
      if (apiKey) body.api_key = apiKey
      await putLLMSettings(body)
      onSaved()
      onClose()
    } catch (e) {
      setErr((e as Error).message)
    } finally {
      setSaving(false)
    }
  }

  async function clearKey() {
    setSaving(true)
    setErr(null)
    try {
      await putLLMSettings({ provider, model, base_url: baseURL, api_key: '__clear__' })
      onSaved()
    } catch (e) {
      setErr((e as Error).message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="llm-settings">
      <label>
        Provider
        <select
          value={provider}
          onChange={(e) => {
            const p = e.target.value
            setProvider(p)
            setModel(DEFAULT_MODELS[p] ?? model)
          }}
        >
          <option value="openai">OpenAI</option>
          <option value="anthropic">Anthropic</option>
          <option value="ollama">Ollama (local)</option>
          <option value="lmstudio">LM Studio (local)</option>
        </select>
      </label>

      <label>
        Model
        <input value={model} onChange={(e) => setModel(e.target.value)} placeholder="e.g. gpt-4o-mini" />
      </label>

      {showBaseURL && (
        <label>
          Base URL {provider === 'openai' ? '(optional)' : ''}
          <input
            value={baseURL}
            onChange={(e) => setBaseURL(e.target.value)}
            placeholder={
              provider === 'ollama'
                ? 'http://localhost:11434'
                : provider === 'lmstudio'
                ? 'http://localhost:1234/v1'
                : 'https://api.openai.com/v1'
            }
          />
        </label>
      )}

      {needsKey && (
        <label>
          API Key
          <input
            type="password"
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
            placeholder={settings?.has_api_key ? '•••• already set — enter to replace' : 'sk-…'}
          />
        </label>
      )}

      {err && <div className="llm-settings__error">{err}</div>}

      <div className="llm-settings__row">
        <button className="chat-view__send" onClick={save} disabled={saving}>
          {saving ? 'Saving…' : 'Save'}
        </button>
        <button className="chat-sidebar__btn" onClick={onClose}>Cancel</button>
        {needsKey && settings?.has_api_key && (
          <button className="chat-sidebar__btn" onClick={clearKey} title="Remove stored API key">
            Clear key
          </button>
        )}
      </div>

      <div className="llm-settings__status">
        {settings?.configured ? `Configured: ${settings.provider} / ${settings.model}` : 'Not configured'}
      </div>
    </div>
  )
}
