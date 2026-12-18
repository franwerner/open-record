import { useQuery } from '@tanstack/react-query'
import { type ReactNode, useRef } from 'react'
import { NavLink, Outlet } from 'react-router'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { fetchCases, fetchJobs } from '@/lib/api'
import { usePointer } from './cursor'
import './shell.css'

const words = {
  es: {
    navLabel: 'Secciones', nav: ['Casos', 'Actividad', 'Juez', 'Benchmarks', 'Archivos'],
    kSearch: 'buscar', kMove: 'moverse', kRun: 'correr', open: 'abrir',
    langLabel: 'Idioma', themeLabel: 'Cambiar tema', liveLabel: 'Corridas en curso',
    running: (n: number, c: string) => (n === 1 ? `1 corriendo · ${c}` : `${n} corriendo`),
  },
  en: {
    navLabel: 'Sections', nav: ['Cases', 'Activity', 'Judge', 'Benchmarks', 'Files'],
    kSearch: 'search', kMove: 'move', kRun: 'run', open: 'open',
    langLabel: 'Language', themeLabel: 'Switch theme', liveLabel: 'Runs in progress',
    running: (n: number, c: string) => (n === 1 ? `1 running · ${c}` : `${n} running`),
  },
}

const sections = [
  { to: '/', icon: 'check', end: true },
  { to: '/activity', icon: 'play' },
  { to: '/judge', icon: 'gavel' },
  { to: '/benchmarks', icon: 'flag' },
  { to: '/files', icon: 'file' },
]

// useRunning is the jobs the UI started that are still running, polled while any is.
export function useRunning() {
  const { data } = useQuery({ queryKey: ['jobs'], queryFn: fetchJobs, refetchInterval: (q) => (q.state.data?.some((j) => j.state === 'running') ? 2000 : 10000) })
  return (data ?? []).filter((j) => j.state === 'running')
}

// Shell is every screen's frame: the navigation on the left, the pointer, and the screen in the rest.
export function Shell() {
  const t = useT(words)
  const { theme } = usePrefs()
  const root = useRef<HTMLDivElement>(null)
  const cur = useRef<HTMLDivElement>(null)
  usePointer(root, cur)
  const cases = useQuery({ queryKey: ['cases'], queryFn: fetchCases })
  const running = useRunning()
  const counts = [String(cases.data?.length ?? ''), running.length ? String(running.length) : '', '', '', '']
  return (
    <div
      ref={root}
      className="orc-root"
      data-theme={theme}
      style={{ position: 'relative', width: '100%', minHeight: '100vh', boxSizing: 'border-box', background: 'var(--bg)', color: 'var(--ink)', fontFamily: 'var(--font-sans)', display: 'flex', flexWrap: 'wrap', overflow: 'hidden' }}
    >
      <nav aria-label={t.navLabel} style={{ flex: '0 1 232px', boxSizing: 'border-box', display: 'flex', flexDirection: 'column', gap: 4, padding: 'var(--space-6) var(--space-4)', borderRight: '1px solid var(--line)' }}>
        <div style={{ padding: '4px 10px 24px' }}>
          <or.Logo variant="lockup" size={22} />
        </div>
        {sections.map((s, i) => (
          <NavLink key={s.to} to={s.to} end={s.end} className={({ isActive }) => (isActive ? 'orc-nav is-on' : 'orc-nav')} data-cur="act">
            <or.Icon name={s.icon} size={16} />
            <span style={{ flex: 1 }}>{t.nav[i]}</span>
            <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{counts[i]}</span>
          </NavLink>
        ))}
        <div style={{ flex: 1, minHeight: 32 }} />
        <div className="or-mono-xs" style={{ display: 'flex', flexDirection: 'column', gap: 6, padding: 10, color: 'var(--ink-faint)' }}>
          <span><kbd className="or-kbd">/</kbd> {t.kSearch}</span>
          <span><kbd className="or-kbd">j</kbd> <kbd className="or-kbd">k</kbd> {t.kMove}</span>
          <span><kbd className="or-kbd">r</kbd> {t.kRun}</span>
        </div>
      </nav>
      <div style={{ flex: '999 1 560px', minWidth: 0, display: 'flex', flexDirection: 'column' }}>
        <Outlet />
      </div>
      <div className="orc-cur" ref={cur} aria-hidden="true">
        <span className="orc-cur-ring" />
        <svg className="orc-cur-in" width="28" height="28" viewBox="0 0 28 28" style={{ overflow: 'visible', margin: '-4px 0 0 -4px' }}>
          <path className="or-logo-drop" d="M4 4 L18 7.5 C24 9 25.5 16 21 20.5 C16.5 25 9.5 23.5 8 17.5 Z" stroke="var(--bg)" strokeWidth="1.2" strokeLinejoin="round" />
          <path className="or-logo-r" d="M12 11H16V12.6H13.6V17H12Z" />
          <path className="or-logo-seal" d="M16.4 15.4H18.2V17.2H16.4Z" />
        </svg>
        <span className="orc-cur-label orc-l-open">{t.open}</span>
      </div>
    </div>
  )
}

// Header is a screen's top bar: what the screen puts on its left (a search, a breadcrumb), then the jobs running,
// the language and the theme.
export function Header({ children }: { children?: ReactNode }) {
  const t = useT(words)
  const { lang, setLang, flipTheme } = usePrefs()
  const running = useRunning()
  return (
    <header style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-3)', flexWrap: 'wrap', padding: 'var(--space-4) var(--space-8)', borderBottom: '1px solid var(--line)' }}>
      {children}
      <div style={{ flex: 1 }} />
      {running.length > 0 && (
        <NavLink to="/activity" className="orc-chip" data-cur="act" aria-label={t.liveLabel}>
          <or.Pointer tone="salvia" state="working" progress={0.6} size={14} />
          <span className="or-mono-xs">{t.running(running.length, running[0].case.split('/')[1])}</span>
        </NavLink>
      )}
      <div className="orc-lang" role="group" aria-label={t.langLabel}>
        <button type="button" data-cur="act" aria-pressed={lang === 'es'} onClick={() => setLang('es')}>ES</button>
        <button type="button" data-cur="act" aria-pressed={lang === 'en'} onClick={() => setLang('en')}>EN</button>
      </div>
      <button type="button" className="orc-chip" data-cur="act" onClick={flipTheme} aria-label={t.themeLabel} style={{ width: 32, padding: 0, justifyContent: 'center' }}>
        <span aria-hidden="true" style={{ width: 12, height: 12, borderRadius: '50%', border: '1.5px solid currentColor', background: 'linear-gradient(90deg, currentColor 50%, transparent 50%)' }} />
      </button>
    </header>
  )
}

// Main is a screen's body, with the design's padding and gaps.
export function Main({ children, gap = 'var(--space-8)' }: { children: ReactNode; gap?: string }) {
  return <main style={{ display: 'flex', flexDirection: 'column', gap, padding: 'var(--space-8) var(--space-8) var(--space-16)' }}>{children}</main>
}
