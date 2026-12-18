import type { Lang } from '@/app/prefs'

// Dates, numbers and money in the person's language. Run dates are grouped and shown in UTC, as the runner
// stamps them.
export const usd = (lang: Lang, v: number | null | undefined) =>
  v == null ? '—' : new Intl.NumberFormat(lang, { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(v)

export const int = (lang: Lang, v: number) => new Intl.NumberFormat(lang).format(v)

export const utcDay = (iso: string) => iso.slice(0, 10)
export const utcHour = (iso: string) => Number(iso.slice(11, 13))

export const dayLong = (lang: Lang, day: string) => {
  const s = new Date(`${day}T12:00:00Z`).toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'short', timeZone: 'UTC' })
  return s.charAt(0).toUpperCase() + s.slice(1)
}
export const dayShort = (lang: Lang, day: string) =>
  new Date(`${day}T12:00:00Z`).toLocaleDateString(lang, { day: 'numeric', month: 'short', timeZone: 'UTC' })
export const timeOf = (lang: Lang, iso: string) =>
  new Date(iso).toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'UTC' })
