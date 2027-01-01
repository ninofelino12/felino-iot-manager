import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, Camera, ImagePlus, Send, Sparkles, Cpu, MapPin, Wifi } from 'lucide-react'

type Device = {id:string;project_id:string;project_name:string;name:string;device_key:string;board_type:string;chip_model:string;hardware_revision:string;mac_address?:string;firmware_version:string;location:string;status:string;last_seen?:string}
type Photo = {id:string;file_name:string;mime_type:string;data_url:string;created_at:string}
type Message = {role:'user'|'assistant';content:string}
const API=import.meta.env.VITE_API_BASE_URL||'http://localhost:8080/api/v1'
export default function DeviceDetail({device,onBack,apiKey,model}:{device:Device;onBack:()=>void;apiKey:string;model:string}){
 const [photos,setPhotos]=useState<Photo[]>([]),[question,setQuestion]=useState(''),[messages,setMessages]=useState<Message[]>([]),[busy,setBusy]=useState(false),[notice,setNotice]=useState('')
 const cameraRef=useRef<HTMLInputElement>(null),galleryRef=useRef<HTMLInputElement>(null)
 async function loadPhotos(){try{const r=await fetch(`${API}/devices/${device.id}/photos`);const j=await r.json();if(r.ok)setPhotos(j.data||[])}catch{setNotice('Foto gagal dimuat.')}}
 useEffect(()=>{void loadPhotos()},[device.id])
 async function addPhoto(file?:File){if(!file)return;try{
  const bitmap=await createImageBitmap(file);const canvas=document.createElement('canvas');const scale=Math.min(1,1600/Math.max(bitmap.width,bitmap.height));canvas.width=Math.round(bitmap.width*scale);canvas.height=Math.round(bitmap.height*scale);canvas.getContext('2d')?.drawImage(bitmap,0,0,canvas.width,canvas.height);bitmap.close()
  const data=canvas.toDataURL('image/jpeg',0.78).split(',')[1];if(data.length>4*1024*1024){setNotice('Foto terlalu besar. Coba foto dengan resolusi lebih rendah.');return}
  const r=await fetch(`${API}/devices/${device.id}/photos`,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({file_name:file.name,mime_type:'image/jpeg',data_base64:data})});if(!r.ok)throw new Error();await loadPhotos();setNotice('Foto berhasil disimpan.')
 }catch{setNotice('Gagal menyimpan foto. Pastikan migration 003 sudah dijalankan.')} }
 async function askAI(e:React.FormEvent){e.preventDefault();if(!question.trim()||busy)return;const q=question.trim();const next=[...messages,{role:'user' as const,content:q}];setMessages(next);setQuestion('');setBusy(true);setNotice('')
  try{const r=await fetch(`${API}/ai/device-assistant`,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({question:q,device,history:messages.slice(-8),api_key:apiKey,model})});const j=await r.json();if(!r.ok)throw new Error(j.error||'AI request failed');setMessages([...next,{role:'assistant',content:j.answer}])}catch(err){setMessages([...next,{role:'assistant',content:err instanceof Error?err.message:'AI tidak dapat dihubungi.'}])}finally{setBusy(false)}
 }
 return <div className="device-detail">
  <button className="back-button" onClick={onBack}><ArrowLeft size={16}/> Back to inventory</button>
  <div className="detail-heading"><div><span className="eyebrow">DEVICE PROFILE / {device.device_key}</span><h2>{device.name}</h2><p>{device.project_name} · {device.board_type}</p></div><span className={`status ${device.status}`}>{device.status}</span></div>
  <div className="detail-layout"><section className="detail-main">
   <article className="detail-panel"><h3><Cpu size={17}/> Device specifications</h3><div className="spec-grid">{[['Project',device.project_name],['Device Key',device.device_key],['Board',device.board_type],['Chip',device.chip_model],['Hardware revision',device.hardware_revision],['Firmware',device.firmware_version],['MAC address',device.mac_address||'Not set'],['Location',device.location||'Not set'],['Last seen',device.last_seen?new Date(device.last_seen).toLocaleString():'Not recorded']].map(([k,v])=><div className="spec" key={k}><span>{k}</span><b>{v||'Not set'}</b></div>)}</div></article>
   <article className="detail-panel"><div className="panel-title"><h3><ImagePlus size={17}/> Device photos</h3><div className="photo-actions"><button className="ghost" onClick={()=>cameraRef.current?.click()}><Camera size={15}/> Camera</button><button className="ghost" onClick={()=>galleryRef.current?.click()}><ImagePlus size={15}/> Gallery</button></div></div>
    <input ref={cameraRef} hidden type="file" accept="image/*" capture="environment" onChange={e=>{void addPhoto(e.target.files?.[0]);e.currentTarget.value=''}}/><input ref={galleryRef} hidden type="file" accept="image/*" onChange={e=>{void addPhoto(e.target.files?.[0]);e.currentTarget.value=''}}/>
    <div className="photo-grid">{photos.map(p=><img key={p.id} src={p.data_url} alt={p.file_name}/>)}</div>{!photos.length&&<p className="muted">Belum ada foto. Ambil foto board, instalasi, wiring, atau label perangkat.</p>}
   </article>
  </section><aside className="detail-panel ai-panel"><div className="ai-title"><span><Sparkles size={18}/></span><div><h3>AI Device Assistant</h3><small>Tanya tentang perangkat ini</small></div></div>
   <div className="chat-messages">{!messages.length&&<div className="ai-welcome"><Sparkles size={24}/><b>Mulai konsultasi perangkat</b><p>AI menerima konteks spesifikasi device ini. Atur API key dan model di menu AI Settings.</p><div className="suggestions">{['Jelaskan fungsi perangkat ini','Apa saja yang perlu dicek saat troubleshooting?','Bantu buat checklist maintenance','Bagaimana dokumentasi firmware yang baik?'].map(q=><button key={q} onClick={()=>setQuestion(q)}>{q}</button>)}</div></div>}{messages.map((m,i)=><div key={i} className={`chat-message ${m.role}`}>{m.content}</div>)}{busy&&<div className="chat-message assistant">Sedang menyusun jawaban…</div>}</div>
   <form className="ai-input" onSubmit={askAI}><textarea value={question} onChange={e=>setQuestion(e.target.value)} placeholder="Tanyakan sesuatu tentang device ini…" rows={2}/><button className="primary" disabled={!question.trim()||busy}><Send size={16}/></button></form>
   <p className="ai-footnote">Jawaban AI perlu diverifikasi dengan datasheet dan kondisi perangkat nyata.</p>
  </aside></div>{notice&&<div className="notice">{notice}</div>}
 </div>
}
