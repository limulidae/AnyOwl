// The page behind the picture of the code: a phone asks the AI on the person's computer, with nothing to install. It is an app like any
// other, made with the package for apps (clients/js/phone.js), and shows how little one needs.
import { connect, kept, readCode } from './anyowl/phone.js'

const at = location.origin, keep = kept('page')
let ai = null        // The computer, once it is connected.
let talk = null
let screen = 'start' // start, seek, allow, talk or wrong.
let trouble = null
let computer = ''
let said = []        // What was asked and answered, while this page is open.
let now = null       // The answer on its way.
let lost = false     // The line is down, and is tried again.
let menu = false
let list = []        // The computer's AIs.

// Words: every file in words/ is a language. What one lacks is said in English.
const words = {}
let lang = 'en'
const langs = ['en', 'zh-TW']
const t = (key, put = {}) => (words[lang]?.[key] ?? words.en[key]).replace(/\{(\w+)\}/g, (_, k) => put[k])
async function speak() {
  for (const w of navigator.languages) { const l = langs.find(l => l.toLowerCase() === w.toLowerCase()) || langs.find(l => l.split('-')[0] === w.split('-')[0].toLowerCase()); if (l) { lang = l; break } }
  for (const l of new Set(['en', lang])) words[l] = await (await fetch(`/words/${l}.json`)).json()
  document.documentElement.lang = lang
}

const h = (tag, more, ...kids) => {
  const e = ['svg', 'path', 'circle', 'g'].includes(tag) ? document.createElementNS('http://www.w3.org/2000/svg', tag) : document.createElement(tag)
  for (const [k, v] of Object.entries(more || {})) if (k.startsWith('on')) e.addEventListener(k.slice(2), v); else if (v !== false && v != null) e.setAttribute(k, v === true ? '' : v)
  e.append(...kids.flat(9).filter(x => x !== false && x != null))
  return e
}
const icon = d => h('svg', { viewBox: '0 0 24 24', class: 'icon', 'aria-hidden': 'true' }, h('path', { d }))
const owl = mood => h('span', { class: 'owl ' + (mood || ''), 'aria-hidden': 'true' })
const failed = e => { trouble = e; screen = 'wrong'; draw() }
// told is an error in the person's language, where this page has words of its own for it.
const told = e => { const own = ['wrong.' + e.code + '_' + e.where, 'wrong.' + e.code].find(k => words[lang][k]); return own ? [t(own), t(own + '.fix')] : [e.message || t('wrong.other'), e.fix || ''] }

// Connecting

async function begin(code) {
  screen = 'seek'
  trouble = null
  draw()
  try {
    ai = await connect({
      app: t('name'), about: t('about'), keep, code, needs: { web: true },
      onAsk: v => { computer = v.computer; screen = 'allow'; draw() },
      onChange: () => {
        if (!ai) return
        if (!ai.computers.length) return failed({ code: 'not_linked' }) // The person removed this phone.
        lost = !ai.connected
        if (!lost) ai.status().then(s => { list = s.ai ?? []; if (screen === 'talk') head() }).catch(() => {})
        if (screen === 'talk') head()
      },
    })
    window.ai = ai
    computer = ai.computer
    lost = false
    list = (await ai.status()).ai ?? []
    recall()
    screen = 'talk'
    draw()
  } catch (e) { failed(e) }
}

const enter = text => { const c = readCode(text); c ? begin(`${/:\/\//.test(text) ? c.at : at}/#${c.code}`) : failed({ code: 'code_short' }) }

// Talking. What was said stays while the page is open, also when the phone put it to sleep in between.

const store = () => sessionStorage.setItem('said', JSON.stringify({ id: talk.id, said: said.slice(-60) }))
function recall() {
  let old = {}
  try { old = JSON.parse(sessionStorage.getItem('said')) || {} } catch { /* None. */ }
  said = old.said || []
  talk = ai.talk({ id: old.id, system: 'You answer on the screen of a phone. Write plain text without Markdown, and keep it short unless you are asked for more.' })
}

async function ask(text) {
  const one = { asked: text, answer: '', by: '' }
  said.push(one)
  now = talk.ask(text)
  drawTalk()
  try {
    for await (const e of now.events()) {
      if (e.type === 'start') one.by = [e.name, e.modelName].filter(Boolean).join(' · ')
      if (e.type === 'text') one.answer += e.text
      if (e.type === 'done') one.answer = e.text
      drawLast(one)
    }
  } catch (e) { if (e.code !== 'stopped') one.wrong = told(e); else one.stopped = true }
  now = null
  store()
  drawTalk()
}

// Drawing

const page = document.getElementById('page')
function draw() {
  document.title = 'AnyOwl'
  page.className = screen
  page.replaceChildren(...{ start, seek, allow, wrong: wrong_, talk: talking }[screen]())
  if (screen === 'talk') { drawTalk(); if (!said.length && matchMedia('(hover: hover)').matches) page.querySelector('textarea').focus() }
}

const codeForm = () => h('form', { onsubmit: e => { e.preventDefault(); enter(e.target.elements.code.value) } },
  h('label', { for: 'code' }, t('code.label')),
  h('input', { id: 'code', name: 'code', autocomplete: 'one-time-code', autocapitalize: 'characters', autocorrect: 'off', spellcheck: 'false', placeholder: 'K7M2P-QRSTU', maxlength: 200 }),
  h('button', { class: 'main' }, t('connect')))

const start = () => [h('main', {}, owl(), h('h1', {}, t('start.title')), h('p', {}, t('start.words')),
  h('ol', { class: 'steps' }, h('li', {}, t('start.1')), h('li', {}, t('start.2')), h('li', {}, t('start.3'))), codeForm(),
  h('p', { class: 'foot' }, h('a', { href: 'https://github.com/limulidae/AnyOwl' }, t('start.get'))))]

const between = kind => h('div', { class: 'between ' + kind, 'aria-hidden': 'true' }, icon('M7 3h10v18H7zM11 18h2'), h('i'), owl('small'))
const seek = () => [h('main', { role: 'status' }, between('seeks'), h('h1', {}, t('seek.title')), h('p', {}, t('seek.words')))]
const allow = () => [h('main', { role: 'status' }, between('found'), h('h1', {}, t('allow.title', { computer })), h('p', {}, t('allow.words')))]

function wrong_() {
  const [what, fix] = told(trouble), anew = ['code_wrong', 'code_short', 'refused', 'not_linked'].includes(trouble.code)
  return [h('main', { role: 'alert' }, between('cut'), h('h1', {}, what), h('p', {}, fix),
    trouble.code === 'no_way' && !trouble.where && h('ul', { class: 'helps' }, h('li', {}, t('help.net')), h('li', {}, t('help.same'))),
    anew ? codeForm() : h('button', { class: 'main', onclick: () => location.reload() }, t('again')),
    trouble.code === 'no_way' && h('p', { class: 'foot' }, h('a', { href: 'https://github.com/limulidae/AnyOwl/blob/main/docs/phone.md#when-no-direct-connection-is-possible' }, t('help.more'))))]
}

const talking = () => [h('header', {}), h('div', { class: 'said', role: 'log', 'aria-live': 'polite' }), bar()]
const who = () => { const a = list.find(a => a.ready); return a?.name }

function head() {
  page.querySelector('header')?.replaceChildren(...[owl('small'), h('div', {}, h('b', {}, ai.computer), h('small', { class: lost ? 'wait' : 'good' }, lost ? t('state.lost') : who() ? t('state.on', { ai: who() }) : t('state.none'))),
    h('button', { class: 'more', 'aria-label': t('menu'), 'aria-expanded': String(menu), onclick: () => { menu = !menu; head() } }, icon('M5 12h.01M12 12h.01M19 12h.01')),
    menu && h('div', { class: 'menu' },
      ai.computers.slice(1).map(c => h('button', { onclick: async () => { menu = false; lost = true; head(); try { await ai.use(c.id); said = []; sessionStorage.clear(); recall(); draw() } catch (e) { failed(e) } } }, t('menu.use', { computer: c.name }))),
      h('button', { onclick: () => { menu = false; said = []; sessionStorage.clear(); recall(); draw() } }, t('menu.new')),
      h('button', { class: 'danger', onclick: async () => { menu = false; const gone = ai; ai = null; await gone.unlink(); sessionStorage.clear(); location.replace('/') } }, t('menu.remove', { computer: ai.computer })))].filter(Boolean))
}

function bar() {
  const field = h('textarea', { rows: 1, placeholder: t('ask'), 'aria-label': t('ask'), enterkeyhint: 'send', oninput: () => { field.style.height = 'auto'; field.style.height = Math.min(field.scrollHeight, 160) + 'px'; send() }, onkeydown: e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); go() } } })
  const go = () => { const text = field.value.trim(); if (now) now.stop(); else if (text) { field.value = ''; field.style.height = 'auto'; ask(text) } }
  const press = h('button', { class: 'main send', type: 'button', onclick: go })
  const send = () => { press.disabled = !now && !field.value.trim(); press.setAttribute('aria-label', now ? t('stop') : t('send')); press.replaceChildren(icon(now ? 'M7 7h10v10H7z' : 'M12 19V5M6 11l6-6 6 6')) }
  bar.now = send
  send()
  return h('footer', {}, field, press)
}

const answer = one => [one.answer || (one.wrong || one.stopped ? '' : h('span', { class: 'thinks', 'aria-label': t('thinks') }, h('i'), h('i'), h('i')))]
function drawTalk() {
  const box = page.querySelector('.said')
  if (!box) return
  head()
  bar.now()
  box.replaceChildren(...said.length ? said.flatMap(one => [h('p', { class: 'asked' }, one.asked),
    (one.answer || !one.wrong) && !(one.stopped && !one.answer) ? h('div', { class: 'answer' }, answer(one)) : '',
    one.stopped ? h('small', { class: 'by' }, t('stopped')) : one.by && one !== (now && said.at(-1)) ? h('small', { class: 'by' }, one.by) : '',
    one.wrong ? h('p', { class: 'careful' }, one.wrong.filter(Boolean).join(' ')) : '']) : [h('div', { class: 'empty' }, owl(), h('h1', {}, t('empty.title')), h('p', {}, t(who() ? 'empty.words' : 'empty.none', { ai: who(), computer: ai.computer })))])
  box.scrollTop = box.scrollHeight
}
function drawLast(one) {
  const box = page.querySelector('.said'), last = box && [...box.querySelectorAll('.answer')].at(-1)
  if (!last || one !== said.at(-1)) return
  const below = box.scrollHeight - box.scrollTop - box.clientHeight < 80 // Who scrolled up to read is left there.
  last.replaceChildren(...answer(one))
  if (below) box.scrollTop = box.scrollHeight
}

await speak()
const code = location.hash.slice(1)
if (code) history.replaceState(null, '', '/') // The code works once, and does not belong into the list of pages visited.
if (code) enter(code)
else if ((await keep.get().catch(() => null))?.length) begin()
else draw()
addEventListener('hashchange', () => location.reload())
