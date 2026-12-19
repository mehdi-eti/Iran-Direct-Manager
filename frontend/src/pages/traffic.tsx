import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Activity, ArrowDown, ArrowUp, CalendarDays, ChartNoAxesCombined, Shield, Waypoints } from 'lucide-react'
import { api } from '../lib/api'
import { useText } from '../lib/i18n'
import { Card, ErrorBox, Field, Input, Select } from '../components/ui'

type Day = { day: string; directUpload: number; directDownload: number; vpnUpload: number; vpnDownload: number }
type Statistics = { total: number; download: number; upload: number; vpn: number; direct: number; running: boolean; history: Day[] }
export function formatBytes(value: number | null | undefined, suffix = '') {
  if (value == null || !Number.isFinite(value)) return '—'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let amount = value, unit = 0
  while (amount >= 1024 && unit < units.length - 1) { amount /= 1024; unit++ }
  return `${amount.toLocaleString(undefined, { maximumFractionDigits: unit ? 2 : 0 })} ${units[unit]}${suffix}`
}
export function useStatistics() {
  return useQuery({ queryKey: ['statistics'], queryFn: () => api<Statistics>('/statistics'), refetchInterval: 3000 })
}
const vpn = (d: Day) => d.vpnDownload + d.vpnUpload
const direct = (d: Day) => d.directDownload + d.directUpload
export function Traffic() {
  const t = useText()
  const { data, error, isLoading } = useStatistics()
  const [search, setSearch] = useState('')
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [route, setRoute] = useState('all')
  const days = (data?.history ?? []).filter(d => d.day.includes(search.trim()) && (!from || d.day >= from) && (!to || d.day <= to))
  const chartDays = [...days].reverse()
  const amount = (d: Day) => (route === 'direct' ? direct(d) : route === 'vpn' ? vpn(d) : direct(d) + vpn(d))
  const max = Math.max(1, ...chartDays.map(amount))
  const cards = [
    { label: t('Total traffic', 'کل ترافیک'), value: formatBytes(data?.total), icon: Activity },
    { label: t('VPN traffic', 'ترافیک VPN'), value: formatBytes(data?.vpn), icon: Shield },
    { label: t('Direct traffic', 'ترافیک مستقیم'), value: formatBytes(data?.direct), icon: Waypoints },
    { label: t('Download speed', 'سرعت دریافت'), value: formatBytes(data?.download, '/s'), icon: ArrowDown },
    { label: t('Upload speed', 'سرعت ارسال'), value: formatBytes(data?.upload, '/s'), icon: ArrowUp },
  ]
  return <>
    <div className="page-head"><div><h1>{t('Network usage', 'مصرف شبکه')}</h1><p className="subtle">{t('Traffic and transfer rates for the routing engine.', 'نمای مصرف و سرعت انتقال موتور مسیریابی.')}</p></div></div>
    <ErrorBox error={error}/>
    <div className="traffic-notice" role="status"><Activity size={18}/><div><strong>{isLoading ? t('Loading statistics…', 'در حال دریافت آمار…') : error ? t('Statistics unavailable', 'آمار در دسترس نیست') : data?.running ? t('Measurement active', 'اندازه‌گیری فعال است') : t('Routing engine stopped', 'موتور مسیریابی متوقف است')}</strong><p>{t('Only payload routed through the engine is counted; intercepted DNS, traffic outside it and protocol overhead are excluded. History starts when measurement was installed, and uses the local calendar day.', 'فقط دادهٔ عبوری از موتور محاسبه می‌شود؛ درخواست‌های DNS رهگیری‌شده، ترافیک خارج از موتور و سربار پروتکل در آمار نیست. تاریخچه از زمان فعال شدن این قابلیت و بر اساس روز محلی ثبت می‌شود.')}</p></div></div>
    <div className="traffic-cards">{cards.map(({label,value,icon:Icon}, i) => <section className="card traffic-stat" key={label}><div className="traffic-stat-head"><span>{label}</span><Icon size={18}/></div><strong dir="ltr">{value}</strong><small>{i < 3 ? t('Since recording began', 'از شروع ثبت آمار') : t('Recent average', 'میانگین لحظهٔ اخیر')}</small></section>)}</div>
    <Card title={t('Filter history', 'فیلتر تاریخچه')}><div className="traffic-filters"><Field label={t('Search date (YYYY-MM-DD)', 'جست‌وجوی تاریخ میلادی')}><Input value={search} onChange={e => setSearch(e.target.value)} placeholder="YYYY-MM-DD" dir="ltr"/></Field><Field label={t('From', 'از تاریخ')}><Input type="date" value={from} onChange={e => setFrom(e.target.value)} dir="ltr"/></Field><Field label={t('To', 'تا تاریخ')}><Input type="date" value={to} onChange={e => setTo(e.target.value)} dir="ltr"/></Field><Field label={t('Route', 'مسیر')}><Select value={route} onChange={e => setRoute(e.target.value)}><option value="all">{t('All routes', 'همه مسیرها')}</option><option value="vpn">VPN</option><option value="direct">{t('Direct', 'مستقیم')}</option></Select></Field></div></Card>
    <div className="traffic-section"><Card title={t('Daily usage', 'مصرف روزانه')} extra={<CalendarDays size={18} className="subtle"/>}>
      {days.length ? <><div className="traffic-legend"><span><i className="traffic-dot vpn"/>VPN</span><span><i className="traffic-dot direct"/>{t('Direct', 'مستقیم')}</span></div><div className="traffic-chart" dir="ltr" role="img" aria-label={t('Daily traffic chart; exact values are in the table below.', 'نمودار مصرف روزانه؛ مقادیر دقیق در جدول زیر آمده است.')}>
        {chartDays.map(d => <div className="traffic-bar-group" key={d.day} title={`${d.day}: VPN ${formatBytes(vpn(d))}, ${t('Direct', 'مستقیم')} ${formatBytes(direct(d))}`}><div className="traffic-bar" style={{height: `${Math.max(1,amount(d)/max*100)}%`}}>{route !== 'direct' && <span className="traffic-bar-vpn" style={{flex: vpn(d)}}/>}{route !== 'vpn' && <span className="traffic-bar-direct" style={{flex: direct(d)}}/>}</div><small>{d.day.slice(5)}</small></div>)}
      </div></> : <div className="traffic-chart-empty"><ChartNoAxesCombined size={28}/><strong>{t('No matching daily records', 'رکورد روزانه‌ای یافت نشد')}</strong><p>{t('Change the filters or wait for traffic to be recorded.', 'فیلترها را تغییر دهید یا منتظر ثبت ترافیک بمانید.')}</p></div>}
    </Card></div>
    <Card title={t('Daily history', 'تاریخچهٔ روزانه')} extra={<small>{days.length} {t('days', 'روز')}</small>}><div className="table-wrap"><table><thead><tr><th>{t('Date', 'تاریخ')}</th><th>{t('Download', 'دریافت')}</th><th>{t('Upload', 'ارسال')}</th><th>VPN</th><th>{t('Direct', 'مستقیم')}</th><th>{t('Total', 'مجموع')}</th></tr></thead><tbody>{days.map(d => <tr key={d.day}><td dir="ltr">{d.day}</td><td dir="ltr">{formatBytes((route === 'vpn' ? 0 : d.directDownload) + (route === 'direct' ? 0 : d.vpnDownload))}</td><td dir="ltr">{formatBytes((route === 'vpn' ? 0 : d.directUpload) + (route === 'direct' ? 0 : d.vpnUpload))}</td><td dir="ltr">{route === 'direct' ? '—' : formatBytes(vpn(d))}</td><td dir="ltr">{route === 'vpn' ? '—' : formatBytes(direct(d))}</td><td dir="ltr">{formatBytes(amount(d))}</td></tr>)}</tbody></table>{!days.length && <div className="empty">{t('No matching records.', 'رکوردی مطابق فیلترها وجود ندارد.')}</div>}</div></Card>
  </>
}
