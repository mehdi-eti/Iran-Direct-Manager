import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { Traffic } from './traffic'

afterEach(() => { cleanup(); delete window.go })
it('shows recorded traffic and filters the daily table by date and route', async () => {
  const payload = {total: 3000, vpn: 2000, direct: 1000, download: 30, upload: 20, running: true, history: [
    {day:'2026-12-19',vpnDownload:1200,vpnUpload:300,directDownload:400,directUpload:100},
    {day:'2026-12-18',vpnDownload:400,vpnUpload:100,directDownload:300,directUpload:200},
  ]}
  window.go = {main:{Desktop:{Request:vi.fn(async () => ({status:200,body:JSON.stringify(payload)})),Exit:async () => {},ChooseWireGuardFile:async () => ({name:'',content:'',error:''})}}}
  const client = new QueryClient({defaultOptions:{queries:{retry:false}}})
  render(<QueryClientProvider client={client}><Traffic/></QueryClientProvider>)
  expect(await screen.findByText('2026-12-19')).toBeTruthy()
  await userEvent.selectOptions(screen.getByLabelText('Route'), 'vpn')
  const row = screen.getByText('2026-12-19').closest('tr')!
  expect(within(row).getAllByText('1.46 KB')).toHaveLength(2)
  await userEvent.type(screen.getByLabelText('Search date (YYYY-MM-DD)'), '2026-12-18')
  expect(screen.queryByText('2026-12-19')).toBeNull()
  expect(screen.getByText('2026-12-18')).toBeTruthy()
})
