export const kinds = ['domain', 'suffix', 'keyword', 'ip', 'cidr', 'country'] as const
export const actions = ['direct', 'vpn', 'block'] as const
export type Kind = typeof kinds[number]
export type Action = typeof actions[number]
export interface Rule {
  id: string
  name: string
  type: Kind
  match: string
  action: Action
  enabled: boolean
  priority: number
  description: string
  createdAt?: string
  updatedAt?: string
}
export interface DNS { mode: string; server: string; directServer: string }
export interface Tunnel { id: string; name: string; host: string; port: number; publicKey: string; addresses: string[]; allowed: string[]; dns: string[] | null }
export interface Event { at: string; message: string }
export interface Geo { code: string; ipv4: number; ipv6: number; updated: string; next: string }
export interface Settings { defaultOutbound: Action; language: 'en' | 'fa'; autoStart: boolean }
export interface Configuration extends Settings { rules: Rule[]; tunnelId: string; tunnels: Tunnel[]; dns: DNS; events: Event[] }
export interface Dashboard { configuration: Configuration; engine: { running: boolean; tun: boolean; handshake: string; since?: string }; geo: Geo[] }
export interface ImportRow { row: number; rule: Rule; error?: string; conflicts?: Rule[] }
export interface Diagnostic {
  destination: string
  dns: string
  actual: string
  resolved: { ip?: string; countries: string[]; action: Action; rule?: Rule; reason: string }[]
}
export interface Adapter { name: string; description: string; up: boolean; conflict: boolean; metric4: number; metric6: number }
declare global {
  interface Window { go?: { main: { Desktop: { Request(method: string, path: string, body: string): Promise<{ status: number; body: string }>; Exit(): Promise<void>; ChooseWireGuardFile(): Promise<{name:string;content:string;error:string}> } } } }
}
async function request(path: string, method: string, body?: unknown) {
  const desktop = window.go?.main.Desktop
  if (!desktop) throw new Error('Open Iran Direct Manager from the Windows desktop application.')
  const result = await desktop.Request(method, '/api/v1' + path, body === undefined ? '' : JSON.stringify(body))
  if (result.status >= 400) {
    let message = 'The request could not be completed.'
    try { message = JSON.parse(result.body).error || message } catch { /* The transport can return an empty response. */ }
    throw new Error(message)
  }
  return result.body
}
export async function api<T = unknown>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const raw = await request(path, method, body)
  return raw ? JSON.parse(raw) as T : undefined as T
}
export async function download(path: string, file: string, contentType: string) {
  const text = await request(path, 'GET')
  const url = URL.createObjectURL(new Blob([text], { type: contentType }))
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = file
  anchor.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
export const dashboardKey = ['dashboard'] as const
