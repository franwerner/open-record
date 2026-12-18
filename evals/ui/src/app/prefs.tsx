import { createContext, type ReactNode, useContext, useEffect, useState } from 'react'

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
  const [lang, setLangState] = useState<Lang>(() => stored('evals.lang', ['es', 'en'], 'es'))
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

// useT picks a screen's words in the person's language: each screen keeps its own { es, en } dictionary.
export function useT<T>(words: { es: T; en: T }): T {
  return words[usePrefs().lang]
}

// ago is how long ago an ISO date was, in the person's language.
export function ago(iso: string | null | undefined, lang: Lang, now = Date.now()): string {
  if (!iso) return '—'
  const m = Math.max(1, Math.round((now - Date.parse(iso)) / 60000))
  if (lang === 'es') return m < 60 ? `hace ${m} min` : m < 1440 ? `hace ${Math.round(m / 60)} h` : `hace ${Math.round(m / 1440)} d`
  return m < 60 ? `${m} min ago` : m < 1440 ? `${Math.round(m / 60)} h ago` : `${Math.round(m / 1440)} d ago`
}

export const money = (usd: number | null | undefined) => (usd == null ? '—' : `$${usd.toFixed(2)}`)
