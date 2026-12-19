import { useEffect } from 'react'
import { NavLink, Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Activity, CircleHelp, FileClock, Globe2, LayoutDashboard, Network, Route as RouteIcon, Settings2, Shield, ShieldCheck, Waypoints } from 'lucide-react'
import { api, dashboardKey, type Dashboard as DashboardData } from './lib/api'
import { Language, useText } from './lib/i18n'
import { Badge, Button, ErrorBox } from './components/ui'
import { Dashboard } from './pages/dashboard'
import { Traffic } from './pages/traffic'
import { Routing } from './pages/rules'
import { About, Countries, DNSPage, Diagnostics, Logs, Settings, WireGuard } from './pages/settings'

const navigation = [
  ['/', 'Dashboard', 'داشبورد', LayoutDashboard],
  ['/traffic', 'Network Usage', 'مصرف شبکه', Activity],
  ['/rules', 'Routing Rules', 'قوانین مسیریابی', RouteIcon],
  ['/countries', 'Country Routing', 'مسیریابی کشور', Globe2],
  ['/wireguard', 'WireGuard', 'وایرگارد', ShieldCheck],
  ['/dns', 'DNS Settings', 'تنظیمات DNS', Network],
  ['/diagnostics', 'Network Diagnostics', 'عیب‌یابی شبکه', Activity],
  ['/logs', 'Activity Logs', 'گزارش فعالیت', FileClock],
  ['/settings', 'Settings', 'تنظیمات', Settings2],
  ['/about', 'About', 'درباره', CircleHelp],
] as const
function Shell({ data, error, retry }: { data?: DashboardData; error: unknown; retry: () => void }) {
  const t = useText()
  const location = useLocation()
  const page = navigation.find(item => item[0] === location.pathname) ?? navigation[0]
  return <div className="shell">
    <aside className="sidebar">
      <NavLink to="/" className="brand"><div className="brand-icon"><Waypoints size={20}/></div><span>Iran Direct<br/>Manager</span></NavLink>
      <nav className="nav" aria-label={t('Main navigation', 'پیمایش اصلی')}>
        {navigation.map(([href, en, fa, Icon], index) => <div key={href}>
          {index === 0 && <div className="nav-caption">{t('Workspace', 'محیط کار')}</div>}
          {href === '/settings' && <div className="nav-caption">{t('Application', 'برنامه')}</div>}
          <NavLink to={href} end title={t(en, fa)} aria-label={t(en, fa)}><Icon size={17}/><span>{t(en, fa)}</span></NavLink>
        </div>)}
      </nav>
      <div className="sidebar-foot"><span className="row"><Shield size={14}/>{t('Local Windows application', 'برنامه محلی ویندوز')}</span></div>
    </aside>
    <div>
      <header className="topbar"><span>{t(page[1], page[2])}</span><Badge tone={error ? 'warning' : data?.engine.running ? 'online' : 'muted'}>{error ? t('Service unavailable', 'سرویس در دسترس نیست') : data ? data.engine.running ? t('Engine running', 'موتور فعال') : t('Engine stopped', 'موتور متوقف') : t('Loading', 'در حال بارگیری')}</Badge></header>
      <main id="main">
        {error ? <><ErrorBox error={error}/><Button onClick={retry}>{t('Retry', 'تلاش دوباره')}</Button></> : !data ? <p role="status">{t('Loading application state…', 'در حال بارگیری…')}</p> :
          <Routes>
            <Route path="/" element={<Dashboard data={data}/>}/>
            <Route path="/traffic" element={<Traffic/>}/>
            <Route path="/rules" element={<Routing rules={data.configuration.rules}/>}/>
            <Route path="/countries" element={<Countries data={data}/>}/>
            <Route path="/wireguard" element={<WireGuard data={data}/>}/>
            <Route path="/dns" element={<DNSPage key={JSON.stringify(data.configuration.dns)} configuration={data.configuration.dns} running={data.engine.running}/>}/>
            <Route path="/diagnostics" element={<Diagnostics/>}/>
            <Route path="/logs" element={<Logs events={data.configuration.events}/>}/>
            <Route path="/settings" element={<Settings key={JSON.stringify([data.configuration.language,data.configuration.autoStart,data.configuration.defaultOutbound])} configuration={data.configuration}/>}/>
            <Route path="/about" element={<About/>}/>
            <Route path="*" element={<Navigate to="/" replace/>}/>
          </Routes>}
      </main>
    </div>
  </div>
}
export function App() {
  const query = useQuery({ queryKey: dashboardKey, queryFn: () => api<DashboardData>('/dashboard') })
  const client = useQueryClient()
  const language = query.data?.configuration.language ?? 'en'
  useEffect(() => {
    document.documentElement.lang = language
    document.documentElement.dir = language === 'fa' ? 'rtl' : 'ltr'
  }, [language])
  const ready = !!query.data
  useEffect(() => {
    if (!ready) return
    let disposed = false
    let timer: ReturnType<typeof setTimeout> | undefined
    async function listen() {
      try {
        await api('/changes')
        if (!disposed) {
          void client.invalidateQueries({ queryKey: dashboardKey })
          void client.invalidateQueries({ queryKey: ['adapters'] })
          timer = setTimeout(listen, 100)
        }
      } catch {
        if (!disposed) {
          void client.invalidateQueries({ queryKey: dashboardKey })
          timer = setTimeout(listen, 5000)
        }
      }
    }
    void listen()
    return () => { disposed = true; clearTimeout(timer) }
  }, [client, ready])
  return <Language.Provider value={language}><Shell data={query.data} error={query.error} retry={() => void query.refetch()}/></Language.Provider>
}
