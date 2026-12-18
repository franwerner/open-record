import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router'
import { PrefsProvider } from '@/app/prefs'
import '@/ds/fonts.css'
import '@/ds/tokens.css'
import '@/ds/components.css'
import { Activity } from '@/screens/Activity'
import { Benchmarks } from '@/screens/Benchmarks'
import { Case } from '@/screens/Case'
import { Cases } from '@/screens/Cases'
import { Files } from '@/screens/Files'
import { Judge } from '@/screens/Judge'
import { Trial } from '@/screens/Trial'
import { Shell } from '@/shell/Shell'

const queryClient = new QueryClient({ defaultOptions: { queries: { refetchOnWindowFocus: true, retry: 1 } } })

// The routes: the screens of the design (evals/ui/design/), each a section of the navigation or reached from one.
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <PrefsProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<Shell />}>
              <Route index element={<Cases />} />
              <Route path="cases/:role/:name" element={<Case />} />
              <Route path="runs/:run/trials/:index" element={<Trial />} />
              <Route path="judge" element={<Judge />} />
              <Route path="activity" element={<Activity />} />
              <Route path="benchmarks" element={<Benchmarks />} />
              <Route path="files" element={<Files />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </PrefsProvider>
    </QueryClientProvider>
  </StrictMode>,
)
