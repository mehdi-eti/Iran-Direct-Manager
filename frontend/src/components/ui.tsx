import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from 'react'
import * as Dialog from '@radix-ui/react-dialog'
import * as AlertDialog from '@radix-ui/react-alert-dialog'
import * as SwitchPrimitive from '@radix-ui/react-switch'
import { X, TriangleAlert } from 'lucide-react'
import { clsx } from 'clsx'
import { twMerge } from 'tailwind-merge'
import { useText } from '../lib/i18n'

export function cn(...values: Parameters<typeof clsx>) { return twMerge(clsx(...values)) }
export function Button({ className, variant = 'secondary', type = 'button', ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'secondary' | 'primary' | 'ghost' | 'danger' }) {
  return <button type={type} className={cn('button', 'button-' + variant, className)} {...props} />
}
export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn('input', className)} {...props} />
}
export function Select({ className, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select className={cn('input', className)} {...props} />
}
export function Badge({ children, tone = 'muted' }: { children: ReactNode; tone?: string }) {
  return <span className={'badge badge-' + tone}>{children}</span>
}
export function Toggle({ label, checked, onChange, disabled }: { label: string; checked: boolean; onChange: (value: boolean) => void; disabled?: boolean }) {
  return <SwitchPrimitive.Root className="switch" aria-label={label} checked={checked} onCheckedChange={onChange} disabled={disabled}><SwitchPrimitive.Thumb className="switch-thumb" /></SwitchPrimitive.Root>
}
export function Modal({ open, onClose, title, description, children }: { open: boolean; onClose: () => void; title: string; description: string; children: ReactNode }) {
  const t = useText()
  return <Dialog.Root open={open} onOpenChange={value => !value && onClose()}>
    <Dialog.Portal><Dialog.Overlay className="overlay" /><Dialog.Content className="modal">
      <div className="modal-head"><Dialog.Title>{title}</Dialog.Title><Dialog.Close asChild><Button variant="ghost" aria-label={t('Close', 'بستن')}><X size={18}/></Button></Dialog.Close></div>
      <Dialog.Description className="subtle">{description}</Dialog.Description>
      {children}
    </Dialog.Content></Dialog.Portal>
  </Dialog.Root>
}
export function Confirm({ open, onCancel, onConfirm, title, description, confirmLabel }: { open: boolean; onCancel: () => void; onConfirm: () => void; title: string; description: string; confirmLabel?: string }) {
  const t = useText()
  return <AlertDialog.Root open={open} onOpenChange={value => !value && onCancel()}><AlertDialog.Portal>
    <AlertDialog.Overlay className="overlay" /><AlertDialog.Content className="modal">
      <AlertDialog.Title>{title}</AlertDialog.Title><AlertDialog.Description className="subtle">{description}</AlertDialog.Description>
      <div className="form-actions"><AlertDialog.Cancel asChild><Button>{t('Cancel', 'انصراف')}</Button></AlertDialog.Cancel>
      <AlertDialog.Action asChild><Button variant="danger" onClick={onConfirm}>{confirmLabel ?? t('Delete', 'حذف')}</Button></AlertDialog.Action></div>
    </AlertDialog.Content>
  </AlertDialog.Portal></AlertDialog.Root>
}
export function ErrorBox({ error }: { error: unknown }) {
  return error ? <div role="alert" className="error"><TriangleAlert size={17}/><span>{error instanceof Error ? error.message : String(error)}</span></div> : null
}
export function Field({ label, children }: { label: string; children: ReactNode }) {
  return <label className="field"><span>{label}</span>{children}</label>
}
export function Card({ title, extra, children }: { title: string; extra?: ReactNode; children: ReactNode }) {
  return <section className="card"><header className="card-head"><h2>{title}</h2>{extra}</header>{children}</section>
}
