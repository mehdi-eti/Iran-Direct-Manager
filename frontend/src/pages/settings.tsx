import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowDownToLine, Copy, Database, FileKey, Power, Search } from 'lucide-react'
import { actions, api, download, type Adapter, type Configuration, type Dashboard as DashboardData, type Diagnostic, type DNS, type Event, type Settings as Preferences } from '../lib/api'
import { countryName, localDate, useText } from '../lib/i18n'
import { useOperation } from '../lib/use-operation'
import { Badge, Button, Card, Confirm, ErrorBox, Field, Input, Select, Toggle } from '../components/ui'
import { ActionBadge, EventList, Metric, PageHead } from './dashboard'
import { RuleEditor, SelectCountry, useLabels } from './rule-editor'

export function Countries({ data }: { data: DashboardData }) {
  const t = useText()
  const operation = useOperation()
  const [text, setText] = useState('')
  const [code, setCode] = useState('IR')
  const [reset, setReset] = useState(false)
  const [edit, setEdit] = useState<Configuration['rules'][number] | null | undefined>()
  const rows = data.configuration.rules.filter(rule => rule.type === 'country')
  const filtered = rows.filter(rule => `${rule.match} ${countryName(rule.match)}`.toLowerCase().includes(text.toLowerCase()))
  return <>
    <PageHead title={t('Country Routing','مسیریابی کشور')} description={t('Apply policies using country IPv4 and IPv6 allocations.','سیاست‌ها را با محدوده‌های IPv4 و IPv6 کشورها اعمال کنید.')}><Button variant="primary" onClick={() => setEdit(null)}>{t('Add country rule','افزودن قانون کشور')}</Button></PageHead>
    <ErrorBox error={operation.error}/>
    <div className="grid">
      <Card title={t('Country policies','سیاست کشورها')} extra={<Button disabled={operation.isPending} onClick={() => setReset(true)}>{t('Reset policies','بازنشانی سیاست‌ها')}</Button>}>
        <Input type="search" aria-label={t('Search countries','جستجوی کشورها')} placeholder={t('Search configured countries…','جستجوی کشورها…')} value={text} onChange={event => setText(event.target.value)} />
        {filtered.map(rule => <Metric key={rule.id} label={countryName(rule.match)}><div className="row"><ActionBadge action={rule.action}/><Toggle label={rule.name} checked={rule.enabled} disabled={operation.isPending} onChange={() => operation.mutate(() => api('/rules/'+rule.id+'/toggle','PATCH'))}/><Button onClick={() => setEdit(rule)}>{t('Edit','ویرایش')}</Button></div></Metric>)}
        {!filtered.length && <p className="empty">{t('No matching countries.','کشوری یافت نشد.')}</p>}
      </Card>
      <Card title={t('Database updates','به‌روزرسانی داده‌ها')} extra={<Database size={16}/>}>
        <form className="form" onSubmit={event => {event.preventDefault();operation.mutate(() => api('/countries/update','POST',{country:code}))}}>
          <Field label={t('Country to update','کشور برای به‌روزرسانی')}><SelectCountry value={code} onChange={setCode}/></Field>
          <div className="row"><Button type="submit" disabled={!code || operation.isPending}>{operation.isPending ? t('Working…','در حال انجام…') : t('Download country data','دریافت داده کشور')}</Button></div>
        </form>
        {data.geo.map(db => <div key={db.code} className="metric"><div><strong>{countryName(db.code)}</strong><div><small>{t('Last update','آخرین به‌روزرسانی')} {localDate(db.updated)}</small></div><div><small>{t('Next update','به‌روزرسانی بعدی')} {localDate(db.next)}</small></div></div><div><Badge>IPv4 {db.ipv4}</Badge> <Badge>IPv6 {db.ipv6}</Badge></div></div>)}
        <p className="foot-note">{t('Enabled country rules require downloaded data before routing can start.','قوانین فعال کشور پیش از شروع مسیریابی به داده‌های دریافتی نیاز دارند.')}</p>
      </Card>
    </div>
    {edit !== undefined && <RuleEditor rule={edit ?? {id:'',type:'country',name:'',match:'',action:'direct',priority:100,enabled:true,description:''}} onClose={() => setEdit(undefined)}/>}
    <Confirm open={reset} title={t('Restore country defaults?','پیش‌فرض کشورها بازیابی شود؟')} description={t('This replaces country policies with the enabled Iran Direct rule.','تمام سیاست‌های کشور با قانون فعال مسیر مستقیم ایران جایگزین می‌شوند.')} confirmLabel={t('Reset','بازنشانی')} onCancel={() => setReset(false)} onConfirm={() => operation.mutate(() => api('/countries/rules','PUT',[{name:'Iran',type:'country',match:'IR',action:'direct',enabled:true,priority:100,description:''}]))}/>
  </>
}
export function WireGuard({ data }: { data: DashboardData }) {
  const t = useText()
  const operation = useOperation()
  const [file, setFile] = useState<{name:string;content:string}>()
  const [name, setName] = useState('')
  const { configuration: config, engine } = data
  const profile = config.tunnels.find(tunnel => tunnel.id === config.tunnelId)
  return <>
    <PageHead title="WireGuard" description={t('Import a tunnel exported from WireGuard for Windows.','یک تونل خروجی از وایرگارد ویندوز وارد کنید.')}/>
    <ErrorBox error={operation.error}/>
    <div className="grid">
      <Card title={t('Selected tunnel','تونل انتخاب‌شده')}>
        {profile ? <>
          <Field label={t('Profile','پروفایل')}><Select value={profile.id} disabled={operation.isPending} onChange={event => operation.mutate(() => api('/wireguard/selection','PUT',{id:event.target.value}))}>{config.tunnels.map(tunnel => <option value={tunnel.id} key={tunnel.id}>{tunnel.name}</option>)}</Select></Field>
          <Metric label={t('Endpoint','نقطه پایانی')}><code dir="ltr" className="mono">{profile.host.includes(':') ? '['+profile.host+']' : profile.host}:{profile.port}</code></Metric>
          <Metric label={t('Peer public key','کلید عمومی همتا')}><code dir="ltr" className="mono">{profile.publicKey}</code></Metric>
          <Metric label={t('Handshake','تبادل اولیه')}><span>{t('Unobserved','مشاهده نشده')}</span></Metric>
          <div className="form-actions"><Button variant="primary" disabled={operation.isPending} onClick={() => operation.mutate(() => api('/wireguard/'+(engine.running ? 'disconnect' : 'connect'),'POST'))}><Power size={16}/>{engine.running ? t('Disconnect','قطع اتصال') : t('Connect','اتصال')}</Button></div>
        </> : <p className="empty">{t('Import a profile to configure WireGuard.','برای تنظیم وایرگارد یک پروفایل وارد کنید.')}</p>}
      </Card>
      <Card title={t('Import configuration','وارد کردن پیکربندی')} extra={<FileKey size={18}/>}>
        <form className="form" onSubmit={event => {event.preventDefault();if (file) operation.mutate(async () => {
          await api('/wireguard/import','POST',{ name,config:file.content });setFile(undefined);setName('')
        })}}>
          <div className="field"><span>{t('Configuration file','فایل پیکربندی')}</span><div><Button disabled={operation.isPending} onClick={() => operation.mutate(async () => {
            if (!window.go?.main.Desktop) throw Error(t('The desktop file picker is unavailable.','انتخاب فایل در دسترس نیست.'))
            const selected = await window.go.main.Desktop.ChooseWireGuardFile()
            if (selected.error) throw Error(selected.error)
            if (selected.name) {setFile(selected);setName(selected.name.replace(/\.conf$/i,''))}
          })}>{t('Choose file','انتخاب فایل')}</Button></div></div>
          {file && <small>{file.name}</small>}
          <Field label={t('Profile name','نام پروفایل')}><Input value={name} onChange={event => setName(event.target.value)} maxLength={128} required/></Field>
          <Button type="submit" disabled={!file || !name.trim() || operation.isPending}>{t('Import profile','وارد کردن پروفایل')}</Button>
        </form>
        <p className="foot-note">{t('Private keys stay on this PC and are encrypted with Windows DPAPI. Disconnect other active VPN tunnels before connecting.','کلیدهای خصوصی با DPAPI ویندوز محافظت می‌شوند. پیش از اتصال تونل‌های فعال دیگر را قطع کنید.')}</p>
      </Card>
    </div>
  </>
}
export function DNSPage({ configuration, running }: { configuration: DNS; running: boolean }) {
  const t = useText()
  const operation = useOperation()
  const [value, setValue] = useState(configuration)
  const [saved, setSaved] = useState(false)
  const usesServer = value.mode === 'direct' || value.mode === 'custom'
  return <>
    <PageHead title={t('DNS Settings','تنظیمات DNS')} description={t('Choose which resolver handles ordinary DNS while routing is active.','حل‌کننده DNS را برای زمان فعال بودن مسیریابی انتخاب کنید.')}/>
    <div className="grid"><Card title={t('Resolver policy','سیاست حل‌کننده')}>
      <ErrorBox error={operation.error}/>
      <form className="form" onSubmit={event => {event.preventDefault();operation.mutate(async () => {await api('/dns/settings','PUT',value);setSaved(true)})}}>
        <Field label={t('DNS mode','حالت DNS')}><Select value={value.mode} onChange={event => setValue({...value,mode:event.target.value})}><option value="vpn">{t('WireGuard profile DNS','DNS پروفایل وایرگارد')}</option><option value="system">{t('Windows system DNS','DNS سیستم ویندوز')}</option><option value="custom">{t('Custom resolver through VPN','حل‌کننده سفارشی از طریق VPN')}</option><option value="direct">{t('Direct resolver','حل‌کننده مستقیم')}</option></Select></Field>
        {usesServer && <Field label={t('Primary resolver','حل‌کننده اصلی')}><Input dir="ltr" value={value.server} required onChange={event => setValue({...value,server:event.target.value})} placeholder="https://resolver.example/dns-query"/></Field>}
        <Field label={t('Resolver for Direct domain rules (optional)','حل‌کننده قوانین دامنه مستقیم (اختیاری)')}><Input dir="ltr" value={value.directServer} onChange={event => setValue({...value,directServer:event.target.value})}/></Field>
        <div className="form-actions"><Button type="submit" variant="primary" disabled={operation.isPending}>{t('Save DNS settings','ذخیره تنظیمات DNS')}</Button></div>
        {saved && <small role="status">{t('DNS settings saved.','تنظیمات DNS ذخیره شد.')}</small>}
      </form>
    </Card>
    <Card title={t('Cache and privacy','حافظه نهان و حریم خصوصی')}><div className="stack subtle">
      <p>{t('Use an IPv4 or IPv6 resolver address, HTTPS URL, or TLS URL. Resolver hostnames and WireGuard endpoint hostnames bootstrap through the Windows resolver.','از نشانی IPv4 یا IPv6، نشانی HTTPS یا TLS استفاده کنید. نام میزبان حل‌کننده و وایرگارد با حل‌کننده ویندوز تعیین می‌شود.')}</p>
      <p>{t('Applications using their own encrypted DNS can bypass the managed resolver. DNS leak status is unverified.','برنامه‌هایی که DNS رمزنگاری‌شده خود را دارند ممکن است از حل‌کننده مدیریت‌شده عبور نکنند. وضعیت نشت بررسی نشده است.')}</p>
      <Button disabled={!running || operation.isPending} onClick={() => operation.mutate(() => api('/dns/flush','POST'))}>{t('Clear engine DNS cache','پاک‌کردن حافظه DNS موتور')}</Button>
    </div></Card></div>
  </>
}
export function Diagnostics() {
  const t = useText()
  const operation = useOperation()
  const [destination,setDestination] = useState('')
  const [result,setResult] = useState<Diagnostic>()
  const [copied,setCopied] = useState(false)
  const adapters = useQuery({ queryKey:['adapters'],queryFn:() => api<Adapter[]>('/diagnostics/network') })
  return <>
    <PageHead title={t('Network Diagnostics','عیب‌یابی شبکه')} description={t('Inspect routing decisions and detect competing adapters.','تصمیم‌های مسیریابی و رابط‌های متداخل را بررسی کنید.')}/>
    <div className="stack">
      <Card title={t('Destination lookup','بررسی مقصد')}>
        <form className="toolbar" onSubmit={event => {event.preventDefault();setCopied(false);setResult(undefined);operation.mutate(async () => setResult(await api<Diagnostic>('/diagnostics/route','POST',{destination})))}}>
          <Input className="search" dir="ltr" required aria-label={t('Domain or IP address','دامنه یا نشانی IP')} placeholder="bank.ir / 8.8.8.8" value={destination} onChange={event => setDestination(event.target.value)}/>
          <Button type="submit" variant="primary" disabled={operation.isPending}><Search size={16}/>{t('Inspect route','بررسی مسیر')}</Button>
          {result && <Button onClick={() => operation.mutate(async () => {await navigator.clipboard.writeText(JSON.stringify(result,null,2));setCopied(true)})}><Copy size={15}/>{copied ? t('Copied','کپی شد') : t('Copy details','کپی جزئیات')}</Button>}
        </form>
        <ErrorBox error={operation.error}/>
        {result && <>
          <Metric label={t('Normalized destination','مقصد نرمال‌شده')}><code className="mono" dir="ltr">{result.destination}</code></Metric>
          <Metric label={t('DNS information','اطلاعات DNS')}>{result.dns}</Metric>
          <Metric label={t('Actual outbound','مسیر خروجی واقعی')}>{t('Unobserved','مشاهده نشده')}</Metric>
          {result.resolved.map(item => <Metric key={item.ip ?? 'host'} label={item.ip ?? result.destination}><div className="row"><small>{item.countries.map(countryName).join(', ')}</small> {item.rule ? `${item.rule.name} (${item.rule.priority})` : t('Default route','مسیر پیش‌فرض')} <ActionBadge action={item.action}/></div></Metric>)}
          <p className="foot-note">{t('The first matching enabled rule determines the predicted route. Destinations with no match use the default route.','اولین قانون فعال مطابق، مسیر پیش‌بینی‌شده را تعیین می‌کند. مقصدهای بدون تطبیق از مسیر پیش‌فرض استفاده می‌کنند.')}</p>
        </>}
      </Card>
      <Card title={t('Windows adapters','رابط‌های ویندوز')} extra={<Button onClick={() => void adapters.refetch()}>{t('Refresh','بازخوانی')}</Button>}>
        <ErrorBox error={adapters.error}/>
        {adapters.isPending && <p role="status">{t('Loading adapters…','در حال دریافت رابط‌ها…')}</p>}
        {adapters.data?.map(adapter => <Metric key={adapter.name} label={adapter.name}><div className="row"><small>{adapter.description}</small><Badge tone={adapter.up && adapter.conflict ? 'warning' : 'muted'}>{adapter.up ? adapter.conflict ? t('Possible VPN conflict','تداخل احتمالی VPN') : t('Up','فعال') : t('Down','غیرفعال')}</Badge></div></Metric>)}
      </Card>
    </div>
  </>
}
export function Logs({ events }: { events: Event[] }) {
  const t = useText()
  const operation = useOperation()
  return <><PageHead title={t('Activity Logs','گزارش فعالیت')} description={t('Review routing changes and engine activity.','تغییرات مسیر و فعالیت موتور را بررسی کنید.')}><Button onClick={() => operation.mutate(() => download('/logs/export','activity.json','application/json'))}><ArrowDownToLine size={15}/>{t('Export logs','خروجی گزارش')}</Button></PageHead><ErrorBox error={operation.error}/><Card title={t('Activity','فعالیت')}><EventList events={events.slice().reverse()}/></Card></>
}
export function Settings({ configuration }: { configuration: Configuration }) {
  const t = useText()
  const labels = useLabels()
  const operation = useOperation()
  const [prefs,setPrefs] = useState<Preferences>({language:configuration.language,autoStart:configuration.autoStart,defaultOutbound:configuration.defaultOutbound})
  const [backup,setBackup] = useState<File>()
  return <>
    <PageHead title={t('Settings','تنظیمات')} description={t('Manage language, fallback routing, and startup behavior.','زبان، مسیریابی پیش‌فرض و رفتار آغازین را مدیریت کنید.')}/>
    <div className="grid"><Card title={t('Preferences','ترجیحات')}>
      <ErrorBox error={operation.error}/>
      <form className="form" onSubmit={event => {event.preventDefault();operation.mutate(() => api('/settings','PUT',prefs))}}>
        <Field label={t('Language','زبان')}><Select value={prefs.language} onChange={event => setPrefs({...prefs,language:event.target.value === 'fa' ? 'fa' : 'en'})}><option value="en">English</option><option value="fa">فارسی</option></Select></Field>
        <Field label={t('Default route','مسیر پیش‌فرض')}><Select value={prefs.defaultOutbound} onChange={event => { const route = actions.find(action => event.target.value === action);if (route) setPrefs({...prefs,defaultOutbound:route}) }}>{actions.map(action => <option value={action} key={action}>{labels.action[action]}</option>)}</Select></Field>
        <div className="row"><Toggle label={t('Start routing with the service','شروع مسیریابی همراه سرویس')} checked={prefs.autoStart} onChange={autoStart => setPrefs({...prefs,autoStart})}/>{t('Start routing with the service','شروع مسیریابی همراه سرویس')}</div>
        <div className="form-actions"><Button type="submit" variant="primary" disabled={operation.isPending}>{t('Save settings','ذخیره تنظیمات')}</Button></div>
      </form>
    </Card><Card title={t('Application lifecycle','چرخه برنامه')}><div className="stack">
      <p className="subtle">{t('Closing or minimizing keeps the app in the notification area. Exiting stops portable routing; installed routing continues in the service.','با بستن یا کوچک‌کردن پنجره، برنامه در ناحیه اعلان فعال می‌ماند. خروج، مسیریابی قابل‌حمل را متوقف می‌کند؛ مسیریابی نسخه نصب‌شده در سرویس ادامه می‌یابد.')}</p>
      <div className="row"><Button onClick={() => void window.go?.main.Desktop.Exit()}>{t('Exit window','خروج از پنجره')}</Button><Button onClick={() => operation.mutate(async () => {await api('/engine/stop','POST');await window.go?.main.Desktop.Exit()})}>{t('Stop routing and exit','توقف مسیریابی و خروج')}</Button></div>
    </div></Card>
    <Card title={t('Configuration backup','پشتیبان پیکربندی')}><div className="stack">
      <p className="subtle">{t('Back up rules, preferences, and DNS settings. Keep original WireGuard profiles separately.','از قوانین، ترجیحات و DNS پشتیبان بگیرید. فایل‌های اصلی وایرگارد را جداگانه نگه دارید.')}</p>
      <div className="row"><Button onClick={() => operation.mutate(() => download('/settings/backup','configuration.json','application/json'))}>{t('Download backup','دریافت پشتیبان')}</Button>
      <label className="field">{t('Restore from file','بازیابی از فایل')}<Input type="file" accept=".json" disabled={operation.isPending} onChange={event => {setBackup(event.target.files?.[0]);event.target.value=''}}/></label></div>
    </div></Card></div>
    <Confirm open={!!backup} title={t('Restore configuration?','پیکربندی بازیابی شود؟')} description={t('The backup will replace the current rules, preferences, and DNS settings.','پشتیبان جایگزین قوانین، ترجیحات و تنظیمات DNS فعلی می‌شود.')} confirmLabel={t('Restore','بازیابی')} onCancel={() => setBackup(undefined)} onConfirm={() => {
      if (backup) operation.mutate(async () => {
        if (backup.size > 2_000_000) throw Error(t('Choose a backup smaller than 2 MB.','پشتیبانی کوچک‌تر از ۲ مگابایت انتخاب کنید.'))
        await api('/settings/restore','POST',JSON.parse(await backup.text()))
      })
    }}/>
  </>
}
export function About() {
  const t = useText()
  return <><PageHead title={t('About','درباره')} description="Iran Direct Manager"/><Card title="Iran Direct Manager 0.1.0"><div className="stack subtle"><p>{t('Windows desktop routing with WireGuard and sing-box.','مسیریابی ویندوز با وایرگارد و sing-box.')}</p><p>{t('Routing uses the destination IP and available hostname metadata. Encrypted Client Hello and applications that hide hostnames can limit domain matching.','مسیریابی از نشانی مقصد و نام میزبان موجود استفاده می‌کند. رمزنگاری نام میزبان می‌تواند تطبیق دامنه را محدود کند.')}</p></div></Card></>
}
