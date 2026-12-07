// Interface theme: light, dark or following the operating system.

import { derived, writable } from 'svelte/store'

export type ThemeMode = 'light' | 'dark' | 'system'
export type Theme = 'light' | 'dark'

const THEME_KEY = 'bartender-lite.theme'

function savedMode(): ThemeMode {
  try {
    const v = localStorage.getItem(THEME_KEY)
    if (v === 'light' || v === 'dark' || v === 'system') return v
  } catch {
    // localStorage can be unavailable in restricted webviews.
  }
  return 'system'
}

const media = typeof window !== 'undefined' ? window.matchMedia('(prefers-color-scheme: dark)') : null
const systemDark = writable(media?.matches ?? false)
media?.addEventListener('change', (e) => systemDark.set(e.matches))

export const themeMode = writable<ThemeMode>(savedMode())

/** The theme actually shown. */
export const theme = derived([themeMode, systemDark], ([mode, dark]): Theme =>
  mode === 'system' ? (dark ? 'dark' : 'light') : mode,
)

theme.subscribe((t) => {
  if (typeof document === 'undefined') return
  document.documentElement.dataset.theme = t
})

export function setThemeMode(mode: ThemeMode) {
  try {
    localStorage.setItem(THEME_KEY, mode)
  } catch {
    // Keep the in-memory choice.
  }
  themeMode.set(mode)
}

/** Light → dark → system → light. */
export function nextThemeMode(mode: ThemeMode): ThemeMode {
  return mode === 'light' ? 'dark' : mode === 'dark' ? 'system' : 'light'
}
