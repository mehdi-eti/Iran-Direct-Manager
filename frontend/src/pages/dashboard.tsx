import { useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { ArrowDownUp, ArrowUpRight, Database, History, Power, Shield, Waypoints } from 'lucide-react'
import { Badge, Button, Card, ErrorBox } from '../components/ui'
import { api, type Action, type Dashboard as DashboardData, type Event } from '../lib/api'
import { countryName, localDate, useText } from '../lib/i18n'
import { useOperation } from '../lib/use-operation'
import { formatBytes, useStatistics } from './traffic'

export function PageHead({ title, description, children }: { title: string; description: string; children?: ReactNode }) {
  return <div className="page-head"><div><h1>{title}</h1><p className="subtle">{description}</p></div>{children}</div>
}
export function Metric({ label, children }: { label: string; children: ReactNode }) {
  return <div className="metric"><span className="subtle">{label}</span>{children}</div>
}
export function ActionBadge({ action }: { action: Action }) {
  const t = useText()
  return <Badge tone={action}>{action === 'direct' ? t('DIRECT', 'مستقیم') : action === 'vpn' ? 'VPN' : t('BLOCK', 'مسدود')}</Badge>
}
export function EventList({ events }: { events: Event[] }) {
  const t = useText()
  if (!events.length) return <div className="empty"><History className="empty-icon" size={22}/>{t('No activity has been recorded.', 'فعالیتی ثبت نشده است.')}</div>
  return <div>{events.map((event, index) => <div className="activity" key={event.at + index}><span>{event.message}</span><time dateTime={event.at}>{localDate(event.at)}</time></div>)}</div>
}
export function Dashboard({ data }: { data: DashboardData }) {
  const t = useText()
  const operation = useOperation()
  const statistics = useStatistics()
  const { configuration: config, engine, geo } = data
  const tunnel = config.tunnels.find(tunnel => tunnel.id === config.tunnelId)
  const iran = config.rules.find(rule => rule.type === 'country' && rule.match === 'IR' && rule.enabled)
  const enabled = config.rules.filter(rule => rule.enabled && rule.type !== 'country')
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    if (!engine.running) return
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [engine.running])
  const seconds = engine.since ? Math.max(0, Math.floor((now - Date.parse(engine.since)) / 1000)) : 0
  const uptime = [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60].map(value => String(value).padStart(2, '0')).join(':')
  return <>
    <PageHead title={t('Dashboard', 'داشبورد')} description={t('Connection status, routing policy, and recent activity.', 'وضعیت اتصال، سیاست مسیریابی و فعالیت اخیر.')}/>
    <section className="card overview">
      <div className="row between">
        <div className="row"><div className="feature-icon"><Shield size={23}/></div>
          <div><h2>{engine.running ? t('Routing engine active', 'موتور مسیریابی فعال است') : t('Routing engine offline', 'موتور مسیریابی غیرفعال است')}</h2>
          <p className="subtle">{engine.running ? t('WireGuard handshake unobserved', 'تبادل اولیه وایرگارد مشاهده نشده است') : t('Windows is using its existing network configuration.', 'ویندوز از تنظیمات شبکه فعلی استفاده می‌کند.')}</p></div>
        </div>
        <Button variant={engine.running ? 'secondary' : 'primary'} disabled={operation.isPending} onClick={() => operation.mutate(() => api('/engine/' + (engine.running ? 'stop' : 'start'), 'POST'))}><Power size={16}/>{engine.running ? t('Stop routing', 'توقف مسیریابی') : t('Start routing', 'شروع مسیریابی')}</Button>
      </div>
      <ErrorBox error={operation.error}/>
      <div className="overview-foot">
        <div><small>{t('WireGuard profile', 'پروفایل وایرگارد')}</small><strong>{tunnel?.name ?? t('None selected', 'انتخاب نشده')}</strong></div>
        <div><small>{t('TUN interface', 'رابط TUN')}</small><strong>{engine.tun ? t('Up', 'فعال') : t('Down', 'غیرفعال')}</strong></div>
        <div><small>{t('Engine uptime', 'زمان فعالیت موتور')}</small><strong className="mono" dir="ltr">{engine.running ? uptime : '—'}</strong></div>
        <div><small>{t('Default route', 'مسیر پیش‌فرض')}</small><span><ActionBadge action={config.defaultOutbound}/></span></div>
      </div>
    </section>
    <div className="grid">
      <Card title={t('Routing overview', 'نمای مسیریابی')} extra={<Link className="button button-ghost" to="/rules" aria-label={t('Open routing rules', 'باز کردن قوانین')}><Waypoints size={15}/><ArrowUpRight size={14}/></Link>}>
        <Metric label={t('Iran destinations', 'مقصدهای ایران')}><ActionBadge action={iran?.action ?? config.defaultOutbound}/></Metric>
        <Metric label={t('Custom direct rules', 'قوانین مستقیم')}><strong>{enabled.filter(r => r.action === 'direct').length}</strong></Metric>
        <Metric label={t('Custom VPN rules', 'قوانین VPN')}><strong>{enabled.filter(r => r.action === 'vpn').length}</strong></Metric>
        <Metric label={t('Custom block rules', 'قوانین مسدودسازی')}><strong>{enabled.filter(r => r.action === 'block').length}</strong></Metric>
      </Card>
      <Card title={t('Country databases', 'پایگاه داده کشورها')} extra={<Link className="button button-ghost" to="/countries" aria-label={t('Open country databases', 'باز کردن پایگاه داده')}><Database size={16}/><ArrowUpRight size={14}/></Link>}>
        {geo.length ? <div className="scroll-list">{geo.map(db => <div key={db.code} className="metric"><div><strong>{countryName(db.code)}</strong><div><small>{t('Updated', 'به‌روزرسانی')} {localDate(db.updated)}</small></div></div><div><Badge>IPv4 {db.ipv4}</Badge> <Badge>IPv6 {db.ipv6}</Badge></div></div>)}</div>
          : <p className="empty">{t('No country database loaded.', 'پایگاه داده‌ای بارگیری نشده است.')}</p>}
      </Card>
      <Card title={t('Network statistics', 'آمار شبکه')} extra={<Link className="button button-ghost" to="/traffic" aria-label={t('Open network usage', 'باز کردن مصرف شبکه')}><ArrowDownUp size={17}/><ArrowUpRight size={14}/></Link>}>
        <Metric label={t('Total traffic', 'کل ترافیک')}><span dir="ltr">{formatBytes(statistics.data?.total)}</span></Metric>
        <Metric label={t('Download / upload speed', 'سرعت دریافت / ارسال')}><span dir="ltr">{formatBytes(statistics.data?.download, '/s')} / {formatBytes(statistics.data?.upload, '/s')}</span></Metric>
        <Metric label={t('VPN / direct traffic', 'ترافیک VPN / مستقیم')}><span dir="ltr">{formatBytes(statistics.data?.vpn)} / {formatBytes(statistics.data?.direct)}</span></Metric>
        <small>{statistics.isError ? t('Could not load traffic statistics.', 'دریافت آمار ترافیک ناموفق بود.') : t('Traffic routed through the engine', 'ترافیک عبوری از موتور مسیریابی')}</small>
      </Card>
      <Card title={t('Recent activity', 'فعالیت اخیر')} extra={<Link className="button button-ghost" to="/logs" aria-label={t('Open logs', 'باز کردن گزارش‌ها')}><ArrowUpRight size={17}/></Link>}><EventList events={config.events.slice(-4).reverse()}/></Card>
    </div>
  </>
}
