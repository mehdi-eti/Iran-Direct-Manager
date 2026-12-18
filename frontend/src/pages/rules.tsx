import { useState } from 'react'
import { ArrowDownToLine, ArrowUpFromLine, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { actions, api, download, kinds, type ImportRow, type Rule } from '../lib/api'
import { useText } from '../lib/i18n'
import { useOperation } from '../lib/use-operation'
import { Button, Confirm, ErrorBox, Input, Modal, Select, Toggle } from '../components/ui'
import { ActionBadge, PageHead } from './dashboard'
import { RuleEditor, useLabels } from './rule-editor'

function ImportRules({ close }: { close: () => void }) {
  const t = useText()
  const operation = useOperation()
  const [source, setSource] = useState<{ text:string; format:string }>()
  const [preview, setPreview] = useState<ImportRow[]>()
  const [applied, setApplied] = useState(false)
  return <Modal open onClose={close} title={t('Import rules','وارد کردن قوانین')} description={t('Preview a JSON or CSV export before adding its valid rules.','قوانین JSON یا CSV را پیش از افزودن بررسی کنید.')}>
    <div className="form">
      <Input type="file" accept=".json,.csv" aria-label={t('Choose rules file','انتخاب فایل قوانین')} disabled={operation.isPending} onChange={event => {
        const file = event.target.files?.[0]
        if (!file) return
        setApplied(false);setPreview(undefined);setSource(undefined)
        operation.mutate(async () => {
          if (file.size > 400000) throw Error(t('Choose a file smaller than 400 KB.','فایلی کوچک‌تر از ۴۰۰ کیلوبایت انتخاب کنید.'))
          const source = { text:await file.text(), format:file.name.toLowerCase().endsWith('.csv') ? 'csv' : 'json' }
          const rows = await api<ImportRow[]>('/rules/import','POST',{...source,confirm:false})
          setSource(source);setPreview(rows)
        })
      }}/>
      <ErrorBox error={operation.error}/>
      {preview && <div className="scroll-list" role="status">{preview.length === 0 ? t('The file has no rules.','فایل قانونی ندارد.') : preview.map(row => <div className="activity" key={row.row}><span>{row.row}. {row.rule.name}</span><small>{row.error ?? (row.conflicts?.length ? t('Overlaps','هم‌پوشانی') + ': ' + row.conflicts.map(r => r.name).join(', ') : applied ? t('Added','اضافه شد') : t('Ready','آماده'))}</small></div>)}</div>}
      <div className="form-actions"><Button onClick={close}>{t('Close','بستن')}</Button>
        {!applied && <Button variant="primary" disabled={operation.isPending || !preview?.some(row => !row.error) || !source} onClick={() => operation.mutate(async () => {
          setPreview(await api<ImportRow[]>('/rules/import','POST',{...source,confirm:true}));setApplied(true)
        })}>{t('Add valid rules','افزودن قوانین معتبر')}</Button>}
      </div>
    </div>
  </Modal>
}
export function Routing({ rules }: { rules: Rule[] }) {
  const t = useText()
  const labels = useLabels()
  const operation = useOperation()
  const [text, setText] = useState('')
  const [type, setType] = useState('')
  const [action, setAction] = useState('')
  const [direction, setDirection] = useState('descending')
  const [selected, setSelected] = useState<string[]>([])
  const [editing, setEditing] = useState<Rule | null | undefined>()
  const [remove, setRemove] = useState<string[]>([])
  const [showImport, setShowImport] = useState(false)
  const rows = rules.filter(row => (!type || row.type === type) && (!action || row.action === action) &&
    `${row.name} ${row.match}`.toLowerCase().includes(text.toLowerCase())).sort((a,b) => direction === 'ascending' ? a.priority-b.priority : b.priority-a.priority)
  const visibleSelected = selected.filter(id => rules.some(rule => rule.id === id))
  function bulk(ids: string[], action: string) {
    operation.mutate(async () => {await api('/rules/bulk','POST',{ ids,action });setSelected([])})
  }
  return <>
    <PageHead title={t('Routing Rules','قوانین مسیریابی')} description={t('Control which domains and IP ranges use Direct, VPN, or Block.','مسیر مستقیم، VPN یا مسدود را برای دامنه‌ها و IPها تعیین کنید.')}><Button variant="primary" onClick={() => setEditing(null)}><Plus size={16}/>{t('Create rule','ایجاد قانون')}</Button></PageHead>
    <div className="toolbar">
      <Input type="search" className="search" aria-label={t('Search rules','جستجوی قوانین')} placeholder={t('Search rules…','جستجوی قوانین…')} value={text} onChange={event => setText(event.target.value)}/>
      <Select aria-label={t('Rule type filter','فیلتر نوع قانون')} value={type} onChange={event => setType(event.target.value)}><option value="">{t('All types','همه انواع')}</option>{kinds.map(key => <option key={key} value={key}>{labels.types[key]}</option>)}</Select>
      <Select aria-label={t('Routing action filter','فیلتر عمل مسیریابی')} value={action} onChange={event => setAction(event.target.value)}><option value="">{t('All actions','همه اعمال')}</option>{actions.map(key => <option key={key} value={key}>{labels.action[key]}</option>)}</Select>
      <Select aria-label={t('Sort priority','مرتب‌سازی اولویت')} value={direction} onChange={event => setDirection(event.target.value)}><option value="descending">{t('Highest priority','اولویت بیشتر')}</option><option value="ascending">{t('Lowest priority','اولویت کمتر')}</option></Select>
      <Button onClick={() => setShowImport(true)}><ArrowUpFromLine size={15}/>{t('Import','وارد کردن')}</Button>
      <Button onClick={() => operation.mutate(() => download('/rules/export','rules.json','application/json'))}><ArrowDownToLine size={15}/>JSON</Button>
      <Button onClick={() => operation.mutate(() => download('/rules/export?format=csv','rules.csv','text/csv'))}><ArrowDownToLine size={15}/>CSV</Button>
    </div>
    {visibleSelected.length > 0 && <div className="toolbar"><small>{visibleSelected.length} {t('selected','انتخاب شده')}</small><Button disabled={operation.isPending} onClick={() => bulk(visibleSelected,'enable')}>{t('Enable','فعال‌سازی')}</Button><Button disabled={operation.isPending} onClick={() => bulk(visibleSelected,'disable')}>{t('Disable','غیرفعال‌سازی')}</Button><Button variant="danger" onClick={() => setRemove(visibleSelected)}>{t('Delete','حذف')}</Button></div>}
    <ErrorBox error={operation.error}/>
    <div className="table-wrap">
      <table><thead><tr>
        <th><input type="checkbox" aria-label={t('Select visible rules','انتخاب قوانین قابل مشاهده')} checked={rows.length > 0 && rows.every(row => selected.includes(row.id))} onChange={event => setSelected(event.target.checked ? Array.from(new Set([...selected,...rows.map(row => row.id)])) : selected.filter(id => !rows.some(row => row.id === id)))}/></th>
        {[t('Name','نام'),t('Type','نوع'),t('Match','تطبیق'),t('Action','عمل'),t('Priority','اولویت'),t('Enabled','فعال'),t('Manage','مدیریت')].map(label => <th key={label}>{label}</th>)}
      </tr></thead><tbody>
        {rows.map(rule => <tr key={rule.id}>
          <td><input type="checkbox" aria-label={t('Select ','انتخاب ') + rule.name} checked={selected.includes(rule.id)} onChange={event => setSelected(event.target.checked ? [...selected,rule.id] : selected.filter(id => id !== rule.id))}/></td>
          <td><strong>{rule.name}</strong>{rule.description && <div><small>{rule.description}</small></div>}</td><td>{labels.types[rule.type]}</td><td><code dir="ltr">{rule.match}</code></td><td><ActionBadge action={rule.action}/></td><td>{rule.priority}</td>
          <td><Toggle label={t('Enable ','فعال کردن ') + rule.name} checked={rule.enabled} disabled={operation.isPending} onChange={() => operation.mutate(() => api('/rules/' + rule.id + '/toggle','PATCH'))}/></td>
          <td><div className="row"><Button variant="ghost" aria-label={t('Edit ','ویرایش ') + rule.name} onClick={() => setEditing(rule)}><Pencil size={15}/></Button><Button variant="ghost" aria-label={t('Delete ','حذف ') + rule.name} onClick={() => setRemove([rule.id])}><Trash2 size={15}/></Button></div></td>
        </tr>)}
        {rows.length === 0 && <tr><td colSpan={8}><div className="empty"><Search className="empty-icon" size={22}/>{t('No matching rules.','قانون مطابقی وجود ندارد.')}</div></td></tr>}
      </tbody></table>
    </div>
    <p className="foot-note">{t('Evaluation order: exact IP, IP range, exact domain, suffix, keyword, country, default route.','ترتیب بررسی: IP دقیق، محدوده IP، دامنه دقیق، پسوند، کلیدواژه، کشور، مسیر پیش‌فرض.')}</p>
    {editing !== undefined && <RuleEditor rule={editing} onClose={() => setEditing(undefined)}/>}
    {showImport && <ImportRules close={() => setShowImport(false)}/>}
    <Confirm open={remove.length > 0} title={t('Delete selected rules?','قوانین انتخاب‌شده حذف شوند؟')} description={t('These rules will be removed from the routing policy.','این قوانین از سیاست مسیریابی حذف می‌شوند.')} onCancel={() => setRemove([])} onConfirm={() => {bulk(remove,'delete');setRemove([])}}/>
  </>
}
