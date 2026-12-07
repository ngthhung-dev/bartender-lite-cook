// Interface language (English, Vietnamese, Simplified Chinese, Korean).
//
// The UI is written in English. In another language a MutationObserver
// translates every visible text node and the title / placeholder /
// aria-label / alt attributes through that language's dictionary
// (i18n-vi.ts, i18n-zh.ts, i18n-ko.ts), and keeps the English original so
// switching back restores it. User content is never touched: inputs,
// textareas, contenteditable editors and anything inside [data-no-i18n] are
// skipped.

import { get, writable } from 'svelte/store'
import { VI, VI_PATTERNS } from './i18n-vi'
import { ZH, ZH_PATTERNS } from './i18n-zh'
import { KO, KO_PATTERNS } from './i18n-ko'

export type Lang = 'en' | 'vi' | 'zh' | 'ko'

/** Languages in the order the language menu lists them, with native names. */
export const LANGS: { id: Lang; name: string; short: string }[] = [
  { id: 'vi', name: 'Tiếng Việt', short: 'VI' },
  { id: 'en', name: 'English', short: 'EN' },
  { id: 'zh', name: '简体中文', short: '中' },
  { id: 'ko', name: '한국어', short: '한' },
]

const isLang = (v: unknown): v is Lang => v === 'en' || v === 'vi' || v === 'zh' || v === 'ko'

export const lang = writable<Lang>('en')

const LANG_KEY = 'bartender-lite.lang'
const INSTALLER_KEY = 'bartender-lite.lang.installer'

/**
 * Picks the start-up language: the one chosen in the app, unless the
 * installer language changed since (a reinstall in another language wins).
 */
export function initLang(installerLang: string | undefined) {
  const installer: Lang = isLang(installerLang) ? installerLang : 'en'
  let next = installer
  try {
    const saved = localStorage.getItem(LANG_KEY)
    const seen = localStorage.getItem(INSTALLER_KEY)
    if (isLang(saved) && seen === installer) next = saved
    localStorage.setItem(INSTALLER_KEY, installer)
    localStorage.setItem(LANG_KEY, next)
  } catch {
    // localStorage can be unavailable in restricted webviews.
  }
  lang.set(next)
}

export function setLang(next: Lang) {
  try {
    localStorage.setItem(LANG_KEY, next)
  } catch {
    // Keep the in-memory choice.
  }
  lang.set(next)
}

type Pattern = { re: RegExp; order: number[]; out: string }
type Dict = { words: Record<string, string>; patterns: Pattern[] }

// Longest fixed text first, so "Copied {0} object{1}" wins over "{0} objects".
const literalLength = (en: string) => en.replace(/\{\d+\}/g, '').length

function compile(words: Record<string, string>, patterns: [string, string][]): Dict {
  const compiled = [...patterns]
    .sort((a, b) => literalLength(b[0]) - literalLength(a[0]))
    .map(([en, out]) => {
      const parts = en.split(/\{\d+\}/)
      const order = [...en.matchAll(/\{(\d+)\}/g)].map((m) => Number(m[1]))
      const source = parts.map((p) => p.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('(.*?)')
      return { re: new RegExp(`^${source}$`, 's'), order, out }
    })
  return { words, patterns: compiled }
}

const DICTS: Partial<Record<Lang, Dict>> = {
  vi: compile(VI, VI_PATTERNS),
  zh: compile(ZH, ZH_PATTERNS),
  ko: compile(KO, KO_PATTERNS),
}

function lookup(dict: Dict, key: string): string | undefined {
  const hit = dict.words[key]
  if (hit !== undefined) return hit
  for (const p of dict.patterns) {
    const m = p.re.exec(key)
    if (!m) continue
    const values: string[] = []
    p.order.forEach((n, i) => {
      const v = m[i + 1] ?? ''
      const core = v.trim()
      const sub = core && core.length < key.length ? lookup(dict, core) : undefined
      values[n] = sub !== undefined ? v.replace(core, sub) : v
    })
    return p.out.replace(/\{(\d+)\}/g, (_, n) => values[Number(n)] ?? '')
  }
  return undefined
}

/** Translates one English UI string into the current language. */
export function t(text: string): string {
  const dict = DICTS[get(lang)]
  if (!dict || !text) return text
  const lead = text.match(/^\s*/)?.[0] ?? ''
  const trail = text.slice(lead.length).match(/\s*$/)?.[0] ?? ''
  const core = text.slice(lead.length, text.length - trail.length)
  if (!core || !/[A-Za-z]/.test(core)) return text
  const out = lookup(dict, core) ?? lookup(dict, core.replace(/\s+/g, ' '))
  return out === undefined ? text : lead + out + trail
}

// ---- DOM translation -------------------------------------------------------

const ATTRS = ['title', 'placeholder', 'aria-label', 'alt']
const SKIP = '[data-no-i18n], [contenteditable=""], [contenteditable="true"], textarea, script, style'

type Rec = { src: string; out: string }
const textRecs = new WeakMap<Text, Rec>()
const attrRecs = new WeakMap<Element, Map<string, Rec>>()
let writing = false

function skipped(el: Element | null): boolean {
  return !el || el.closest(SKIP) !== null
}

function translateText(node: Text) {
  if (skipped(node.parentElement)) return
  const cur = node.nodeValue ?? ''
  const rec = textRecs.get(node)
  const src = rec && cur === rec.out ? rec.src : cur
  const out = t(src)
  textRecs.set(node, { src, out })
  if (out !== cur) {
    writing = true
    node.nodeValue = out
    writing = false
  }
}

function translateAttr(el: Element, name: string) {
  const cur = el.getAttribute(name)
  if (cur === null || skipped(el)) return
  let recs = attrRecs.get(el)
  if (!recs) attrRecs.set(el, (recs = new Map()))
  const rec = recs.get(name)
  const src = rec && cur === rec.out ? rec.src : cur
  const out = t(src)
  recs.set(name, { src, out })
  if (out !== cur) {
    writing = true
    el.setAttribute(name, out)
    writing = false
  }
}

function translateTree(root: Node) {
  if (root.nodeType === Node.TEXT_NODE) {
    translateText(root as Text)
    return
  }
  if (root.nodeType !== Node.ELEMENT_NODE && root.nodeType !== Node.DOCUMENT_FRAGMENT_NODE) return
  if (root.nodeType === Node.ELEMENT_NODE) {
    const el = root as Element
    if (skipped(el)) return
    for (const a of ATTRS) if (el.hasAttribute(a)) translateAttr(el, a)
  }
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
    acceptNode(n) {
      if (n.nodeType === Node.ELEMENT_NODE && (n as Element).matches(SKIP)) return NodeFilter.FILTER_REJECT
      return NodeFilter.FILTER_ACCEPT
    },
  })
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (n.nodeType === Node.TEXT_NODE) translateText(n as Text)
    else for (const a of ATTRS) if ((n as Element).hasAttribute(a)) translateAttr(n as Element, a)
  }
}

let observer: MutationObserver | null = null

/** Starts translating the page and keeps it translated as the UI changes. */
export function startDomTranslation(root: HTMLElement = document.body) {
  if (observer) return
  observer = new MutationObserver((records) => {
    if (writing) return
    for (const r of records) {
      if (r.type === 'characterData') translateText(r.target as Text)
      else if (r.type === 'attributes') translateAttr(r.target as Element, r.attributeName!)
      else r.addedNodes.forEach((n) => translateTree(n))
    }
  })
  observer.observe(root, {
    subtree: true,
    childList: true,
    characterData: true,
    attributes: true,
    attributeFilter: ATTRS,
  })
  lang.subscribe(() => translateTree(root))
}
