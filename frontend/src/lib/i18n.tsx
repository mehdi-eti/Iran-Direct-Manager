import { createContext, useContext } from 'react'
export const Language = createContext<'en' | 'fa'>('en')
export function useText() {
  const language = useContext(Language)
  return (en: string, fa: string) => language === 'fa' ? fa : en
}
export function localDate(value: string) {
  return new Date(value).toLocaleString(document.documentElement.lang === 'fa' ? 'fa-IR' : 'en', { dateStyle: 'medium', timeStyle: 'short' })
}
export function countryName(code: string) {
  return new Intl.DisplayNames([document.documentElement.lang || 'en'], { type: 'region' }).of(code) ?? code
}
