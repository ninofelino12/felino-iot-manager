import { useEffect, useState } from 'react'
import { KeyRound, RefreshCw, Save, Sparkles, Trash2 } from 'lucide-react'

type Model = { id: string; name?: string; context_length?: number }
const KEY_STORAGE = 'felino.openrouter.apiKey'
const MODEL_STORAGE = 'felino.openrouter.model'

export function readAISettings() {
  return {
    apiKey: localStorage.getItem(KEY_STORAGE) || '',
    model: localStorage.getItem(MODEL_STORAGE) || 'openai/gpt-4o-mini',
  }
}

export default function AISettings({ onSave }: { onSave: (apiKey: string, model: string) => void }) {
  const [apiKey, setApiKey] = useState(() => localStorage.getItem(KEY_STORAGE) || '')
  const [model, setModel] = useState(() => localStorage.getItem(MODEL_STORAGE) || 'openai/gpt-4o-mini')
  const [models, setModels] = useState<Model[]>([])
  const [loading, setLoading] = useState(false)
  const [notice, setNotice] = useState('')

  async function loadModels() {
    setLoading(true)
    setNotice('')
    try {
      const response = await fetch('https://openrouter.ai/api/v1/models')
      if (!response.ok) throw new Error('Model list tidak dapat dimuat.')
      const body = await response.json()
      const items: Model[] = (body.data || []).filter((item: Model) => item.id).sort((a: Model, b: Model) => a.id.localeCompare(b.id))
      setModels(items)
      if (!items.some(item => item.id === model)) setNotice('Model tersimpan tidak ada dalam daftar terbaru. Kamu tetap bisa mengisi Model ID secara manual.')
    } catch {
      setNotice('Gagal mengambil daftar model. Periksa koneksi internet atau isi Model ID secara manual.')
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => { void loadModels() }, [])

  function save() {
    const cleanModel = model.trim()
    if (!cleanModel) { setNotice('Model ID wajib diisi.'); return }
    localStorage.setItem(KEY_STORAGE, apiKey.trim())
    localStorage.setItem(MODEL_STORAGE, cleanModel)
    onSave(apiKey.trim(), cleanModel)
    setNotice('Pengaturan tersimpan di browser ini.')
  }
  function clear() {
    localStorage.removeItem(KEY_STORAGE)
    localStorage.removeItem(MODEL_STORAGE)
    setApiKey('')
    setModel('openai/gpt-4o-mini')
    onSave('', 'openai/gpt-4o-mini')
    setNotice('Pengaturan lokal dihapus.')
  }

  return <section className="settings-page">
    <div className="settings-intro"><span className="settings-icon"><Sparkles size={22}/></span><div><span className="eyebrow">AI PROVIDER</span><h2>OpenRouter Settings</h2><p>Hubungkan Felino Device Assistant ke model AI pilihanmu.</p></div></div>
    <article className="detail-panel settings-panel">
      <h3><KeyRound size={17}/> API credentials</h3>
      <label className="settings-label">OpenRouter API Key<input type="password" autoComplete="off" spellCheck={false} value={apiKey} onChange={e => setApiKey(e.target.value)} placeholder="sk-or-v1-..." /></label>
      <p className="settings-help">Key disimpan di localStorage browser ini dan dikirim ke backend saat kamu mengirim pertanyaan. Jangan gunakan perangkat bersama atau browser yang tidak kamu percaya.</p>
      <div className="settings-model-heading"><label className="settings-label">Model<select value={models.some(item => item.id === model) ? model : '__custom__'} onChange={e => { if (e.target.value !== '__custom__') setModel(e.target.value) }}><option value="__custom__">Custom / pilih Model ID manual</option>{models.map(item => <option key={item.id} value={item.id}>{item.name ? item.name + ' · ' : ''}{item.id}</option>)}</select></label><button type="button" className="ghost" onClick={() => void loadModels()} disabled={loading}><RefreshCw size={14}/> {loading ? 'Loading…' : 'Refresh models'}</button></div>
      <label className="settings-label">Model ID<input value={model} onChange={e => setModel(e.target.value)} placeholder="provider/model-name"/></label>
      <div className="settings-actions"><button type="button" className="ghost" onClick={clear}><Trash2 size={14}/> Clear local settings</button><button type="button" className="primary" onClick={save}><Save size={15}/> Save settings</button></div>
      {notice && <p className="settings-notice">{notice}</p>}
    </article>
    <article className="settings-note"><b>Catatan keamanan</b><p>localStorage menyimpan key pada browser dalam bentuk yang dapat dibaca oleh JavaScript di halaman yang sama. Lindungi perangkat dan hindari memasang ekstensi browser yang tidak tepercaya. Untuk penggunaan multi-user/produksi, pindahkan pengelolaan key ke backend yang terlindungi.</p></article>
  </section>
}
