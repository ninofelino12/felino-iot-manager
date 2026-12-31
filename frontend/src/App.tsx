import { useEffect, useMemo, useState } from 'react'
import { Activity, Cpu, Database, FolderKanban, Github, Plus, Search, Wifi } from 'lucide-react'

type Project = {
  id: string; slug: string; name: string; description: string
  category: string; status: string; tags: string[]; created_at: string; updated_at: string
}
type MenuKey = 'projects' | 'devices' | 'components' | 'maintenance'
const API = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'

const menuItems: { key: MenuKey; label: string; icon: typeof FolderKanban }[] = [
  { key: 'projects', label: 'Projects', icon: FolderKanban },
  { key: 'devices', label: 'Devices', icon: Cpu },
  { key: 'components', label: 'Components', icon: Database },
  { key: 'maintenance', label: 'Maintenance', icon: Activity },
]

const moduleInfo: Record<Exclude<MenuKey, 'projects'>, { title: string; description: string }> = {
  devices: { title: 'Device Inventory', description: 'Daftarkan board ESP32, ESP8266, sensor, gateway, dan perangkat yang terhubung ke setiap proyek.' },
  components: { title: 'Component Library', description: 'Katalog komponen seperti sensor, relay, modul komunikasi, power supply, dan library firmware.' },
  maintenance: { title: 'Maintenance', description: 'Catat jadwal pemeriksaan, penggantian komponen, perbaikan perangkat, dan riwayat pemeliharaan.' },
}

export default function App() {
  const [activeMenu, setActiveMenu] = useState<MenuKey>('projects')
  const [projects, setProjects] = useState<Project[]>([])
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('')
  const [error, setError] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [slug, setSlug] = useState('')
  const [description, setDescription] = useState('')

  async function load() {
    try {
      setError('')
      const params = new URLSearchParams()
      if (search) params.set('search', search)
      if (status) params.set('status', status)
      const res = await fetch(`${API}/projects?${params}`)
      if (!res.ok) throw new Error('API request failed')
      const body = await res.json()
      setProjects(body.data ?? [])
    } catch {
      setError('API belum terhubung. Jalankan backend Go dan periksa DATABASE_URL.')
    }
  }
  useEffect(() => { if (activeMenu === 'projects') void load() }, [search, status, activeMenu])

  const counts = useMemo(() => ({
    total: projects.length,
    active: projects.filter(p => p.status === 'active').length,
    development: projects.filter(p => p.status === 'development').length,
  }), [projects])

  async function createProject(e: React.FormEvent) {
    e.preventDefault()
    try {
      const res = await fetch(`${API}/projects`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, slug, description, status: 'planning', category: 'data-logger' }),
      })
      if (!res.ok) throw new Error('save failed')
      setName(''); setSlug(''); setDescription(''); setShowForm(false); await load()
    } catch {
      setError('Gagal menyimpan proyek. Periksa slug dan koneksi API.')
    }
  }

  const pageTitle = activeMenu === 'projects' ? 'IoT Projects' : moduleInfo[activeMenu].title

  return <main className="shell">
    <aside className="sidebar">
      <div className="brand"><span className="brand-mark">🐈</span><div><b>FELINO</b><small>IoT MANAGER</small></div></div>
      <nav aria-label="Main navigation">
        {menuItems.map(item => {
          const Icon = item.icon
          return <button type="button" key={item.key} className={activeMenu === item.key ? 'selected' : ''} aria-current={activeMenu === item.key ? 'page' : undefined} onClick={() => { setActiveMenu(item.key); setShowForm(false); setError('') }}>
            <Icon size={18}/><span>{item.label}</span>
          </button>
        })}
        <a className="external-link" href="https://github.com/ninofelino12/felino-iot-manager" target="_blank" rel="noreferrer"><Github size={18}/><span>GitHub</span></a>
      </nav>
      <div className="side-foot"><span className="dot"/> Inventory workspace</div>
    </aside>
    <section className="content">
      <header><div><p className="eyebrow">WORKSPACE / {activeMenu.toUpperCase()}</p><h1>{pageTitle}</h1><p className="sub">Kelola perangkat, firmware, dan dokumentasi dalam satu tempat.</p></div>
        {activeMenu === 'projects' && <button className="primary" onClick={() => setShowForm(v => !v)}><Plus size={17}/> New project</button>}
      </header>

      {activeMenu === 'projects' ? <>
        <div className="stats">
          <article><span>Total projects</span><strong>{counts.total}</strong><FolderKanban/></article>
          <article><span>Active</span><strong>{counts.active}</strong><Wifi/></article>
          <article><span>In development</span><strong>{counts.development}</strong><Cpu/></article>
        </div>
        {showForm && <form className="form" onSubmit={createProject}><h2>Create project</h2><label>Project name<input required value={name} onChange={e => {setName(e.target.value); setSlug(e.target.value.toLowerCase().trim().replace(/[^a-z0-9]+/g,'-').replace(/^-|-$/g,''))}} placeholder="PDAM Monitoring"/></label><label>Slug<input required value={slug} onChange={e => setSlug(e.target.value)} /></label><label>Description<textarea value={description} onChange={e => setDescription(e.target.value)} /></label><div className="actions"><button type="button" className="ghost" onClick={() => setShowForm(false)}>Cancel</button><button className="primary">Save project</button></div></form>}
        <div className="toolbar"><div className="search"><Search size={17}/><input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search projects..."/></div><select value={status} onChange={e => setStatus(e.target.value)}><option value="">All statuses</option>{['planning','development','testing','active','maintenance','archived'].map(s => <option key={s}>{s}</option>)}</select></div>
        {error && <div className="notice">{error}</div>}
        <div className="section-title"><h2>Project registry</h2><span>{projects.length} projects</span></div>
        <div className="project-grid">{projects.map(p => <article className="project" key={p.id}><div className="project-top"><span className="project-icon"><Cpu size={20}/></span><span className={`status ${p.status}`}>{p.status}</span></div><h3>{p.name}</h3><p>{p.description || 'No description added yet.'}</p><div className="project-bottom"><span>{p.category}</span><code>{p.slug}</code></div></article>)}
        {!projects.length && !error && <div className="empty"><FolderKanban size={30}/><b>Belum ada proyek</b><span>Tambahkan proyek IoT pertamamu untuk memulai inventaris.</span><button className="primary" onClick={() => setShowForm(true)}><Plus size={16}/> Add first project</button></div>}</div>
      </> : <section className="module-placeholder">
        <div className="placeholder-icon">{activeMenu === 'devices' ? <Cpu size={28}/> : activeMenu === 'components' ? <Database size={28}/> : <Activity size={28}/>}</div>
        <span className="eyebrow">MODULE ROADMAP</span>
        <h2>{moduleInfo[activeMenu].title}</h2>
        <p>{moduleInfo[activeMenu].description}</p>
        <span className="coming-soon">Modul berikutnya</span>
      </section>}
      <footer>FELINO IoT MANAGER <span>Phase 1 · Project Inventory</span></footer>
    </section>
  </main>
}
