'use strict'

let S = null            // What AnyOwl says there is.
let lang = 'en'
let view = 'home'
let away = false        // AnyOwl does not answer.
let barred = false      // This browser was not let in.
let elsewhere = null    // Whether the page could be opened in a browser that has.
let came = null         // The site and code that a link brought to this browser, for the person to go on with.
const shown = new Map() // When each thing that waits for a yes was first seen here.
let toast = null
let dialog = null       // What is asked in front of everything: a function that draws it.
let past = null
const unfolded = new Set() // What is unfolded.
const draft = new Map() // Rights being changed, by app or request.
const busy = new Set()
const tried = new Map() // What the last test of each AI said.
let secret = null       // A key just made: shown once.

// The words of the page, by language, from words/. What one of them lacks is said in English. {name} stands for what is put in.
const words = {}
const text = key => words[lang].page[key] ?? words.en.page[key]
// Around a name there is a space, for one like AnyOwl. Between two Chinese words there is none.
const t = (key, put = {}) => text(key).replace(/\{(\w+)\}/g, (_, k) => typeof put[k] === 'number' ? number(put[k]) : put[k]).replace(/(\p{Script=Han}) (?=\p{Script=Han})/gu, '$1')
const parts = (key, put) => text(key).split(/\{(\w+)\}/).map((x, i) => i % 2 ? put[x] : x)
const list = names => new Intl.ListFormat(lang).format(names)

// Talking to AnyOwl

async function call(method, path, body) {
  const r = await fetch(path, { method, body: body === undefined ? undefined : JSON.stringify(body), headers: { 'X-Page-Key': localStorage.getItem('key') || '', ...(body !== undefined && { 'Content-Type': 'application/json' }) } })
  const v = r.status === 204 ? {} : await r.json().catch(() => ({}))
  if (r.status === 401 && v.code === 'person' && !barred) letIn()
  if (!r.ok) throw Object.assign(new Error(v.code), { code: v.code })
  return v
}

// act does something the person pressed for, once, and says so when it fails.
async function act(name, f) {
  if (busy.has(name)) return
  busy.add(name)
  draw()
  try { return await f() } catch (e) { say(wrong(e.code), true) } finally { busy.delete(name); draw() }
}

let toastTimer
function say(text, bad) {
  toast = { text, bad }
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toast = null; draw() }, bad ? 9000 : 3500)
  draw()
}

// letIn has AnyOwl open the page itself: only it can let a browser in.
async function letIn() {
  barred = true
  draw()
  const r = await fetch('/ui/show', { method: 'POST', body: JSON.stringify(came || {}) }).catch(() => null)
  elsewhere = !!r && r.ok
  draw()
}

const wrong = code => t(text('wrong.' + code) ? 'wrong.' + code : 'wrong')

const failed = code => text('failed.' + code) || t('failed.ai_failed')

// Languages: every file in words/ is one. The first visit takes the browser's, and what the person chooses stays.

let langs = []
const reads = wishes => {
  for (const w of wishes) {
    const l = langs.find(l => l.code.toLowerCase() === w.toLowerCase()) || langs.find(l => l.code.split('-')[0] === w.toLowerCase().split('-')[0])
    if (l) return l.code
  }
  return 'en'
}
async function speak(code) {
  for (const l of ['en', code]) words[l] ||= await (await fetch(`words/${l}.json`)).json()
  lang = code
}
const languages = () => h('label', { class: 'globe' }, icon('globe'), pick(lang, langs.map(l => [l.code, l.name]), code => { localStorage.lang = code; speak(code).then(draw) }, 'Language'))

// What was asked

async function loadHistory() {
  try { past = await call('GET', '/ui/log') } catch { past = past || [] }
  draw()
}

// mend is the button that helps against what went wrong, where there is one.
function mend(d) {
  const a = S.apps.find(x => x.id === d.app), ai = S.ai.find(x => x.id === d.ai)
  if (a && ['daily_limit', 'share_unknown', 'share_used_up', 'not_allowed'].includes(d.code)) return button(t('mend.' + (d.code === 'not_allowed' ? 'rights' : 'limit')), () => { unfolded.add('rights ' + a.id); sheet(() => appSheet(a.id)) }, 'small')
  if (ai && !ready(ai) && ['ai_failed', 'ai_too_new', 'ai_too_old', 'not_signed_in'].includes(d.code)) return button(t('mend.ai', { ai: ai.name }), () => sheet(() => aiSheet(ai.id)), 'small')
  if (d.code === 'no_ai' && !S.ai.some(ready)) return button(t('add.title'), addAI, 'small')
  return null
}

// desired is what an app was refused, as far as it is one of the few things that can be allowed.
const desired = said => { const w = Object.entries({ web: 'web', commands: 'commands', 'changing files': 'write', folder: 'read' }).find(([k]) => String(said).startsWith(k)); return w ? ': ' + t('desired.' + w[1]) : '' }

const effortName = e => (text('effort.' + e) || e).split(' — ')[0]

function logRow(d) {
  const id = d.app + d.id + d.at, on = unfolded.has(id)
  return h('li', { class: 'row' + (on ? ' on' : ''), key: id },
    h('button', { class: 'head', 'aria-expanded': String(on), onclick: () => { on ? unfolded.delete(id) : unfolded.add(id); draw() } },
      h('span', { class: 'who' }, h('b', {}, d.title || t('log.private')), h('small', { class: d.code && d.code !== 'stopped' ? 'no' : '' }, [(S.apps.find(a => a.id === d.app) || d).name, d.code ? failed(d.code) : d.ai && nameOf(d.ai), d.times > 1 && t('log.times', { n: d.times })].filter(Boolean).join(' · '))),
      h('small', { class: 'count' }, when(d.at))),
    on && h('div', { class: 'more' },
      d.folder && h('p', { class: 'from' }, path(d.folder)),
      d.text && [h('h3', {}, t('log.asked')), h('pre', {}, d.text)],
      (d.did || []).length > 0 && [h('h3', {}, t('log.did')), h('ul', { class: 'did' }, d.did.map(x => h('li', { class: x.ok ? '' : 'no' }, h('b', {}, x.tool), ' ', h('code', {}, x.what))))],
      d.answer && [h('h3', {}, t('log.answered')), h('pre', {}, d.answer)],
      d.code && d.code !== 'stopped' && h('div', { class: 'careful' }, h('span', {}, failed(d.code), d.code === 'not_allowed' && desired(d.said)), mend(d)),
      !d.text && !d.answer && !d.code && h('p', { class: 'note' }, t('log.no_words')),
      h('p', { class: 'note' }, [d.ai && nameOf(d.ai), d.model && modelName(S.ai.find(a => a.id === d.ai) || { state: { models: [] } }, d.model), d.effort && t('log.effort', { effort: effortName(d.effort) }), d.ms > 99 && took(d.ms), (d.in || d.out) && t('usage.tokens', { n: number(newTokens(d)) }), d.code !== 'not_allowed' && d.said].filter(Boolean).join(' · '))))
}

const log = () => h('div', {},
  h('div', { class: 'top' }, h('h1', {}, t('log')), past && past.length > 0 && button(t('log.clear'), () => ask(() => ({ title: t('log.clear_title'), words: t('log.clear_words'), yes: t('log.clear'), kind: 'danger', act: async () => { await call('DELETE', '/ui/log'); past = [] } })), 'quiet')),
  past === null ? null : past.length ? h('ul', { class: 'rows' }, past.map(logRow)) : h('section', { class: 'card empty' }, t('log.empty')))

// Settings

// A version, or one that somebody built from the code (build.ps1), or one that was made to try out what has no number yet (pack/which.sh).
const edition = v => {
  const [, day, hour, minute, code] = /^code-([\d-]{10})-(\d\d)(\d\d)-(.+)$/.exec(v) || []
  if (code) return t('settings.code', { when: `${day} ${hour}:${minute}`, commit: code })
  const [, next, commit] = /^(.+)-try-\d+-(.+)$/.exec(v) || []; return next ? t('settings.try', { version: next, commit }) : `AnyOwl ${v}`
}
// The same, short, for beside the name of the page.
const editionShort = v => {
  const [, day, hour, minute] = /^code-\d{4}-([\d-]{5})-(\d\d)(\d\d)-/.exec(v) || []
  if (day) return t('version.code', { when: `${day} ${hour}:${minute}` })
  const [, next] = /^(.+)-try-/.exec(v) || []; return next ? t('version.try', { version: next }) : v
}
const versionButton = () => h('button', { class: 'edition', onclick: () => sheet(versionSheet), 'aria-label': edition(S.version) }, editionShort(S.version), S.renew && !S.renew.step && h('b', {}, t('version.newer', { version: S.renew.version })))
// versionSheet says what runs, what it brought, and whether there is something newer.
function versionSheet() {
  const list = S.new && (S.new[lang] || S.new.en) || [], tag = /^\d+\.\d+\.\d+$/.test(S.version)
  return h('div', { class: 'about' }, h('h2', {}, edition(S.version)),
    S.newest && h('p', { class: 'from' }, S.newest === 'latest' ? light('good', t('version.latest')) : t('version.unknown')),
    S.renew && newerCard(true),
    list.length > 0 && [h('h3', {}, t('version.new')), h('ul', { class: 'brought' }, list.map(x => h('li', {}, x)))],
    h('div', { class: 'actions' }, S.adapters.can && pressing('newer', t('ai.look'), () => call('POST', '/ui/adapters', {}), 'small'),
      away_(t('version.all'), 'https://github.com/limulidae/AnyOwl/' + (tag ? 'releases/tag/v' + S.version : 'blob/main/CHANGELOG.md'))))
}
// The debug record, as a file or on the clipboard. It is fetched with the page's key, like everything else.
async function debugText() {
  const r = await fetch('/ui/debug-log', { headers: { 'X-Page-Key': localStorage.getItem('key') || '' } })
  if (!r.ok) throw Object.assign(new Error('debug'), { code: 'person' })
  return { text: await r.text(), name: (/filename="([^"]+)"/.exec(r.headers.get('Content-Disposition') || '') || [])[1] || 'anyowl-debug.log' }
}
function debugLog() {
  const at = S.debugLog?.path
  return h('section', { class: 'card debug' },
    h('h2', {}, t('settings.debug')),
    h('p', { class: 'note' }, t('settings.debug_note')),
    at && h('p', { class: 'note' }, parts('settings.debug_at', { file: h('code', {}, at) })),
    h('div', { class: 'actions' },
      pressing('debug-download', t('settings.debug_download'), async () => {
        const { text, name } = await debugText()
        const a = document.createElement('a')
        a.href = URL.createObjectURL(new Blob([text], { type: 'text/plain' }))
        a.download = name
        a.click()
        setTimeout(() => URL.revokeObjectURL(a.href), 10000)
      }, 'small'),
      pressing('debug-copy', t('settings.debug_copy'), async () => copy((await debugText()).text), 'small')))
}
function settings() {
  const turn = (name, words, on, body, note) => h('li', {}, sw(words, on, v => act(name, () => call('PATCH', '/ui/settings', body(v))), note))
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, t('settings'))),
    h('ul', { class: 'rows' },
      turn('moveOn', t('settings.move_on'), S.settings.moveOn, v => ({ moveOn: v }), t('settings.move_on_note')),
      turn('noWords', t('settings.words'), !S.settings.noWords, v => ({ noWords: !v }), t('settings.words_note')),
      S.adapters.can && turn('noFetch', t('settings.fetch'), !S.settings.noFetch, v => ({ noFetch: !v }), t('settings.fetch_note')),
      S.owl && owlSwitch()),
    debugLog(),
    h('details', { class: 'deep' }, h('summary', {}, t('settings.advanced')),
      h('div', { class: 'actions' },
        S.adapters.can && pressing('newer', t('settings.fetch_now'), async () => { const v = await call('POST', '/ui/adapters', {}); if (!v.owl) say(v.new ? t('settings.fetched') : t('settings.newest')) }, 'small'),
        S.adapters.serial > 0 && pressing('back', t('settings.fetch_back'), () => call('POST', '/ui/adapters', { back: true }), 'small'),
        phoneSettings(),
        button(t('settings.others'), () => act('others', async () => { await call('DELETE', '/ui/browsers'); say(t('settings.others_done')) }), 'small'),
        button(t('leave'), leaving, 'small danger'))))
}

// leaving removes AnyOwl itself.
let left = false
function leaving() {
  let all = false
  dialog = () => h('div', {}, h('h2', {}, t('leave.title')), h('p', {}, t('leave.words')), sw(t('leave.all'), all, v => { all = v; draw() }),
    h('div', { class: 'actions' }, button(t('leave'), () => act('leave', async () => { await call('POST', '/ui/leave', { all }); left = true; dialog = null }), 'danger'), button(t('cancel'), shut)))
  draw()
}

// The whole

const shut = () => { if (adding === 'phone') endCode(); for (const [id, r] of draft) if (r.timer) keepRights(id, r); else if (S.apps.some(a => a.id === id)) draft.delete(id); dialog = null; secret = null; adding = null; chosen = ''; draw() }
// ask is one question with a yes and a no. It is made anew whenever the page is drawn, so that it speaks the language of the page.
function ask(make) {
  dialog = () => { const q = make(); return h('div', {}, h('h2', {}, q.title), h('p', {}, q.words), h('div', { class: 'actions' }, button(q.yes, () => act('ask', async () => { await q.act(); dialog = null }), q.kind || 'main'), button(t('cancel'), shut))) }
  draw()
}

function go(to) {
  view = to
  if (to === 'log') loadHistory()
  if (to === 'usage') loadUsage()
  scrollTo(0, 0)
  draw()
}

function draw() {
  const from = Date.now()
  document.documentElement.lang = lang
  put(document.getElementById('page'), [whole()])
  const d = document.querySelector('dialog')
  if (d && dialog && !d.open) d.showModal()
  if (d && !dialog && d.open) d.close()
  place()
  tick(from)
}

const alone = (...kids) => h('main', { class: 'alone' }, h('section', { class: 'card' }, h('span', { class: 'logo big', 'aria-hidden': 'true' }), kids, languages()))

function whole() {
  const mid = S && (between() || renewing() && !away)
  if (left) return h('main', { class: 'alone' }, h('section', { class: 'card' }, h('span', { class: 'logo big', 'aria-hidden': 'true' }), h('h1', {}, t('leave.done')), h('p', {}, t(S?.managed ? 'leave.managed' : 'leave.close', { command: { aur: 'sudo pacman -R anyowl-bin', pacman: 'sudo pacman -R anyowl' }[S?.managed] ?? `sudo ${S?.managed} remove anyowl` }))))
  if (barred && elsewhere) return alone(h('h1', {}, t('alone.elsewhere')), h('p', {}, t('alone.close')))
  if (barred) return alone(h('h1', {}, t('alone.unknown')), h('p', {}, t('alone.why')), wake())
  if (!S) return away ? alone(h('h1', {}, t('home.away')), wake()) : h('main', { class: 'alone' })
  const waits = S.links.length + S.wishes.length + (came ? 1 : 0)
  document.title = (waits ? `(${waits}) ` : '') + 'AnyOwl'
  const tab = (id, words) => h('button', { class: view === id ? 'here' : '', 'aria-current': view === id ? 'page' : undefined, onclick: () => go(id) }, icon(id, id === 'home'), h('span', {}, words))
  return h('div', { class: 'whole' },
    h('header', {}, h('div', { class: 'in' },
      h('div', { class: 'brand' }, h('a', { class: 'mark', href: '#', onclick: e => { e.preventDefault(); go('home') } }, h('span', { class: 'logo', 'aria-hidden': 'true' }), 'AnyOwl'), versionButton()),
      h('nav', {}, tab('home', t('home')), tab('log', t('log')), tab('usage', t('usage')), tab('settings', t('settings'))),
      h('div', { class: 'end' }, languages(), pressing('all', S.settings.paused ? t('go_on') : t('pause_all'), () => call('PATCH', '/ui/settings', { paused: !S.settings.paused }), S.settings.paused ? 'main small' : 'small', away)))),
    h('main', {},
      away && !mid && view !== 'home' && h('div', { class: 'strip bad' }, h('b', {}, t('home.away')), wake()),
      S.settings.paused && view !== 'home' && h('p', { class: 'strip' }, t('home.paused')),
      S.mended && h('p', { class: 'strip' }, parts('mended', { file: h('code', {}, S.mended) })),
      h('div', { class: 'waits', 'aria-live': 'polite' }, S.wishes.map(wishCard), came && cameCard(), S.links.map(linkCard)),
      mid ? newerCard() : [newerCard(view === 'settings'),
        view === 'log' ? log() : view === 'usage' ? usagePage() : view === 'settings' ? settings() : waits ? null : [searchCard() || owlCard(), home()]]),
    h('dialog', { onclose: () => { if (dialog) shut() }, onclick: e => { if (e.target.tagName === 'DIALOG') shut() } }, dialog && h('div', { class: 'sheet' }, button(icon('x'), shut, 'icon-button shut', { 'aria-label': t('close') }), dialog())),
    h('div', { class: 'toast' + (toast ? ' up' : '') + (toast && toast.bad ? ' bad' : ''), role: 'status' }, toast ? toast.text : ''))
}

async function follow() {
  let rev = -1, count = ''
  for (;;) {
    try {
      const v = await call('GET', '/ui/state?rev=' + rev), waits = S ? S.links.length : 0
      if (S && S.version !== v.version) return location.reload() // Another version answers: it has a page of its own.
      S = v
      notice()
      if (v.links.length > waits && adding) { dialog = adding = null; view = 'home'; scrollTo(0, 0) } // What the open sheet waited for is here.
      rev = v.rev
      away = false
      // One that was asked and answered between two looks shows only in what its app asked today.
      const asked = [v.day, v.going.length, ...v.apps.map(a => a.id + a.today)].join()
      if (view === 'log' && count !== asked) loadHistory()
      if (view === 'usage' && count !== asked) loadUsage()
      count = asked
      draw()
    } catch {
      if (barred || left) return
      if (!away) quietSince = Date.now()
      away = true
      rev = -1
      draw()
      await new Promise(r => setTimeout(r, 1500))
    }
  }
}

async function begin() {
  langs = await (await fetch('words')).json()
  await speak(langs.some(l => l.code === localStorage.lang) ? localStorage.lang : reads(navigator.languages))
  // The address may carry a ticket from the command, or a site and its code. Neither stays in it.
  const from = new URLSearchParams(location.hash.slice(1))
  if (location.hash || location.pathname !== '/') window.history.replaceState(null, '', '/')
  draw()
  let own = null
  if (from.get('ticket')) {
    try {
      own = await call('POST', '/ui/enter', { ticket: from.get('ticket') })
      localStorage.setItem('key', own.key)
    } catch (e) { if (e.code === 'ticket') toast = { text: wrong('ticket'), bad: true } }
  }
  if (from.get('site') && from.get('code')) came = { site: from.get('site'), code: from.get('code') }
  follow()
  call('POST', '/ui/look').catch(() => {}) // What was found earlier may have changed since.
  // The person's own command, or their yes to the browser's question, brought this one.
  if (own && own.site && own.code) knock(own.site, own.code)
}
addEventListener('hashchange', () => location.reload())
begin()
