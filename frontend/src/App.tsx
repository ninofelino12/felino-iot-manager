import { useEffect, useMemo, useState } from 'react'
import { Activity, Cpu, Database, FolderKanban, Github, Plus, Search, Settings, Wifi } from 'lucide-react'
import DeviceDetail from './DeviceDetail'
import AISettings, { readAISettings } from './AISettings'

type Project = { id: string; slug: string; name: string; description: string; category: string; status: string; tags: string[] }
type Device = {
  id: string; project_id: string; project_name: string; name: string; device_key: string
  board_type: string; chip_model: string; hardware_revision: string; mac_address?: string
  firmware_version: string; location: string; status: string; last_seen?: string
}
type MenuKey = 'projects' | 'devices' | 'components' | 'maintenance' | 'settings'
const API = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'
const menuItems: { key: MenuKey; label: string; icon: typeof FolderKanban }[] = [
  { key: 'projects', label: 'Projects', icon: FolderKanban },
  { key: 'devices', label: 'Devices', icon: Cpu },
  { key: 'components', label: 'Components', icon: Database },
  { key: 'maintenance', label: 'Maintenance', icon: Activity },
  { key: 'settings', label: 'AI Settings', icon: Settings },
]
const moduleInfo: Record<Exclude<MenuKey, 'projects' | 'devices' | 'settings'>, { title: string; description: string }> = {
  components: { title: 'Component Library', description: 'Katalog komponen seperti sensor, relay, modul komunikasi, power supply, dan library firmware.' },
  maintenance: { title: 'Maintenance', description: 'Catat jadwal pemeriksaan, penggantian komponen, perbaikan perangkat, dan riwayat pemeliharaan.' },
}

export default function App() {
  const [activeMenu, setActiveMenu] = useState<MenuKey>('projects')
  const [aiSettings, setAISettings] = useState(() => readAISettings())
  const [selectedDevice, setSelectedDevice] = useState<Device | null>(null)
  const [projects, setProjects] = useState<Project[]>([])
  const [devices, setDevices] = useState<Device[]>([])
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('')
  const [projectFilter, setProjectFilter] = useState('')
  const [error, setError] = useState('')
  const [heartbeatToken, setHeartbeatToken] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [slug, setSlug] = useState('')
  const [description, setDescription] = useState('')
  const [deviceProject, setDeviceProject] = useState('')
  const [deviceName, setDeviceName] = useState('')
  const [deviceKey, setDeviceKey] = useState('')
  const [boardType, setBoardType] = useState('ESP32 DevKit')
  const [chipModel, setChipModel] = useState('ESP32')
  const [firmware, setFirmware] = useState('')
  const [deviceLocation, setDeviceLocation] = useState('')
  const [macAddress, setMacAddress] = useState('')

  async function loadDevices() {
    try {
      setError('')
      const params = new URLSearchParams()
      if (search) params.set('search', search)
      if (status) params.set('status', status)
      if (projectFilter) params.set('project_id', projectFilter)
      const res = await fetch(`${API}/devices?${params}`)
      if (!res.ok) throw new Error('devices request failed')
      const body = await res.json()
      setDevices(body.data ?? [])
    } catch { setError('Gagal memuat perangkat. Pastikan backend terbaru sudah berjalan dan migration 002 sudah dijalankan.') }
  }
  async function loadProjectList() {
    try {
      const res = await fetch(`${API}/projects?limit=100`)
      if (!res.ok) throw new Error('projects request failed')
      const body = await res.json()
      setProjects(body.data ?? [])
    } catch { setError('Tidak dapat memuat proyek dari API.') }
  }
  useEffect(() => { void loadProjectList() }, [])
  useEffect(() => { if (activeMenu === 'devices') void loadDevices() }, [activeMenu, search, status, projectFilter])

  const counts = useMemo(() => ({
    total: projects.length,
    active: projects.filter(p => p.status === 'active').length,
    development: projects.filter(p => p.status === 'development').length,
  }), [projects])

  async function createProject(e: React.FormEvent) {
    e.preventDefault()
    try {
      const res = await fetch(`${API}/projects`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, slug, description, status: 'planning', category: 'data-logger' }) })
      if (!res.ok) throw new Error('save failed')
      setName(''); setSlug(''); setDescription(''); setShowForm(false); await loadProjectList()
    } catch { setError('Gagal menyimpan proyek. Periksa slug dan koneksi API.') }
  }
  async function createDevice(e: React.FormEvent) {
    e.preventDefault()
    try {
      const res = await fetch(`${API}/devices`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ project_id: deviceProject, name: deviceName, device_key: deviceKey, board_type: boardType, chip_model: chipModel, firmware_version: firmware, location: deviceLocation, mac_address: macAddress || null, status: 'registered' }),
      })
      if (!res.ok) throw new Error('save failed')
      const result = await res.json()
      setHeartbeatToken(result.data?.heartbeat_token ?? '')
      setDeviceName(''); setDeviceKey(''); setFirmware(''); setDeviceLocation(''); setMacAddress(''); setShowForm(false); await loadDevices()
    } catch { setError('Gagal menyimpan perangkat. Pastikan project dipilih dan Device Key belum digunakan.') }
  }

  const pageTitle = activeMenu === 'projects' ? 'IoT Projects' : activeMenu === 'devices' ? 'Device Inventory' : activeMenu === 'settings' ? 'AI Settings' : moduleInfo[activeMenu].title
  return <main className="shell">
    <aside className="sidebar">
      <div className="brand"><span className="brand-mark">🐈</span><div><b>FELINO</b><small>IoT MANAGER</small></div></div>
      <nav aria-label="Main navigation">{menuItems.map(item => { const Icon = item.icon; return <button type="button" key={item.key} className={activeMenu === item.key ? 'selected' : ''} aria-current={activeMenu === item.key ? 'page' : undefined} onClick={() => { setActiveMenu(item.key); setSelectedDevice(null); setShowForm(false); setSearch(''); setStatus(''); setProjectFilter(''); setError('') }}><Icon size={18}/><span>{item.label}</span></button> })}
        <a className="external-link" href="https://github.com/ninofelino12/felino-iot-manager" target="_blank" rel="noreferrer"><Github size={18}/><span>GitHub</span></a>
      </nav>
      <div className="side-foot"><span className="dot"/> Inventory workspace</div>
    </aside>
    <section className="content">
      <header><div><p className="eyebrow">WORKSPACE / {activeMenu.toUpperCase()}</p><h1>{pageTitle}</h1><p className="sub">Kelola perangkat, firmware, dan dokumentasi dalam satu tempat.</p></div>
        {(activeMenu === 'projects' || activeMenu === 'devices') && <button className="primary" onClick={() => setShowForm(v => !v)}><Plus size={17}/> {activeMenu === 'projects' ? 'New project' : 'Register device'}</button>}
      </header>
      {activeMenu === 'devices' && selectedDevice ? <DeviceDetail device={selectedDevice} onBack={() => setSelectedDevice(null)} onUpdated={d => { if (d) setSelectedDevice(d); else setSelectedDevice(null); void loadDevices() }} apiKey={aiSettings.apiKey} model={aiSettings.model} /> : activeMenu === 'settings' ? <AISettings onSave={(apiKey, model) => setAISettings({ apiKey, model })} /> : activeMenu === 'projects' ? <>
        <div className="stats"><article><span>Total projects</span><strong>{counts.total}</strong><FolderKanban/></article><article><span>Active</span><strong>{counts.active}</strong><Wifi/></article><article><span>In development</span><strong>{counts.development}</strong><Cpu/></article></div>
        {showForm && <form className="form" onSubmit={createProject}><h2>Create project</h2><label>Project name<input required value={name} onChange={e => {setName(e.target.value); setSlug(e.target.value.toLowerCase().trim().replace(/[^a-z0-9]+/g,'-').replace(/^-|-$/g,''))}} placeholder="PDAM Monitoring"/></label><label>Slug<input required value={slug} onChange={e => setSlug(e.target.value)}/></label><label>Description<textarea value={description} onChange={e => setDescription(e.target.value)}/></label><div className="actions"><button type="button" className="ghost" onClick={() => setShowForm(false)}>Cancel</button><button className="primary">Save project</button></div></form>}
        {error && <div className="notice">{error}</div>}
        <div className="section-title"><h2>Project registry</h2><span>{projects.length} projects</span></div>
        <div className="project-grid">{projects.map(p => <article className="project" key={p.id}><div className="project-top"><span className="project-icon"><Cpu size={20}/></span><span className={`status ${p.status}`}>{p.status}</span></div><h3>{p.name}</h3><p>{p.description || 'No description added yet.'}</p><div className="project-bottom"><span>{p.category}</span><code>{p.slug}</code></div></article>)}</div>
      </> : activeMenu === 'devices' ? <>
        <div className="stats"><article><span>Total devices</span><strong>{devices.length}</strong><Cpu/></article><article><span>Online</span><strong>{devices.filter(d => d.status === 'online').length}</strong><Wifi/></article><article><span>Registered</span><strong>{devices.filter(d => d.status === 'registered').length}</strong><Database/></article></div>
        {heartbeatToken && <div className="notice"><b>Device heartbeat token</b><p>Salin dan simpan token ini sekarang. Token hanya ditampilkan sekali saat registrasi.</p><code>{heartbeatToken}</code><div className="actions"><button type="button" className="ghost" onClick={() => void navigator.clipboard.writeText(heartbeatToken)}>Copy token</button><button type="button" className="ghost" onClick={() => setHeartbeatToken('')}>I have saved it</button></div></div>}
        {showForm && <form className="form device-form" onSubmit={createDevice}><h2>Register IoT device</h2>
          <label>Project<select required value={deviceProject} onChange={e => setDeviceProject(e.target.value)}><option value="">Select project</option>{projects.map(p => <option value={p.id} key={p.id}>{p.name}</option>)}</select></label>
          <label>Device name<input required minLength={2} value={deviceName} onChange={e => setDeviceName(e.target.value)} placeholder="ESP32 - Water Level Sensor"/></label>
          <label>Device Key<input required value={deviceKey} onChange={e => setDeviceKey(e.target.value)} placeholder="pdam-node-001"/></label>
          <div className="form-row"><label>Board type<select value={boardType} onChange={e => setBoardType(e.target.value)}><option>ESP32 DevKit</option><option>ESP32-CAM AI Thinker</option><option>ESP32-S3</option><option>ESP8266 NodeMCU</option><option>ESP8266 D1 Mini</option><option>Custom board</option></select></label><label>Chip model<input value={chipModel} onChange={e => setChipModel(e.target.value)}/></label></div>
          <div className="form-row"><label>Firmware version<input value={firmware} onChange={e => setFirmware(e.target.value)} placeholder="v1.0.0"/></label><label>MAC address<input value={macAddress} onChange={e => setMacAddress(e.target.value)} placeholder="Optional"/></label></div>
          <label>Installation location<input value={deviceLocation} onChange={e => setDeviceLocation(e.target.value)} placeholder="Panel pompa 1 / Gudang"/></label>
          <div className="actions"><button type="button" className="ghost" onClick={() => setShowForm(false)}>Cancel</button><button className="primary" disabled={!projects.length}>Save device</button></div>
        </form>}
        <div className="toolbar"><div className="search"><Search size={17}/><input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search devices..."/></div><select value={projectFilter} onChange={e => setProjectFilter(e.target.value)}><option value="">All projects</option>{projects.map(p=><option key={p.id} value={p.id}>{p.name}</option>)}</select><select value={status} onChange={e => setStatus(e.target.value)}><option value="">All statuses</option>{['registered','online','offline','maintenance','retired'].map(s => <option key={s}>{s}</option>)}</select></div>
        {error && <div className="notice">{error}</div>}
        <div className="section-title"><h2>Registered devices</h2><span>{devices.length} devices</span></div>
        <div className="device-grid">{devices.map(d => <article className="device-card device-card-clickable" key={d.id} role="button" tabIndex={0} onClick={() => setSelectedDevice(d)} onKeyDown={e => { if (e.key === "Enter" || e.key === " ") setSelectedDevice(d) }}><div className="project-top"><span className="project-icon"><Cpu size={20}/></span><span className={`status ${d.status}`}>{d.status}</span></div><h3>{d.name}</h3><p>{d.project_name}</p><div className="device-meta"><span>Board</span><b>{d.board_type}</b><span>Device Key</span><code>{d.device_key}</code>{d.chip_model && <><span>Chip</span><b>{d.chip_model}</b></>}{d.firmware_version && <><span>Firmware</span><b>{d.firmware_version}</b></>}{d.location && <><span>Location</span><b>{d.location}</b></>}</div><span className="open-detail">Open device detail →</span></article>)}
        {!devices.length && !error && <div className="empty"><Cpu size={30}/><b>Belum ada perangkat</b><span>Daftarkan board ESP32 atau ESP8266 pertama untuk proyekmu.</span><button className="primary" onClick={() => setShowForm(true)} disabled={!projects.length}><Plus size={16}/> Register first device</button>{!projects.length && <span>Buat project terlebih dahulu.</span>}</div>}</div>
      </> : <section className="module-placeholder"><div className="placeholder-icon">{activeMenu === 'components' ? <Database size={28}/> : <Activity size={28}/>}</div><span className="eyebrow">MODULE ROADMAP</span><h2>{moduleInfo[activeMenu].title}</h2><p>{moduleInfo[activeMenu].description}</p><span className="coming-soon">Modul berikutnya</span></section>}
      <footer>FELINO IoT MANAGER <span>Phase 2 · Device Inventory</span></footer>
    </section>
  </main>
}
