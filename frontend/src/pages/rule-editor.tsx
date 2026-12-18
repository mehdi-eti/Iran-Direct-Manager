import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useQuery } from '@tanstack/react-query'
import { z } from 'zod'
import { Button, ErrorBox, Field, Input, Modal, Select, Toggle } from '../components/ui'
import { actions, api, kinds, type Action, type Kind, type Rule } from '../lib/api'
import { countryName, useText } from '../lib/i18n'
import { useOperation } from '../lib/use-operation'

function ipVersion(value: string) {
  if (/^(0|[1-9]\d{0,2})(\.(0|[1-9]\d{0,2})){3}$/.test(value) && value.split('.').every(part => Number(part) <= 255)) return 4
  if (!value.includes(':') || !/^[0-9a-f:.]+$/i.test(value)) return 0
  try { new URL('http://[' + value + ']'); return 6 } catch { return 0 }
}
function matchValid(kind: Kind, raw: string) {
  if (kind === 'country') return /^[a-z]{2}$/i.test(raw)
  if (kind === 'keyword') return /^[a-z0-9.-]{1,63}$/i.test(raw.replace(/^keyword:/,''))
  if (kind === 'ip') return ipVersion(raw) > 0
  if (kind === 'cidr') {
    const [address,prefix,extra] = raw.split('/')
    const version = ipVersion(address)
    return extra === undefined && version > 0 && /^\d+$/.test(prefix ?? '') && Number(prefix) <= (version === 4 ? 32 : 128)
  }
  const host = kind === 'suffix' ? raw.replace(/^(suffix:)?(\*\.)?/,'') : raw
  if (/[\s:/@?#%\\]/.test(host) || ipVersion(host)) return false
  try {
    const labels = new URL('http://' + host).hostname.replace(/\.$/,'').split('.')
    return labels.length > 1 && labels.every(label => /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/i.test(label))
  } catch { return false }
}

export function useLabels() {
  const t = useText()
  const types: Record<Kind, string> = { domain: t('Exact domain','دامنه دقیق'),suffix:t('Domain suffix','پسوند دامنه'),keyword:t('Domain keyword','کلیدواژه دامنه'),ip:t('IP address','نشانی IP'),cidr:t('IP range (CIDR)','محدوده IP'),country:t('Country','کشور') }
  const action: Record<Action, string> = { direct:t('Direct','مستقیم'), vpn:'VPN', block:t('Block','مسدود') }
  return { types, action }
}
export function SelectCountry({ value, onChange, codes }: { value: string; onChange: (value: string) => void; codes?: string[] }) {
  const t = useText()
  const countries = useQuery({ queryKey: ['countries'], queryFn: () => api<string[]>('/countries'), enabled: !codes })
  return <Select value={value} onChange={event => onChange(event.target.value)} required>
    <option value="">{t('Select a country', 'انتخاب کشور')}</option>
    {(codes ?? countries.data ?? []).map(code => <option key={code} value={code}>{countryName(code)} ({code})</option>)}
  </Select>
}
export function RuleEditor({ rule, onClose }: { rule: Rule | null; onClose: () => void }) {
  const t = useText()
  const { types, action } = useLabels()
  const operation = useOperation()
  const [conflicts, setConflicts] = useState<{ candidate: Rule; overlaps: Rule[] }>()
  const schema = z.object({
    name: z.string().trim().min(1,t('Enter a rule name','نام قانون را وارد کنید')).max(128),
    type: z.enum(kinds),
    match: z.string().trim().min(1,t('Enter a match value','مقدار را وارد کنید')).max(253),
    action: z.enum(actions),
    priority: z.number().int().min(0).max(10000),
    description: z.string().max(512),
    enabled: z.boolean(),
  }).superRefine((form, ctx) => {
    if (form.match && !matchValid(form.type,form.match)) ctx.addIssue({code:'custom',path:['match'],message:t('Enter a valid match for the selected rule type.','مقدار معتبری برای نوع قانون انتخاب‌شده وارد کنید.')})
  })
  const { register, watch, setValue, handleSubmit, formState: { errors } } = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema), mode: 'onChange',
    defaultValues: rule ?? { name:'',type:'domain',match:'',action:'direct',priority:100,description:'',enabled:true },
  })
  const kind = watch('type')
  const labels = { domain:'example.com',suffix:'*.example.com',keyword:'bank',ip:'8.8.8.8',cidr:'2001:db8::/32',country:'IR' }
  const save = async (candidate: Rule) => {
    await api(rule?.id ? '/rules/' + rule.id : '/rules', rule?.id ? 'PUT' : 'POST', candidate)
    onClose()
  }
  return <Modal open onClose={onClose} title={rule?.id ? t('Edit rule','ویرایش قانون') : t('Create rule','ایجاد قانون')} description={t('Higher priority wins within the same match type.','اولویت بالاتر در یک نوع تطبیق برنده است.')}>
    <form className="form" onChange={() => setConflicts(undefined)} onSubmit={handleSubmit(value => operation.mutate(async () => {
      const result = await api<{rule:Rule;conflicts:Rule[]}>('/rules/validate','POST',{ ...value,id:rule?.id ?? '' })
      if (result.conflicts.length) setConflicts({candidate:result.rule,overlaps:result.conflicts})
      else await save(result.rule)
    }))}>
      <Field label={t('Rule name','نام قانون')}><Input autoFocus {...register('name')}/></Field>
      <div className="form-grid">
        <Field label={t('Rule type','نوع قانون')}><Select {...register('type')}>{kinds.map(key => <option key={key} value={key}>{types[key]}</option>)}</Select></Field>
        <Field label={t('Match value','مقدار تطبیق')}>{kind === 'country' ? <SelectCountry value={watch('match')} onChange={value => { setConflicts(undefined);setValue('match',value,{shouldValidate:true}) }}/>:<Input dir="ltr" placeholder={labels[kind]} {...register('match')}/>}</Field>
        <Field label={t('Routing action','عمل مسیریابی')}><Select {...register('action')}>{actions.map(key => <option key={key} value={key}>{action[key]}</option>)}</Select></Field>
        <Field label={t('Priority','اولویت')}><Input type="number" min={0} max={10000} {...register('priority',{valueAsNumber:true})}/></Field>
      </div>
      <Field label={t('Description','توضیحات')}><textarea className="input" rows={2} {...register('description')}/></Field>
      <div className="row"><Toggle label={t('Enabled','فعال')} checked={watch('enabled')} onChange={enabled => {setConflicts(undefined);setValue('enabled',enabled)}}/>{t('Enabled','فعال')}</div>
      <ErrorBox error={Object.values(errors).find(error => error?.message)?.message ?? operation.error}/>
      {conflicts && <div role="status" className="error"><div><strong>{t('Overlapping rules','قوانین هم‌پوشان')}</strong>
        <ul className="list">{conflicts.overlaps.map(other => {
          const order = ['ip','cidr','domain','suffix','keyword','country']
          const proposed = conflicts.candidate
          const winner = (order.indexOf(proposed.type) - order.indexOf(other.type) || other.priority - proposed.priority || (proposed.id ? proposed.id.localeCompare(other.id) : 0))
          return <li key={other.id}>{other.name} · {winner < 0 ? action[proposed.action] : winner > 0 ? action[other.action] : t('Saved rule ID breaks this tie','شناسه قانون تساوی را می‌شکند')}</li>
        })}</ul></div></div>}
      <div className="form-actions"><Button onClick={onClose}>{t('Cancel','انصراف')}</Button>
        {conflicts ? <Button variant="primary" disabled={operation.isPending} onClick={() => operation.mutate(() => save(conflicts.candidate))}>{t('Save with overlaps','ذخیره با هم‌پوشانی')}</Button> : <Button type="submit" variant="primary" disabled={operation.isPending}>{t('Save rule','ذخیره قانون')}</Button>}
      </div>
    </form>
  </Modal>
}
