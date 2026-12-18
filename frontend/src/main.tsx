import { createRoot } from 'react-dom/client'
import { HashRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { App } from './app'
import './style.css'

const query = new QueryClient({ defaultOptions: { queries: { retry: false, staleTime: 3000 } } })
createRoot(document.getElementById('root')!).render(<QueryClientProvider client={query}><HashRouter><App /></HashRouter></QueryClientProvider>)
