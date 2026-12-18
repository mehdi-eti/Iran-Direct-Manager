import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { Routing } from './rules'
import type { Rule } from '../lib/api'

beforeEach(() => vi.stubGlobal('ResizeObserver', class {
  observe() {}
  unobserve() {}
  disconnect() {}
}))
afterEach(() => { cleanup(); delete window.go; vi.unstubAllGlobals() })
const rule: Rule = { id:'one',name:'Bank',type:'domain',match:'bank.ir',action:'vpn',enabled:true,priority:100,description:'' }
function setup(rows: Rule[] = [rule]) {
  const request = vi.fn(async (_method: string, path: string, body: string) => {
    return { status:200,body:path.endsWith('/validate') ? JSON.stringify({rule:JSON.parse(body),conflicts:[]}) : '{}' }
  })
  window.go = { main:{Desktop:{Request:request,Exit: async () => {},ChooseWireGuardFile:async () => ({name:'',content:'',error:''})}} }
  render(<QueryClientProvider client={new QueryClient()}><Routing rules={rows}/></QueryClientProvider>)
  return { request, user:userEvent.setup() }
}
it('edits the routing action and priority through the desktop API', async () => {
  const { request,user } = setup()
  await user.click(screen.getByRole('button',{name:'Edit Bank'}))
  await user.selectOptions(screen.getByLabelText('Routing action'),'direct')
  const priority=screen.getByLabelText('Priority')
  await user.clear(priority)
  await user.type(priority,'200')
  await user.click(screen.getByRole('button',{name:'Save rule'}))
  await waitFor(() => expect(request).toHaveBeenCalledWith('PUT','/api/v1/rules/one',expect.stringContaining('"priority":200')))
  expect(request.mock.calls[1][2]).toContain('"action":"direct"')
})
it('requires confirmation before deleting a rule',async () => {
  const { request,user } = setup()
  await user.click(screen.getByRole('button',{name:'Delete Bank'}))
  expect(request).not.toHaveBeenCalled()
  await user.click(screen.getByRole('button',{name:/^Delete$/}))
  await waitFor(() => expect(request).toHaveBeenCalledWith('POST','/api/v1/rules/bulk','{"ids":["one"],"action":"delete"}'))
})
it('keeps an invalid new rule in the form',async () => {
  const { request,user } = setup([])
  await user.click(screen.getByRole('button',{name:'Create rule'}))
  await user.click(screen.getByRole('button',{name:'Save rule'}))
  expect(request).not.toHaveBeenCalled()
  expect(await screen.findByRole('alert')).toBeTruthy()
})
it('creates an exact IPv6 rule',async () => {
  const { request,user } = setup([])
  await user.click(screen.getByRole('button',{name:'Create rule'}))
  await user.type(screen.getByLabelText('Rule name'),'IPv6 resolver')
  await user.selectOptions(screen.getByLabelText('Rule type'),'ip')
  await user.type(screen.getByLabelText('Match value'),'2001:4860:4860::8888')
  await user.click(screen.getByRole('button',{name:'Save rule'}))
  await waitFor(() => expect(request).toHaveBeenCalledWith('POST','/api/v1/rules',expect.stringContaining('"match":"2001:4860:4860::8888"')))
})

