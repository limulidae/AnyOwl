'use strict'
// Small parts that every screen is made of.

const icons = {
  home: 'M12 9a3 3 0 100 6 3 3 0 000-6zM4 4.5a1.7 1.7 0 100 3.4 1.7 1.7 0 000-3.4zM20 4.5a1.7 1.7 0 100 3.4 1.7 1.7 0 000-3.4zM4 16a1.7 1.7 0 100 3.4A1.7 1.7 0 004 16zM20 16a1.7 1.7 0 100 3.4 1.7 1.7 0 000-3.4zM5.5 7.2l4 3M18.5 7.2l-4 3M5.5 16.8l4-3M18.5 16.8l-4-3',
  plan: 'M12 3l2.2 6.8L21 12l-6.8 2.2L12 21l-2.2-6.8L3 12l6.8-2.2z',
  log: 'M5 5h14M5 12h14M5 19h9',
  usage: 'M5 20v-7M12 20V4M19 20v-11',
  settings: 'M4 7h9M19 7h1M4 17h1M11 17h9M16 4.5a2.5 2.5 0 110 5 2.5 2.5 0 010-5zM8 14.5a2.5 2.5 0 110 5 2.5 2.5 0 010-5z',
  down: 'M6 9l6 6 6-6',
  up: 'M6 15l6-6 6 6',
  site: 'M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18',
  local: 'M4 5h16v11H4zM9 20h6',
  phone: 'M7 3h10v18H7zM11 18h2',
  key: 'M11 15a4 4 0 11-8 0 4 4 0 018 0zM10 12l9-9M15 7l3 3',
  run: 'M5 7l5 5-5 5M12.5 17.5H19',
  globe: 'M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18',
  folder: 'M3 6h6l2 2h10v11H3z',
  x: 'M6 6l12 12M18 6L6 18',
  left: 'M15 6l-6 6 6 6',
  right: 'M9 6l6 6-6 6',
  plus: 'M12 5v14M5 12h14',
  chat: 'M4 5h16v11H11l-5 4v-4H4z',
  shield: 'M12 3l7 3v5c0 5-3 8-7 10-4-2-7-5-7-10V6z',
  check: 'M5 12.5l4.5 4.5L19 7.5',
}
const icon = (name, solid) => h('svg', { viewBox: '0 0 24 24', class: 'icon' + (solid ? ' solid' : ''), 'aria-hidden': 'true' }, h('path', { d: icons[name] }))
const button = (label, onclick, kind, more) => h('button', { type: 'button', class: kind || 'plain', onclick, ...more }, label)
const pressing = (name, label, f, kind, off) => button(busy.has(name) ? [h('span', { class: 'spin', 'aria-hidden': 'true' }), label] : label, () => act(name, f), kind, { disabled: off || busy.has(name) })
const away_ = (text, url) => h('a', { href: url, target: '_blank', rel: 'noreferrer' }, text)
const face = name => h('span', { class: 'face', 'aria-hidden': 'true' }, [...name][0]?.toUpperCase())
const dot = kind => h('span', { class: 'dot ' + kind, 'aria-hidden': 'true' })
const sw = (label, on, onchange, note) => h('label', { class: 'switch' }, h('input', { type: 'checkbox', role: 'switch', checked: !!on, onchange: e => onchange(e.target.checked) }), h('span', { class: 'track', 'aria-hidden': 'true' }), h('span', { class: 'words' }, label, note && h('small', {}, note)))
const pick = (value, list, onchange, label) => h('select', { value, 'aria-label': label, onchange: e => onchange(e.target.value) }, list.map(([v, words]) => h('option', { value: v }, words)))
// gap goes between two sentences. Chinese and Japanese have none.
const gap = () => /^(zh|ja)/.test(lang) ? '' : ' '
const number = n => new Intl.NumberFormat(lang).format(n)
const host = at => { try { return new URL(at).host } catch { return at } }

function when(at) {
  const d = new Date(at), today = new Date().toDateString() === d.toDateString()
  if (d - new Date() > 7 * 864e5) return new Intl.DateTimeFormat(lang, { month: 'short', day: 'numeric' }).format(d)
  return new Intl.DateTimeFormat(lang, today ? { hour: 'numeric', minute: '2-digit' } : { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' }).format(d)
}
const took = ms => ms < 59500 ? seconds(ms) : t('time.minutes', { n: Math.round(ms / 60000) })

async function copy(text) {
  try { await navigator.clipboard.writeText(text); say(t('copied')) } catch { say(t('copy.failed'), true) }
}
const code = (text, label) => h('div', { class: 'code' }, h('code', {}, text), button(label || t('copy'), () => copy(text), 'small'))
