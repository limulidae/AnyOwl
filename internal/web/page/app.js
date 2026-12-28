'use strict'

let S = null            // What AnyOwl says there is.
let lang = 'en'
let view = 'apps'
let away = false        // AnyOwl does not answer.
let barred = false      // This browser was not let in.
let elsewhere = null    // Whether the page could be opened in a browser that has.
let came = null         // The site and code that a link brought to this browser, for the person to go on with.
const shown = new Map() // When each thing that waits for a yes was first seen here.
let toast = null
let dialog = null       // What is asked in front of everything: a function that draws it.
let past = null
const unfolded = new Set()  // Rows that are unfolded.
const draft = new Map() // Rights being changed, by app or request.
const busy = new Set()
const tried = new Map() // What the last test of each AI said.
let secret = null       // A key just made: shown once.

// The words of the page, by language, from words/. What one of them lacks is said in English. {name} stands for what is put in.
const words = {}
const text = key => words[lang].page[key] ?? words.en.page[key]
const t = (key, put = {}) => text(key).replace(/\{(\w+)\}/g, (_, k) => typeof put[k] === 'number' ? number(put[k]) : put[k])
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

const failed = code => text('failed.' + code) || code

// Small parts

const icons = {
  apps: 'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z',
  ai: 'M12 3l2.2 6.8L21 12l-6.8 2.2L12 21l-2.2-6.8L3 12l6.8-2.2z',
  log: 'M5 5h14M5 12h14M5 19h9',
  down: 'M6 9l6 6 6-6',
  up: 'M6 15l6-6 6 6',
  site: 'M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18',
  local: 'M4 5h16v11H4zM9 20h6',
  key: 'M11 15a4 4 0 11-8 0 4 4 0 018 0zM10 12l9-9M15 7l3 3',
  folder: 'M3 6h6l2 2h10v11H3z',
  x: 'M6 6l12 12M18 6L6 18',
  check: 'M5 12.5l4.5 4.5L19 7.5',
}
const icon = (name, solid) => h('svg', { viewBox: '0 0 24 24', class: 'icon' + (solid ? ' solid' : ''), 'aria-hidden': 'true' }, h('path', { d: icons[name] }))
const button = (label, onclick, kind, more) => h('button', { type: 'button', class: kind || 'plain', onclick, ...more }, label)
const pressing = (name, label, f, kind) => button(busy.has(name) ? [h('span', { class: 'spin', 'aria-hidden': 'true' }), label] : label, () => act(name, f), kind, { disabled: busy.has(name) })
const away_ = (text, url) => h('a', { href: url, target: '_blank', rel: 'noreferrer' }, text)
const dot = kind => h('span', { class: 'dot ' + kind, 'aria-hidden': 'true' })
const sw = (label, on, onchange, note) => h('label', { class: 'switch' }, h('input', { type: 'checkbox', role: 'switch', checked: !!on, onchange: e => onchange(e.target.checked) }), h('span', { class: 'track', 'aria-hidden': 'true' }), h('span', { class: 'words' }, label, note && h('small', {}, note)))
const pick = (value, list, onchange, label) => h('select', { value, 'aria-label': label, onchange: e => onchange(e.target.value) }, list.map(([v, words]) => h('option', { value: v }, words)))
const number = n => new Intl.NumberFormat(lang).format(n)
const host = at => { try { return new URL(at).host } catch { return at } }

function when(at) {
  const d = new Date(at), today = new Date().toDateString() === d.toDateString()
  return new Intl.DateTimeFormat(lang, today ? { hour: 'numeric', minute: '2-digit' } : { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' }).format(d)
}
const took = ms => ms < 950 ? t('time.instant') : ms < 59500 ? t('time.seconds', { n: Math.round(ms / 1000) }) : t('time.minutes', { n: Math.round(ms / 60000) })

async function copy(text) {
  try { await navigator.clipboard.writeText(text); say(t('copied')) } catch { say(t('copy.failed'), true) }
}
const code = (text, label) => h('div', { class: 'code' }, h('code', {}, text), button(label || t('copy'), () => copy(text), 'small'))

const nameOf = id => (S.ai.find(a => a.id === id) || { name: id }).name
const yours = a => a.way === 'key' ? a.hasKey : a.way === 'local' ? a.state.found : a.state.found
const ready = a => a.ready

// Asking the person: a new app, and what an AI wants to do

// A yes counts only once it could be read: not from a click that was meant for what stood here a moment ago.
const unread = 700
function yesButton(id, make) {
  if (!shown.has(id)) { shown.set(id, Date.now()); setTimeout(draw, unread + 30) }
  return make(Date.now() - shown.get(id) < unread)
}
addEventListener('focus', () => { for (const id of shown.keys()) shown.set(id, Date.now()); setTimeout(draw, unread + 30); if (S) draw() })

function rightsOf(key, from) {
  if (!draft.has(key)) draft.set(key, structuredClone(from))
  return draft.get(key)
}
const set = (r, k, v) => { r[k] = v; r.changed = true; draw() }

const strength = ['no', 'ask', 'box', 'yes']
const usual = 300

// wanted is what the form begins with. Nothing an app asks for loosens a limit: those are the person's.
function wanted(l) {
  const n = l.needs || {}, has = l.more && S.apps.find(a => a.id === l.more)
  if (has) {
    const r = { ...structuredClone(has.rights), ai: has.ai || '', share: has.rights.share || 0, tokens: has.rights.tokens || 0, folders: structuredClone(has.rights.folders || []) }
    r.web ||= !!n.web
    for (const f of n.folders || []) {
      const old = r.folders.find(x => x.path === f.path)
      old ? old.write ||= !!f.write : r.folders.push({ path: f.path, write: !!f.write })
    }
    if (r.folders.length && strength.indexOf(n.commands) > strength.indexOf(r.commands)) r.commands = n.commands
    return r
  }
  // One that is paid for by the question gets a limit from the start.
  const paid = S.ai.find(ready)?.way === 'key'
  return { ai: '', commands: (n.folders || []).length ? n.commands || 'no' : 'no', folders: (n.folders || []).map(f => ({ path: f.path, write: !!f.write })), most: Math.min(n.daily || usual, usual), share: 0, tokens: paid ? 200000 : 0, web: !!n.web }
}

const plain = r => ({ commands: r.commands, folders: r.folders, most: Number(r.most) || 1, share: Number(r.share) || 0, tokens: Number(r.tokens) || 0, web: r.web })

// rightsForm is what an app may do, the same for one that asks and one that is linked.
function rightsForm(key, r, kind) {
  const local = kind === 'local'
  const answers = r.ai ? S.ai.filter(a => a.id === r.ai) : S.ai.filter(ready)
  const tells = answers.some(a => a.tells.plan)
  const apart = S.ai.filter(a => a.can.folders && a.reads).map(a => a.name)
  const finer = r.share > 0 || r.tokens > 0 || unfolded.has('limits ' + key)
  const commands = [
    ['no', t('commands.no')],
    ['ask', t('commands.ask')],
    ['box', t('commands.box')],
    ['yes', t('commands.yes')],
  ]
  return h('div', { class: 'rights' },
    h('div', { class: 'right given' }, h('span', { class: 'mark' }, icon('check')), h('span', {}, t('right.ask'))),
    h('div', { class: 'right' }, sw(t('right.web'), r.web, v => set(r, 'web', v))),
    local && h('div', { class: 'right folders' },
      h('div', { class: 'label' }, t('folders'), !r.folders.length && h('small', {}, t('folders.none'))),
      r.folders.map((f, i) => h('div', { class: 'folder', key: f.path }, icon('folder'), h('code', { title: f.path }, '\u200e' + f.path),
        pick(f.write ? 'w' : 'r', [['r', t('folder.read')], ['w', t('folder.write')]], v => { f.write = v === 'w'; r.changed = true; draw() }, t('folder.may')),
        button(icon('x'), () => { r.folders.splice(i, 1); if (!r.folders.length) r.commands = 'no'; r.changed = true; draw() }, 'icon-button', { 'aria-label': t('folder.remove') }))),
      h('form', { class: 'add', onsubmit: e => { e.preventDefault(); const i = e.target.elements[0]; const p = i.value.trim(); if (p && !r.folders.some(f => f.path === p)) { r.folders.push({ path: p, write: false }); r.changed = true } i.value = ''; draw() } },
        h('input', { type: 'text', spellcheck: 'false', autocapitalize: 'off', placeholder: S.system === 'windows' ? 'C:\\Users\\…\\project' : '/home/…/project', 'aria-label': t('folder.path') }), h('button', { class: 'small' }, t('folder.add'))),
      r.folders.length > 0 && pick(r.commands, commands, v => set(r, 'commands', v), t('commands')),
      r.folders.length > 0 && r.commands === 'yes' && h('p', { class: 'careful' }, t('commands.yes_careful')),
      r.folders.length > 0 && r.commands === 'box' && h('p', { class: 'note' }, apart.length ? t('commands.box_reads', { ais: list(apart) }) : t('commands.box_holds'))),
    h('div', { class: 'right limits' },
      h('label', {}, h('span', {}, t('limit.questions')), h('input', { type: 'number', min: 1, max: 100000, value: r.most, oninput: e => { r.most = e.target.value; r.changed = true; draw() } })),
      h('label', { class: 'answers' }, h('span', {}, t('limit.answers')),
        pick(r.ai || '', [['', t('limit.answers_first')], ...S.ai.filter(a => yours(a) || a.id === r.ai).map(a => [a.id, a.name])], v => { r.ai = v; r.model = ''; r.changed = true; draw() })),
      !finer && button([icon('down'), t('limit.more')], () => { unfolded.add('limits ' + key); draw() }, 'quiet small finer')),
    finer && h('div', { class: 'right limits' },
      h('label', {}, h('span', {}, t('limit.share')), pick(String(r.share || 0), [['0', t('limit.none')], ...[90, 75, 50, 25, 10].map(n => [String(n), n + '%'])], v => set(r, 'share', Number(v)))),
      h('label', {}, h('span', {}, t('limit.tokens')), h('input', { type: 'number', min: 0, step: 10000, placeholder: t('limit.none'), value: r.tokens || '', oninput: e => { r.tokens = e.target.value; r.changed = true; draw() } })),
      Number(r.share) > 0 && !tells && h('p', { class: 'note wide' }, t(answers.length ? 'share.untold' : 'share.untold_all', { ais: list(answers.map(a => a.name)) }))),
    r.ai && r.model !== undefined && (S.ai.find(a => a.id === r.ai)?.state.models || []).length > 0 && h('div', { class: 'right' }, h('label', { class: 'answers' }, h('span', {}, t('model')),
      pick(r.model || '', [['', t('model.as_asked')], ...S.ai.find(a => a.id === r.ai).state.models.map(m => [m.id, m.name])], v => set(r, 'model', v)))))
}

const tag = check => h('div', { class: 'tag' }, h('span', { class: 'hole', 'aria-hidden': 'true' }), h('small', {}, t('link.code')), h('b', {}, check))

function linkCard(l) {
  const r = rightsOf(l.id, wanted(l)), site = l.kind === 'site', more = l.more
  const answer = async yes => {
    await call('POST', '/ui/links/' + l.id, yes ? { yes: true, ai: r.ai, rights: plain(r), replace: l.same && r.beside ? '' : l.same || '' } : { yes: false })
    draft.delete(l.id)
    if (yes) say(t('link.done', { app: l.app }))
  }
  return h('section', { class: 'card ask', key: l.id, 'aria-label': l.app },
    l.check && tag(l.check),
    h('div', { class: 'body' },
      h('h2', {}, more ? t('link.more_title', { app: l.app }) : t('link.title', { app: l.app })),
      h('p', { class: 'from' }, icon(site ? 'site' : 'local'), site ? parts('link.from_site', { site: h('b', {}, host(l.site)), account: h('b', {}, l.account) }) : t('new.local')),
      l.about && h('p', { class: 'quote' }, l.about),
      l.check && h('p', { class: 'same' }, t('link.same_code', { app: l.app })),
      h('h3', {}, t('link.may')),
      more && h('p', { class: 'note' }, t('link.more_note')),
      (l.needs || {}).daily > r.most && h('p', { class: 'note' }, t('link.wishes_daily', { n: l.needs.daily })),
      rightsForm(l.id, r, l.kind),
      l.same && h('div', { class: 'right' }, sw(t('link.replace', { app: l.app }), !r.beside, v => { r.beside = !v; draw() }, t('link.replace_note'))),
      h('div', { class: 'actions' },
        yesButton(l.id, soon => soon ? button(more ? t('link.allow_more') : t('link.allow'), null, 'main', { disabled: true }) : pressing(l.id, more ? t('link.allow_more') : t('link.allow'), () => answer(true), 'main')),
        button(t('link.no'), () => act(l.id, () => answer(false))))))
}

function wishCard(w) {
  const app = S.apps.find(a => a.id === w.app)
  const give = (yes, all) => act(w.id, () => call('POST', '/ui/wishes/' + w.id, { yes, all: !!all }))
  return h('section', { class: 'card ask wish', key: w.id },
    h('div', { class: 'body' },
      h('h2', {}, t('wish.title', { ai: nameOf(S.going.find(g => g.id === w.run)?.ai || ''), app: app ? app.name : '' })),
      h('p', { class: 'from' }, icon('folder'), h('code', {}, w.folder)),
      h('h3', {}, w.tool),
      h('pre', { class: 'whole-text', tabindex: 0 }, w.what || w.tool),
      yesButton(w.id, soon => h('div', { class: 'actions' }, button(t('wish.once'), () => give(true), 'main', { disabled: soon }), button(t('wish.all'), () => give(true, true), 'plain', { disabled: soon }), button(t('wish.no'), () => give(false))))))
}

// Apps

function appRow(a) {
  const now = S.going.filter(g => g.app === a.id), on = unfolded.has(a.id), site = a.kind === 'site', cut = a.line && a.line.trouble === 'site_cut'
  let state, kind
  if (a.paused || S.settings.paused) state = t('state.paused'), kind = 'off'
  else if (now.length) state = t('state.asking'), kind = 'busy'
  else if (site && !a.line.on) state = a.line.trouble ? wrong(a.line.trouble) : t('state.connecting'), kind = cut ? 'bad' : 'wait'
  else state = site ? t('state.connected') : t('state.linked'), kind = 'good'
  return h('li', { class: 'row' + (on ? ' on' : ''), key: a.id },
    h('button', { class: 'head', 'aria-expanded': String(on), onclick: () => { on ? (unfolded.delete(a.id), draft.delete(a.id)) : unfolded.add(a.id); draw() } },
      h('span', { class: 'face' }, [...a.name][0]?.toUpperCase()),
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, site ? `${host(a.site)} · ${a.account}` : t('app.local'))),
      h('span', { class: 'state' }, dot(kind), state),
      h('span', { class: 'count' }, h('small', {}, parts('app.today', { n: h('b', {}, number(a.today)), most: number(a.rights.most) }))),
      icon(on ? 'up' : 'down')),
    now.map(g => h('div', { class: 'now', key: g.id }, h('span', { class: 'spin', 'aria-hidden': 'true' }), h('span', { class: 'title' }, g.title || t('log.private')), g.ai && h('small', {}, nameOf(g.ai)), button(t('stop'), () => act(g.id, () => call('POST', '/ui/stop', { app: a.id, id: g.id })), 'small'))),
    on && appMore(a, now))
}

function appMore(a) {
  const r = rightsOf(a.id, { ...a.rights, folders: a.rights.folders || [], share: a.rights.share || 0, tokens: a.rights.tokens || 0, ai: a.ai || '', model: a.model || '' })
  return h('div', { class: 'more' },
    a.about && h('p', { class: 'quote' }, a.about),
    rightsForm(a.id, r, a.kind),
    h('div', { class: 'actions' },
      r.changed && pressing('save ' + a.id, t('save'), async () => {
        await call('PATCH', '/ui/apps/' + a.id, { ai: r.ai, model: r.model, rights: plain(r) })
        draft.delete(a.id)
        say(t('saved'))
      }, 'main'),
      r.changed && button(t('undo'), () => { draft.delete(a.id); draw() }),
      button(a.paused ? t('go_on') : t('pause'), () => act('pause ' + a.id, () => call('PATCH', '/ui/apps/' + a.id, { paused: !a.paused }))),
      button(t('unlink'), () => ask({
        title: t('unlink.title', { name: a.name }),
        words: t('unlink.words'),
        yes: t('unlink'), kind: 'danger', act: () => call('DELETE', '/ui/apps/' + a.id),
      }), 'quiet danger')))
}

function linkApp() {
  let site = '', key = ''
  dialog = () => h('div', {},
    h('h2', {}, t('new.title')),
    h('h3', {}, icon('site'), t('new.site')),
    h('p', {}, t('new.site_how')),
    h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const f = e.target.elements; knock(f.site.value, f.code.value) } },
      h('label', {}, h('span', {}, t('new.site_address')), h('input', { name: 'site', type: 'text', required: true, spellcheck: 'false', autocapitalize: 'off', placeholder: 'your.site', ready: el => setTimeout(() => el.focus(), 30) })),
      h('label', {}, h('span', {}, t('new.site_code')), h('input', { name: 'code', type: 'text', required: true, spellcheck: 'false', autocomplete: 'off', class: 'mono' })),
      h('button', { class: 'main', disabled: busy.has('knock') }, t('next'))),
    h('h3', {}, icon('local'), t('new.local')),
    h('p', {}, t('new.local_how')),
    h('h3', {}, icon('key'), t('new.key')),
    h('p', {}, t('new.key_how')),
    h('form', { class: 'two', onsubmit: e => { e.preventDefault(); newKey(e.target.elements.name.value) } },
      h('label', {}, h('span', {}, t('new.key_name')), h('input', { name: 'name', type: 'text', required: true })),
      h('button', { disabled: busy.has('newkey') }, t('new.key_make'))))
  draw()
}

const knock = (site, code) => act('knock', async () => {
  came = null
  await call('POST', '/ui/knock', { site: site.trim(), code: code.trim() })
  dialog = null
  view = 'apps'
  scrollTo(0, 0)
})

const newKey = name => act('newkey', async () => {
  const v = await call('POST', '/ui/apps', { name })
  secret = { name, token: v.token }
  dialog = () => h('div', {},
    h('h2', {}, t('key.title', { name: secret.name })),
    h('p', {}, t('key.once')),
    h('h3', {}, t('key.address')), code(`http://127.0.0.1:${S.port}/openai/v1`),
    h('h3', {}, 'Key'), code(secret.token),
    h('h3', {}, t('model')), code('default'),
    h('p', { class: 'note' }, t('key.default')),
    h('div', { class: 'actions' }, button(t('done'), shut, 'main')))
})

// cameCard is for a link that any page could have opened: nothing is called before the person has seen where to.
const cameCard = () => h('section', { class: 'card ask', key: 'came' }, tag(came.code.slice(0, 4).toUpperCase()),
  h('div', { class: 'body' }, h('h2', {}, t('came.title', { site: host(came.site) })),
    h('p', { class: 'same' }, t('came.words')),
    h('div', { class: 'actions' }, button(t('next'), () => knock(came.site, came.code), 'main', { disabled: busy.has('knock') }), button(t('link.no'), () => { came = null; draw() }))))

function apps() {
  const none = !S.apps.length, can = S.ai.filter(ready)
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, t('apps')), button(t('apps.link'), linkApp, 'main')),
    none ? h('section', { class: 'card first' },
      h('h2', {}, t('first.title')),
      h('p', { class: 'note' }, t('first.words')),
      h('ol', {},
        h('li', { class: can.length ? 'done' : '' }, h('b', {}, t('first.ai')), h('span', {}, can.length ? can.map(a => a.name).join(t('comma')) : S.ai.every(a => a.looked) ? t('first.ai_none') : t('first.ai_looking')), !can.length && button(t('first.ai_setup'), () => go('ai'), 'main')),
        h('li', {}, h('b', {}, t('first.app')), h('span', {}, t('first.app_how')), button(t('apps.link'), linkApp)),
        h('li', {}, h('b', {}, t('first.demo')), h('span', {}, t('first.demo_how')), code('anyowl demo')))) :
      h('ul', { class: 'rows' }, S.apps.map(appRow)),
    !none && h('p', { class: 'foot' }, t('apps.note')))
}

// AI


const kindOf = k => text('plan.' + k) || String(k).replaceAll('_', ' ')

function aiState(a) {
  const s = a.state
  if (!a.looked) return ['wait', t('ai.looking')]
  if (a.off) return ['off', t('ai.off')]
  if (s.trouble) return ['bad', failed(s.trouble.code)]
  if (a.way === 'key' && !a.hasKey) return ['off', t('ai.no_key')]
  if (!s.found) return ['off', a.way === 'local' ? t('ai.not_running') : t('ai.not_here')]
  if (!s.signedIn) return ['wait', a.way === 'local' ? t('ai.no_model') : t('ai.signed_out')]
  return ['good', t('ai.ready')]
}

function inWindow(a, what) {
  const command = what === 'signin' ? a.signIn : a.install
  const title = what === 'signin' ? t('window.signin', { name: a.name }) : a.state.found ? t('window.update', { name: a.name }) : t('window.install', { name: a.name })
  dialog = () => {
    const now = S.ai.find(x => x.id === a.id)
    const over = what === 'signin' ? now.state.signedIn : now.state.found && !now.state.trouble
    if (over) return h('div', {}, h('h2', {}, title), h('p', { class: 'well' }, icon('check'), what === 'signin' ? t('window.signed_in', { name: a.name }) : t('window.installed', { name: a.name, version: now.state.version || '' })),
      h('div', { class: 'actions' }, what === 'install' && !now.state.signedIn && now.signIn ? button(t('window.now_signin'), () => inWindow(now, 'signin'), 'main') : button(t('done'), shut, 'main')))
    return h('div', {}, h('h2', {}, title),
      h('p', {}, what === 'signin' ? [t('window.signin_how', { name: a.name }), ' ', now.state.apart && t('window.signin_apart', { name: a.name })] : t('window.install_how', { company: a.company })),
      code(command),
      S.screen ? h('p', { class: 'note' }, t('window.opens')) : h('p', { class: 'note' }, t('window.no_screen')),
      h('div', { class: 'actions' }, S.screen && pressing('window', what === 'signin' ? t('window.open') : t('window.run'), async () => { await call('POST', `/ui/ai/${a.id}/terminal`, { what }); say(t('window.opened')) }, 'main'),
        pressing('look', t('ai.look'), () => call('POST', `/ui/ai/${a.id}/look`)), button(t('close'), shut)))
  }
  draw()
}

// The rules in the reader's language, as long as those words were made from the rules that stand in the adapter now.
const says = a => { const r = words[lang].rules?.[a.id]; return r && r.read === a.terms.read ? r.says : a.terms.says }
const rules = a => h('p', { class: 'quote' + (a.terms.clear ? '' : ' unclear') }, says(a), ' ', away_(t('rules.read'), a.terms.url))

function keyFor(a) {
  dialog = () => {
    const now = S.ai.find(x => x.id === a.id), s = now.state
    return h('div', {}, h('h2', {}, a.hasKey ? t('service.key_again', { name: a.name }) : a.place && a.id === 'own' ? t('service.add_own') : t('service.add', { name: a.name })),
      h('p', {}, a.keyPage ? [parts('key.where', { site: away_(host(a.keyPage), a.keyPage) }), ' '] : null, t('service.key_note')),
      rules(a),
      h('form', { class: 'stack', onsubmit: e => {
        e.preventDefault()
        const f = e.target.elements
        act('key', async () => {
          await call('PATCH', '/ui/ai/' + a.id, { key: f.key.value, ...(a.place && { address: f.address.value }) })
          S = await call('GET', '/ui/state?rev=-1')
          const n = S.ai.find(x => x.id === a.id)
          if (n.state.trouble) return say(`${failed(n.state.trouble.code)}: ${n.state.trouble.words}`, true)
          dialog = null
          unfolded.add(a.id)
          say(t('service.ready', { name: a.name }))
        })
      } },
        a.place && h('label', {}, h('span', {}, t('service.address')), h('input', { name: 'address', type: 'url', required: true, spellcheck: 'false', class: 'mono', placeholder: a.place, value: a.address || '' })),
        h('label', {}, h('span', {}, 'Key'), h('input', { name: 'key', type: 'password', required: true, autocomplete: 'off', class: 'mono', ready: el => setTimeout(() => el.focus(), 30) })),
        now.hasKey && s.trouble && h('p', { class: 'careful' }, s.trouble.words),
        h('div', { class: 'actions' }, h('button', { class: 'main', disabled: busy.has('key') }, busy.has('key') && h('span', { class: 'spin' }), t('service.save')))))
  }
  draw()
}

// localFor is for a program that runs open models here: how it is started is its own matter.
function localFor(a) {
  const there = async () => {
    await call('PATCH', '/ui/ai/' + a.id, { address: document.querySelector('dialog [name=at]').value })
    S = await call('GET', '/ui/state?rev=-1')
    const n = S.ai.find(x => x.id === a.id).state
    if (!n.found) say(t('local.silent') + (n.trouble ? ' ' + n.trouble.words : ''), true)
  }
  dialog = () => {
    const now = S.ai.find(x => x.id === a.id)
    if (now.state.found) return h('div', {}, h('h2', {}, a.name), h('p', { class: 'well' }, icon('check'), now.state.models.length ? t('local.found', { name: a.name, n: now.state.models.length }) : t('local.found_empty', { name: a.name })), h('div', { class: 'actions' }, button(t('done'), shut, 'main')))
    return h('div', {}, h('h2', {}, a.name), rules(a),
      h('p', {}, parts('local.start', { address: h('code', {}, now.address) }), ' ', away_(t('local.how'), a.official)),
      a.install && button(t('local.not_installed'), () => inWindow(a, 'install'), 'small'),
      h('form', { class: 'two', onsubmit: e => { e.preventDefault(); act('at', there) } },
        h('label', {}, h('span', {}, t('local.other_address')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', value: now.address })), pressing('at', t('local.look'), there, 'main')))
  }
  draw()
}

function step(a) {
  const s = a.state
  if (!a.looked || a.off) return null
  if (a.way === 'key' && !a.hasKey) return button(t('ai.add_key'), () => keyFor(a))
  if (s.trouble && s.trouble.code === 'not_signed_in' && a.way === 'key') return button(t('ai.other_key'), () => keyFor(a))
  if (s.trouble && s.trouble.code === 'ai_too_old' && a.install) return button(t('ai.update'), () => inWindow(a, 'install'))
  if (!s.found && a.install) return button(t('ai.install'), () => inWindow(a, 'install'))
  if (s.found && !s.signedIn && !s.trouble && a.signIn) return button(t('ai.signin'), () => inWindow(a, 'signin'), 'main')
  return null
}

function aiRow(a, i, all) {
  const [kind, words] = aiState(a), on = unfolded.has(a.id), s = a.state
  const move = by => { const ids = all.map(x => x.id); ids.splice(i, 1); ids.splice(i + by, 0, a.id); act('order', () => call('PATCH', '/ui/settings', { order: ids })) }
  return h('li', { class: 'row ai' + (on ? ' on' : ''), key: a.id },
    h('div', { class: 'line' },
      h('span', { class: 'place' }, all.length > 1 && [button(icon('up'), () => move(-1), 'icon-button', { disabled: i === 0, 'aria-label': t('order.up') }), button(icon('down'), () => move(1), 'icon-button', { disabled: i === all.length - 1, 'aria-label': t('order.down') })]),
      h('button', { class: 'head', 'aria-expanded': String(on), onclick: () => { on ? unfolded.delete(a.id) : unfolded.add(a.id); draw() } },
        h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, [t('way.' + a.way), s.version].filter(Boolean).join(' · '))),
        h('span', { class: 'state' }, dot(kind), words), icon(on ? 'up' : 'down')),
      step(a)),
    a.plans.filter(p => p.used >= 0).length > 0 && h('div', { class: 'plans' }, a.plans.filter(p => p.used >= 0).map(p => h('div', { class: 'plan' }, h('span', {}, kindOf(p.kind)), h('span', { class: 'bar' + (p.used >= .9 ? ' full' : ''), fill: Math.min(100, p.used * 100) + '%' }), h('b', {}, Math.round(p.used * 100) + '%'), new Date(p.resets) > new Date() && h('small', {}, t('plan.anew', { when: when(p.resets) }))))),
    on && aiMore(a))
}

function aiMore(a) {
  const s = a.state, can = a.can, last = tried.get(a.id)
  const cans = [can.stream && t('can.stream'), can.images && t('can.images'), can.web && t('can.web'), can.folders && t('can.folders'), can.continue && t('can.continue')].filter(Boolean)
  return h('div', { class: 'more' },
    s.trouble && h('p', { class: 'careful' }, s.trouble.words),
    h('dl', {},
      s.version && [h('dt', {}, t('ai.version')), h('dd', {}, s.version, s.fit !== 'none' && h('small', {}, ' ', s.fit === 'tested' ? t('ai.tested', { n: s.adapter }) : t('ai.newer', { n: s.adapter })))],
      s.path && a.way !== 'key' && [h('dt', {}, t('ai.where')), h('dd', {}, (s.copies || []).length > 1 ? pick(s.path, s.copies.map(c => [c.path, `${c.path}  ${c.version}`]), path => act('path', () => call('PATCH', '/ui/ai/' + a.id, { path })), t('ai.which')) : h('code', {}, s.path))],
      h('dt', {}, t('ai.can')), h('dd', {}, cans.join(t('comma'))),
      s.models.length > 0 && a.way !== 'subscription' ? [h('dt', {}, t('model')), h('dd', {}, pick(a.model, [['', s.usual ? t('model.usual', { model: s.usual }) : t('model.own')], ...s.models.map(m => [m.id, m.name])], v => act('model', () => call('PATCH', '/ui/ai/' + a.id, { model: v })), t('model.note')))] : s.models.length > 0 && [h('dt', {}, t('models')), h('dd', {}, s.models.slice(0, 12).map(m => m.name).join(t('comma')), s.models.length > 12 && ' ', s.models.length > 12 && t('models.more', { n: s.models.length - 12 }))],
      h('dt', {}, t('rules')), h('dd', { class: a.terms.clear ? '' : 'unclear' }, says(a), ' ', away_(t('rules.open'), a.terms.url)),
      h('dt', {}, t('way')), h('dd', {}, a.way === 'subscription' ? t('way.program', { company: a.company }) : a.id === 'own' ? t('way.own_address') : a.way === 'key' ? t('way.api', { company: a.company }) : t('way.local_address'), ' ', away_(t('way.docs'), a.official)),
      a.tried !== 'real' && [h('dt', {}, t('tried')), h('dd', {}, a.tried === 'stand-in' ? t('tried.stand_in') : t('tried.no'))]),
    (a.way === 'local' || a.place) && h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const v = e.target.elements.at.value; act('at', () => call('PATCH', '/ui/ai/' + a.id, { address: v })) } }, h('label', {}, h('span', {}, t('ai.address')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', value: a.address })), h('button', { class: 'small' }, t('save'))),
    last && h('p', { class: last.code ? 'careful' : 'well' }, last.code ? [failed(last.code), last.said && h('small', {}, last.said)] : [icon('check'), h('span', {}, `“${last.text}”`, h('small', {}, [last.model, took(last.ms)].filter(Boolean).join(' · ')))]),
    h('div', { class: 'actions' },
      ready(a) && pressing('try ' + a.id, busy.has('try ' + a.id) ? t('ai.trying') : t('ai.try'), async () => { tried.delete(a.id); tried.set(a.id, await call('POST', `/ui/ai/${a.id}/try`)) }),
      pressing('look ' + a.id, t('ai.look'), () => call('POST', `/ui/ai/${a.id}/look`)),
      a.way === 'key' && a.hasKey && button(t('ai.other_key'), () => keyFor(a)),
      a.way === 'key' && a.hasKey && button(t('ai.remove_key'), () => act('nokey', () => call('PATCH', '/ui/ai/' + a.id, { key: '' })), 'quiet danger'),
      yours(a) && button(a.off ? t('ai.switch_on') : t('ai.switch_off'), () => act('off', () => call('PATCH', '/ui/ai/' + a.id, { off: !a.off })), 'quiet')))
}

function ais() {
  const mine = S.ai.filter(yours), rest = S.ai.filter(a => !yours(a))
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, 'AI')),
    mine.length > 0 && h('p', { class: 'lead' }, t('ai.order')),
    mine.length > 0 && h('ul', { class: 'rows' }, mine.map(aiRow)),
    mine.length > 1 && h('div', { class: 'card slim' }, sw(t('ai.move_on'), S.settings.moveOn, v => act('moveOn', () => call('PATCH', '/ui/settings', { moveOn: v })), t('ai.move_on_note'))),
    S.adapters.can && h('div', { class: 'card slim' }, sw(t('adapters.daily'), !S.settings.noFetch, v => act('noFetch', () => call('PATCH', '/ui/settings', { noFetch: !v })),
      S.adapters.serial ? t('adapters.signed', { date: S.adapters.made }) : t('adapters.own')),
      h('div', { class: 'actions' }, pressing('newer', t('adapters.look'), async () => { const v = await call('POST', '/ui/adapters', {}); say(v.new ? t('adapters.new') : t('adapters.none')) }, 'small'),
        S.adapters.serial > 0 && pressing('back', t('adapters.back'), () => call('POST', '/ui/adapters', { back: true }), 'small quiet'))),
    ['subscription', 'local', 'key'].map(w => {
      const some = rest.filter(a => a.way === w).sort((a, b) => (a.id === 'own') - (b.id === 'own'))
      return some.length > 0 && h('div', { key: w }, h('h2', { class: 'group' }, w === 'subscription' ? t('group.subscription') : w === 'local' ? t('group.local') : t('group.key')),
        w === 'subscription' ? h('ul', { class: 'rows' }, some.map(a => aiRow(a, 0, [a]))) : h('div', { class: 'tiles' }, some.map(a => button(a.name, () => w === 'key' ? keyFor(a) : localFor(a), 'tile', { key: a.id }))))
    }))
}

// History

async function loadHistory() {
  try { past = await call('GET', '/ui/log') } catch { past = past || [] }
  draw()
}

function logRow(d, i) {
  const id = d.app + d.id + d.at, on = unfolded.has(id)
  return h('li', { class: 'row' + (on ? ' on' : ''), key: id },
    h('button', { class: 'head', 'aria-expanded': String(on), onclick: () => { on ? unfolded.delete(id) : unfolded.add(id); draw() } },
      dot(!d.code ? 'good' : d.code === 'stopped' ? 'off' : 'bad'),
      h('span', { class: 'who' }, h('b', {}, d.title || t('log.private')), h('small', {}, [d.name, d.ai && nameOf(d.ai), (d.in || d.out) && t('log.tokens', { n: (d.in || 0) + (d.out || 0) }), d.code && failed(d.code), d.times > 1 && t('log.times', { n: d.times })].filter(Boolean).join(' · '))),
      h('span', { class: 'count' }, h('small', {}, when(d.at)), h('small', {}, took(d.ms)))),
    on && h('div', { class: 'more' },
      d.folder && h('p', { class: 'from' }, icon('folder'), h('code', {}, d.folder)),
      d.text && [h('h3', {}, t('log.asked')), h('pre', {}, d.text)],
      (d.did || []).length > 0 && [h('h3', {}, t('log.did')), h('ul', { class: 'did' }, d.did.map(x => h('li', { class: x.ok ? '' : 'no' }, h('b', {}, x.tool), ' ', h('code', {}, x.what))))],
      d.answer && [h('h3', {}, t('log.answered')), h('pre', {}, d.answer)],
      d.code && h('p', { class: 'careful' }, failed(d.code), d.said && h('small', {}, d.said)),
      !d.text && !d.answer && !d.code && h('p', { class: 'note' }, t('log.no_words'))))
}

function log() {
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, t('log')), past && past.length > 0 && button(t('log.clear'), () => ask({ title: t('log.clear_title'), words: t('log.clear_words'), yes: t('log.clear'), kind: 'danger', act: async () => { await call('DELETE', '/ui/log'); past = [] } }))),
    h('p', { class: 'lead' }, t('log.about')),
    past === null ? h('p', { class: 'note' }, '…') : past.length ? h('ul', { class: 'rows' }, past.map(logRow)) : h('section', { class: 'card empty' }, t('log.empty')),
    h('div', { class: 'card slim' }, sw(t('log.leave_out'), S.settings.noWords, v => act('noWords', () => call('PATCH', '/ui/settings', { noWords: v })), t('log.leave_out_note'))))
}

// The whole

const shut = () => { dialog = null; secret = null; draw() }
function ask(q) {
  dialog = () => h('div', {}, h('h2', {}, q.title), h('p', {}, q.words), h('div', { class: 'actions' }, button(q.yes, () => act('ask', async () => { await q.act(); dialog = null }), q.kind || 'main'), button(t('cancel'), shut)))
  draw()
}

function go(to) {
  view = to
  if (to === 'log') loadHistory()
  scrollTo(0, 0)
  draw()
}

function draw() {
  document.documentElement.lang = lang
  put(document.getElementById('page'), [whole()])
  const d = document.querySelector('dialog')
  if (d && dialog && !d.open) d.showModal()
  if (d && !dialog && d.open) d.close()
}

function whole() {
  if (barred && elsewhere) return h('main', { class: 'alone' }, h('section', { class: 'card' }, h('h1', {}, 'AnyOwl'), h('p', { class: 'well' }, icon('check'), t('alone.elsewhere')), languages()))
  if (barred) return h('main', { class: 'alone' }, h('section', { class: 'card' }, h('h1', {}, 'AnyOwl'), h('p', {}, t('alone.unknown')), code('anyowl'), h('p', { class: 'note' }, t('alone.why')), languages()))
  if (!S) return h('main', { class: 'alone' }, h('p', { class: 'note' }, away ? t('alone.off') : '…'))
  const waits = S.links.length + S.wishes.length + (came ? 1 : 0)
  document.title = (waits ? `(${waits}) ` : '') + 'AnyOwl'
  const tab = (id, words) => h('button', { class: view === id ? 'here' : '', 'aria-current': view === id ? 'page' : undefined, onclick: () => go(id) }, icon(id, id !== 'log'), h('span', {}, words))
  return h('div', { class: 'whole' },
    h('header', {}, h('div', { class: 'in' },
      h('a', { class: 'mark', href: '#', onclick: e => { e.preventDefault(); go('apps') } }, h('span', { class: 'logo', 'aria-hidden': 'true' }), 'AnyOwl'),
      h('nav', {}, tab('apps', 'Apps'), tab('ai', 'AI'), tab('log', t('log'))),
      h('div', { class: 'end' }, languages(), pressing('all', S.settings.paused ? t('go_on') : t('pause_all'), () => call('PATCH', '/ui/settings', { paused: !S.settings.paused }), S.settings.paused ? 'main small' : 'small')))),
    h('main', {},
      away && h('p', { class: 'strip bad' }, t('away')),
      S.settings.paused && h('p', { class: 'strip' }, t('all_paused')),
      S.mended && h('p', { class: 'strip' }, parts('mended', { file: h('code', {}, S.mended) })),
      h('div', { class: 'waits', 'aria-live': 'polite' }, S.wishes.map(wishCard), came && cameCard(), S.links.map(linkCard)),
      view === 'ai' ? ais() : view === 'log' ? log() : apps(),
      h('footer', {}, `AnyOwl ${S.version}`, button(t('others'), () => act('others', async () => { await call('DELETE', '/ui/browsers'); say(t('others.done')) }), 'quiet small'))),
    h('dialog', { onclose: () => { if (dialog) shut() }, onclick: e => { if (e.target.tagName === 'DIALOG') shut() } }, dialog && h('div', { class: 'sheet' }, button(icon('x'), shut, 'icon-button shut', { 'aria-label': t('close') }), dialog())),
    h('div', { class: 'toast' + (toast ? ' up' : '') + (toast && toast.bad ? ' bad' : ''), role: 'status' }, toast ? toast.text : ''))
}

const other = () => lang === 'en' ? 'zh-TW' : 'en'
const languages = () => h('button', { class: 'small quiet', lang: other(), onclick: () => { lang = localStorage.lang = other(); draw() } }, words[other()].language)

async function follow() {
  let rev = -1, count = -1
  for (;;) {
    try {
      const v = await call('GET', '/ui/state?rev=' + rev)
      S = v
      rev = v.rev
      away = false
      if (view === 'log' && count !== v.going.length) loadHistory()
      count = v.going.length
      draw()
    } catch {
      if (barred) return
      away = true
      rev = -1
      draw()
      await new Promise(r => setTimeout(r, 1500))
    }
  }
}

async function begin() {
  for (const l of ['en', 'zh-TW']) words[l] = await (await fetch(`words/${l}.json`)).json()
  lang = localStorage.lang || (/^zh/i.test(navigator.language) ? 'zh-TW' : 'en')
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
  // The person's own command, or their yes to the browser's question, brought this one.
  if (own && own.site && own.code) knock(own.site, own.code)
}
addEventListener('hashchange', () => location.reload())
begin()
