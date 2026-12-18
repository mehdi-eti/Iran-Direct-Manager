import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './app'
import type { Dashboard } from './lib/api'

afterEach(() => {
  cleanup()
  delete window.go
  document.documentElement.lang = 'en'
  document.documentElement.dir = 'ltr'
})
it('imports a selected WireGuard configuration through the desktop picker', async () => {
  const snapshot: Dashboard = {
    configuration: { language:'en',defaultOutbound:'vpn',autoStart:false,rules:[],tunnelId:'',tunnels:[],dns:{mode:'vpn',server:'',directServer:''},events:[] },
    engine:{running:false,tun:false,handshake:'unobserved'},geo:[],
  }
  const request = vi.fn(async (_method:string,path:string) => {
    if (path.endsWith('/changes')) return {status:204,body:''}
    return {status:200,body:JSON.stringify(path.endsWith('/dashboard') ? snapshot : {})}
  })
  const choose = vi.fn(async () => ({name:'wire7536-peer2.conf',content:'[Interface]\nPrivateKey=test',error:''}))
  window.go = {main:{Desktop:{Request:request,Exit:async () => {},ChooseWireGuardFile:choose}}}
  render(<QueryClientProvider client={new QueryClient({defaultOptions:{queries:{retry:false}}})}><MemoryRouter initialEntries={['/wireguard']}><App/></MemoryRouter></QueryClientProvider>)
  await userEvent.click(await screen.findByRole('button',{name:'Choose file'}))
  expect(await screen.findByText('wire7536-peer2.conf')).toBeTruthy()
  await userEvent.click(screen.getByRole('button',{name:'Import profile'}))
  await waitFor(() => expect(request).toHaveBeenCalledWith('POST','/api/v1/wireguard/import',JSON.stringify({name:'wire7536-peer2',config:'[Interface]\nPrivateKey=test'})))
  expect(screen.getByRole('heading',{name:'WireGuard'})).toBeTruthy()
})
it('recovers the dashboard after a service error', async () => {
  const snapshot: Dashboard = {
    configuration: { language:'en',defaultOutbound:'vpn',autoStart:false,rules:[],tunnelId:'',tunnels:[],dns:{mode:'vpn',server:'',directServer:''},events:[] },
    engine:{running:false,tun:false,handshake:'unobserved'},geo:[],
  }
  let available = false
  const request = vi.fn(async (_method: string, path: string) => {
    if (path.endsWith('/changes')) return {status:204,body:''}
    return available ? {status:200,body:JSON.stringify(snapshot)} : {status:503,body:'{"error":"Service is starting"}'}
  })
  window.go = {main:{Desktop:{Request:request,Exit:async () => {},ChooseWireGuardFile:async () => ({name:'',content:'',error:''})}}}
  render(<QueryClientProvider client={new QueryClient({defaultOptions:{queries:{retry:false}}})}><MemoryRouter><App/></MemoryRouter></QueryClientProvider>)
  expect(screen.getByRole('status').textContent).toContain('Loading')
  expect((await screen.findByRole('alert')).textContent).toContain('Service is starting')
  available=true
  await userEvent.click(screen.getByRole('button',{name:'Retry'}))
  expect(await screen.findByRole('heading',{name:'Routing engine offline'})).toBeTruthy()
})
