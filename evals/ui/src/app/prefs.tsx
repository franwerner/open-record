import { createContext, type ReactNode, useContext, useEffect, useState } from 'react'
import { en } from '@/i18n/en'
import { es, type Messages } from '@/i18n/es'

// The person's preferences, kept in this browser: the language of the UI and its theme.
export type Lang = 'es' | 'en'
export type Theme = 'dark' | 'light'

type Prefs = { lang: Lang; theme: Theme; setLang: (l: Lang) => void; flipTheme: () => void }
const PrefsContext = createContext<Prefs | null>(null)

function stored<T extends string>(key: string, allowed: T[], fallback: T): T {
  const v = localStorage.getItem(key)
  return allowed.includes(v as T) ? (v as T) : fallback
}

export function PrefsProvider({ children }: { children: ReactNode }) {
  // The language comes from the URL (?lang=es), else from this browser; choosing one sets both.
  const [lang, setLangState] = useState<Lang>(() => {
    const q = new URLSearchParams(location.search).get('lang')
    return q === 'es' || q === 'en' ? q : stored('evals.lang', ['es', 'en'], 'es')
  })
  const [theme, setTheme] = useState<Theme>(() => stored('evals.theme', ['dark', 'light'], 'dark'))
  useEffect(() => {
    document.documentElement.dataset.theme = theme
    document.documentElement.lang = lang
  }, [theme, lang])
  const value: Prefs = {
    lang,
    theme,
    setLang: (l) => {
      localStorage.setItem('evals.lang', l)
      const url = new URL(location.href)
      url.searchParams.set('lang', l)
      window.history.replaceState(window.history.state, '', url)
      setLangState(l)
    },
    flipTheme: () => {
      const next = theme === 'dark' ? 'light' : 'dark'
      localStorage.setItem('evals.theme', next)
      setTheme(next)
    },
  }
  return <PrefsContext.Provider value={value}>{children}</PrefsContext.Provider>
}

export function usePrefs(): Prefs {
  const p = useContext(PrefsContext)
  if (!p) throw new Error('usePrefs outside PrefsProvider')
  return p
}

// The UI's words, one file per language (src/i18n/), each with a key per screen or part.
const messages: Record<Lang, Messages> = { es, en }

// useT picks a screen's or part's words in the person's language.
export function useT<K extends keyof Messages>(part: K): Messages[K] {
  return messages[usePrefs().lang][part]
}

// ago is how long ago an ISO date was, in the person's language.
export function ago(iso: string | null | undefined, lang: Lang, now = Date.now()): string {
  if (!iso) return '—'
  const m = Math.max(1, Math.round((now - Date.parse(iso)) / 60000))
  return messages[lang].ago(m)
}

// money is an API-priced cost in US dollars, formatted for the person's language.
export function money(usd: number | null | undefined, lang: Lang = 'en'): string {
  if (usd == null) return '—'
  return new Intl.NumberFormat(lang === 'es' ? 'es-AR' : 'en-US', { style: 'currency', currency: 'USD', currencyDisplay: 'narrowSymbol' }).format(usd)
}
