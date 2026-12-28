'use strict'
// The first page: the person's AIs on one side, their apps on the other, this computer between them, and a line for every connection
// there is. Nothing here is acted: a line is whole when the connection is, and something moves on it only while a question is answered.

let began = {}          // When each test was started here.
let won = null          // The app that was allowed just now, until the person has seen that it is connected.
let adding = null       // Which way of connecting an app is being shown.
const fresh = new Map() // What became ready or connected while the page was open, and until when that shows.
let before = null       // How things stood the last time.

const isFresh = id => fresh.get(id) > Date.now()

// notice compares what there is with what there was.
function notice() {
  const now = new Map([...S.ai.filter(ready).map(a => ['ai ' + a.id, true]), ...S.apps.filter(linked).map(a => ['app ' + a.id, true])])
  if (before) for (const id of now.keys()) if (!before.has(id)) fresh.set(id, Date.now() + 2600)
  before = now
}
const linked = a => a.kind === 'site' ? !!a.line.on : true

const seconds = ms => t('time.seconds', { n: ms < 9950 ? Math.round(ms / 100) / 10 : Math.round(ms / 1000) })
function ago(at) {
  const s = Math.max(0, (Date.now() - new Date(at)) / 1000), f = new Intl.RelativeTimeFormat(lang, { numeric: 'auto', style: 'short' })
  return s < 50 ? t('ago.now') : s < 3000 ? f.format(-Math.round(s / 60), 'minute') : s < 80000 ? f.format(-Math.round(s / 3600), 'hour') : f.format(-Math.round(s / 86400), 'day')
}

// The owl is this computer. Its eyes move while it looks for AIs, and are shut while everything is paused.
function owl(mood) {
  const eye = x => [h('circle', { class: 'white', cx: x, cy: 15.5, r: 6 }), h('g', { class: 'eye' }, h('circle', { class: 'pupil', cx: x, cy: 15.5, r: 2.7 }), h('circle', { class: 'glint', cx: x + 1, cy: 14.4, r: .9 }))]
  return h('svg', { class: 'owl ' + mood, viewBox: '0 0 32 32', 'aria-hidden': 'true' },
    h('path', { class: 'head', d: 'M2.5 3.5C7 3.5 12.5 5 16 8.5 19.5 5 25 3.5 29.5 3.5 28.8 6.5 29 9.5 29 13v5c0 7.5-5.5 12.5-13 12.5S3 25.5 3 18v-5c0-3.5.2-6.5-.5-9.5Z' }),
    h('g', { class: 'open' }, eye(10), eye(22)),
    h('path', { class: 'shut', d: 'M6.5 16c1.8 1.9 5.2 1.9 7 0M18.5 16c1.8 1.9 5.2 1.9 7 0' }),
    h('path', { class: 'glad', d: 'M6.5 17c1.8-3 5.2-3 7 0M18.5 17c1.8-3 5.2-3 7 0' }),
    h('path', { class: 'beak', d: 'M13.8 19.5h4.4L16 24Z' }))
}

function home() {
  const mine = S.ai.filter(a => yours(a)), searched = S.ai.filter(a => a.looking && !yours(a) && a.way !== 'key')
  const good = mine.filter(ready), asked = S.going[0], trying = Object.keys(began), asleep = away || S.settings.paused
  const looking = S.ai.some(a => a.way !== 'key' && (a.looking || !a.looked))
  const new_ = S.apps.find(a => isFresh('app ' + a.id)) || S.ai.find(a => isFresh('ai ' + a.id))
  const mood = asleep ? 'asleep' : new_ ? 'happy' : asked || trying.length ? 'busy' : looking ? 'looks' : 'awake'
  const on = S.apps.filter(a => linked(a) && !a.paused).length
  const head = away ? t('home.away') : S.settings.paused ? t('home.paused')
    : isFresh('app ' + (new_ || {}).id) || isFresh('ai ' + (new_ || {}).id) ? t(S.apps.includes(new_) ? 'link.done' : 'home.found', { app: new_.name, name: new_.name })
      : asked ? t('home.asked', { ai: asked.ai ? nameOf(asked.ai) : 'AnyOwl', app: (S.apps.find(a => a.id === asked.app) || {}).name || '' })
        : looking && !good.length ? t('home.looking') : !good.length ? t('home.none') : many('home.ready', good.length)
  const lead = away ? t('home.away_how') : S.settings.paused ? t('home.paused_how') : !good.length ? (looking ? t('home.looking_where') : t('home.none_how')) : !S.apps.length ? many('home.no_apps', good.length) : many('home.apps', on)
  return h('div', { class: 'home' },
    won && S.apps.some(a => a.id === won) ? wonCard() : h('div', { class: 'say', role: 'status', key: 'say' }, h('h1', {}, head), h('p', { class: 'lead' }, lead)),
    h('section', { class: 'hub' + (asleep ? ' asleep' : '') },
      h('svg', { class: 'wires', 'aria-hidden': 'true' }, [...mine, ...searched].map(aiWire), S.apps.map(appWire), S.links.filter(l => !l.more).map(l => wire('ask ' + l.id, 'down'))),
      h('div', { class: 'side ais' }, h('h2', {}, t('home.ais')),
        mine.map(aiCard),
        searched.length > 0 && h('div', { class: 'seek', key: 'seek' }, searched.map(a => h('span', { class: 'chip', key: a.id, 'data-at': 'ai ' + a.id }, h('span', { class: 'spin' }), a.name))),
        !mine.length && !looking && S.ai.filter(a => a.way === 'subscription').map(a => h('article', { class: 'thing none bare', key: a.id }, h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, t('ai.not_here'))), step(a))),
        h('button', { class: 'quiet small add', key: 'add', onclick: () => go('ai') }, icon('plus'), t('home.add_ai'))),
      h('div', { class: 'middle', 'data-at': 'owl' }, h('div', { class: 'nest ' + mood }, owl(mood)), h('b', {}, 'AnyOwl'), h('small', {}, t('home.here'))),
      h('div', { class: 'side apps' }, h('h2', {}, t('home.your_apps')),
        S.apps.map(appCard),
        S.links.filter(l => !l.more).map(askingCard),
        !S.apps.length && S.links.length ? null : !S.apps.length ? h('div', { class: 'slot', key: 'slot' }, h('b', {}, t('slot.title')), h('p', {}, t('slot.words')),
          pressing('demo', t('demo.try'), tryDemo, 'main', !good.length), button(t('slot.other'), linkApp, 'quiet small'))
          : h('button', { class: 'quiet small add', key: 'add', onclick: linkApp }, icon('plus'), t('apps.link')))),
    h('p', { class: 'foot promise' }, icon('shield'), t('home.promise')))
}

const many = (key, n) => t(n === 1 && text(key + '_one') ? key + '_one' : key, { n })

// Lines. Where they run is measured after the page is written.
const wire = (id, kind) => h('g', { key: id, class: 'wire ' + kind, 'data-wire': id }, h('path', { class: 'base', pathLength: 1 }), h('path', { class: 'dots' }))
function aiWire(a) {
  const id = 'ai ' + a.id, run = S.going.find(g => g.ai === a.id)
  const kind = a.looking ? 'look' : !ready(a) ? 'none' : began[a.id] ? 'on out' : run ? 'on ' + (run.writing ? 'in' : 'out') : 'on'
  return wire(id, kind + (isFresh(id) ? ' fresh' : ''))
}
function appWire(a) {
  const id = 'app ' + a.id, run = S.going.find(g => g.app === a.id)
  const kind = a.paused ? 'none' : !linked(a) ? 'down' : run ? 'on ' + (run.writing ? 'out' : 'in') : 'on'
  return wire(id, kind + (isFresh(id) ? ' fresh' : ''))
}

function place() {
  const hub = document.querySelector('.hub'), middle = hub && hub.querySelector('.nest')
  if (!hub) return
  const all = hub.getBoundingClientRect(), o = middle.getBoundingClientRect(), narrow = innerWidth <= 760
  const svg = hub.querySelector('.wires')
  svg.setAttribute('viewBox', `0 0 ${all.width} ${all.height}`)
  for (const g of svg.querySelectorAll('[data-wire]')) {
    const at = hub.querySelector(`[data-at="${CSS.escape(g.dataset.wire)}"]`)
    if (!at) continue
    const r = at.getBoundingClientRect(), app = !g.dataset.wire.startsWith('ai ')
    const y = r.top + Math.min(r.height / 2, 34) - all.top, oy = o.top + o.height / 2 - all.top
    let d
    if (narrow) {
      // One beside the other they would cross the cards: they share a rail at the edge.
      const x = r.left - all.left, rail = 9, down = Math.sign(oy - y) || 1, ox = o.left - all.left + 8
      d = `M${x} ${y} H${rail + 9} Q${rail} ${y} ${rail} ${y + 9 * down} V${oy - 9 * down} Q${rail} ${oy} ${rail + 9} ${oy} H${ox}`
    } else {
      const x = (app ? r.left : r.right) - all.left, ox = (app ? o.right - 6 : o.left + 6) - all.left, mid = (x + ox) / 2
      d = `M${x} ${y} C${mid} ${y} ${mid} ${oy} ${ox} ${oy}`
    }
    for (const p of g.children) if (p.getAttribute('d') !== d) p.setAttribute('d', d)
  }
}
addEventListener('resize', place)

// light is how something is, in one glance and in one word.
const light = (kind, words) => h('span', { class: 'light ' + kind }, h('i', { 'aria-hidden': 'true' }), words)

function aiCard(a) {
  const [kind, words] = aiState(a), s = a.state, id = 'ai ' + a.id, model = a.model || s.usual
  return h('article', { class: 'thing' + (isFresh(id) ? ' fresh' : '') + (ready(a) ? '' : ' none'), key: a.id, 'data-at': id },
    h('button', { class: 'main', onclick: () => sheet(() => aiSheet(a.id)) },
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, [t('way.' + a.way), model || s.version].filter(Boolean).join(' · '))),
      a.looking ? light('look', t('ai.looking')) : light(kind, words)),
    ready(a) && a.plans.length > 0 && h('div', { class: 'meters' }, a.plans.map(p => h('span', { class: 'meter', title: new Date(p.resets) > new Date() ? t('plan.anew', { when: when(p.resets) }) : undefined }, h('small', {}, planOf(p)), h('span', { class: 'bar' + (p.used >= .9 ? ' full' : ''), fill: Math.min(100, p.used * 100) + '%' }), h('small', {}, Math.round(p.used * 100) + '%')))),
    ready(a) ? h('div', { class: 'does' }, testButton(a), testSaid(a)) : a.looking ? null : step(a) && h('div', { class: 'does' }, step(a)))
}

const testButton = a => button(began[a.id] ? [h('span', { class: 'spin', 'aria-hidden': 'true' }), h('span', { class: 'clock' }, seconds(Date.now() - began[a.id]))] : t('ai.try'), () => test(a), 'small', { disabled: !!began[a.id] || S.settings.paused })
function testSaid(a) {
  const last = tried.get(a.id)
  if (began[a.id]) return h('small', { key: 'said' }, t('ai.trying'))
  if (!last) return h('small', { key: 'said' }, t('uses.' + a.way))
  if (last.code) return h('small', { class: 'no', key: 'said' }, failed(last.code))
  return h('small', { class: 'yes', key: 'said' }, icon('check'), t('ai.answered', { time: seconds(last.ms) }))
}

async function test(a) {
  tried.delete(a.id)
  began[a.id] = Date.now()
  tick()
  await act('try ' + a.id, async () => { tried.set(a.id, await call('POST', `/ui/ai/${a.id}/try`)) })
  delete began[a.id]
  draw()
}

function appCard(a) {
  const id = 'app ' + a.id, now = S.going.filter(g => g.app === a.id), site = a.kind === 'site', l = a.line || {}
  let state
  if (a.paused || S.settings.paused) state = light('off', t('state.paused'))
  else if (now.length) state = light('busy', t('state.asking'))
  else if (!site) state = light('good', t('state.allowed'))
  else if (l.on) state = light('good', t('state.connected'))
  else if (l.trouble === 'site_cut') state = light('bad', wrong(l.trouble))
  else state = light('wait', l.trouble ? t('state.lost') : t('state.connecting'))
  const wait = Math.ceil((new Date(l.next) - Date.now()) / 1000), down = site && !l.on && l.trouble && l.trouble !== 'site_cut' && !a.paused
  return h('article', { class: 'thing app' + (isFresh(id) ? ' fresh' : '') + (linked(a) && !a.paused ? '' : ' none'), key: a.id, 'data-at': id },
    h('button', { class: 'main', onclick: () => sheet(() => appSheet(a.id)) },
      h('span', { class: 'face' }, [...a.name][0]?.toUpperCase()),
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, site ? a.open ? t('demo.card') : `${host(a.site)} · ${a.account}` : t('app.local'))),
      state),
    now.map(g => h('div', { class: 'asking', key: g.id }, h('span', { class: 'title' }, g.title || t('log.private')), button(t('stop'), () => act(g.id, () => call('POST', '/ui/stop', { app: a.id, id: g.id })), 'small'))),
    down && h('div', { class: 'does' }, h('small', {}, wrong(l.trouble), ' ', wait > 0 ? t('state.again_in', { n: wait }) : t('state.again_now')), button(t('state.again'), () => act('again ' + a.id, () => call('POST', `/ui/apps/${a.id}/again`)), 'small')),
    !down && !now.length && h('div', { class: 'does' },
      a.open && l.on && h('a', { class: 'button small', href: a.open, target: 'small-talk' }, t('demo.open')),
      h('small', {}, new Date(a.last).getFullYear() > 2000 ? t('app.last', { ago: ago(a.last), n: a.today }) : t('app.never'))))
}

// askingCard is an app that is not connected yet: its line waits for the person's answer.
const askingCard = l => h('article', { class: 'thing app none', key: 'ask ' + l.id, 'data-at': 'ask ' + l.id },
  h('div', { class: 'main' }, h('span', { class: 'face' }, [...l.app][0]?.toUpperCase()), h('span', { class: 'who' }, h('b', {}, l.app), h('small', {}, l.own ? t('demo.card') : l.kind === 'site' ? host(l.site) : t('app.local'))), light('wait', t('state.wants'))),
  h('div', { class: 'does' }, h('small', {}, t('app.wants'))))

// Sheets: everything about one AI or one app.
const sheet = f => { dialog = f; draw() }
function aiSheet(id) {
  const a = S.ai.find(x => x.id === id), [kind, words] = aiState(a)
  return h('div', { class: 'about' }, h('h2', {}, a.name), light(kind, words), plans(a), aiMore(a))
}
function appSheet(id) {
  const a = S.apps.find(x => x.id === id)
  if (!a) { setTimeout(shut); return h('div', {}) }
  return h('div', { class: 'about' }, h('h2', {}, a.name),
    a.kind === 'site' && h('p', { class: 'note' }, a.line.on ? t('app.since', { when: when(a.line.since), site: host(a.site) }) : t('state.lost')),
    h('p', { class: 'note' }, t('app.today', { n: a.today, most: number(a.rights.most) })), appMore(a))
}

// The small chat: connected with one press and a yes.
const tryDemo = async () => {
  const v = await call('POST', '/ui/demo')
  dialog = null
  if (!v.id) return window.open(v.open, 'small-talk')
  view = 'home'
  scrollTo(0, 0)
}

// wonCard is the moment after the yes. It says "connected" only when it is.
function wonCard() {
  const a = S.apps.find(x => x.id === won)
  if (!a) return null
  const on = linked(a)
  return h('section', { class: 'card won' + (on ? ' on' : ''), key: 'won' },
    h('span', { class: 'seal' }, on ? icon('check') : h('span', { class: 'spin' })),
    h('div', {}, h('h1', {}, on ? t('link.done', { app: a.name }) : t('won.wait', { app: a.name })),
      h('p', {}, a.open ? t('won.demo') : a.kind === 'site' ? t('won.site', { site: host(a.site) }) : t('won.local'))),
    h('div', { class: 'actions' }, a.open && on && h('a', { class: 'button main', href: a.open, target: 'small-talk', onclick: () => { won = null; setTimeout(draw) } }, t('demo.open')), button(t('done'), () => { won = null; draw() }, a.open ? 'quiet' : 'plain')))
}

// linkApp shows one way at a time, and says for each what comes next.
function linkApp() { adding = 'ways'; sheet(addSheet) }
function addSheet() {
  const to = way => () => { adding = way; draw() }, good = S.ai.some(ready), chat = S.apps.find(a => a.open)
  const way = (ic, title, words, onclick, more) => h('button', { class: 'way', onclick, ...more }, icon(ic), h('span', {}, h('b', {}, title), h('small', {}, words)), icon('right'))
  const back = title => h('div', { class: 'back' }, button(icon('left'), to('ways'), 'icon-button', { 'aria-label': t('back') }), h('h2', {}, title))
  const steps = (...all) => h('ol', { class: 'steps' }, all.map(x => h('li', {}, x)))
  const waiting = words => h('p', { class: 'waiting', role: 'status' }, light('look', words))
  if (adding === 'site') return h('div', { key: 'site' }, back(t('new.site')),
    steps(t('new.site_1'), t('new.site_2'), t('new.site_3')), waiting(t('new.site_wait')),
    h('details', {}, h('summary', {}, t('new.site_code_how')),
      h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const f = e.target.elements; knock(f.site.value, f.code.value) } },
        h('label', {}, h('span', {}, t('new.site_address')), h('input', { name: 'site', type: 'text', required: true, spellcheck: 'false', autocapitalize: 'off', placeholder: 'your.site' })),
        h('label', {}, h('span', {}, t('new.site_code')), h('input', { name: 'code', type: 'text', required: true, spellcheck: 'false', autocomplete: 'off', class: 'mono' })),
        h('button', { class: 'main', disabled: busy.has('knock') }, t('next')))))
  if (adding === 'local') return h('div', { key: 'local' }, back(t('new.local')), steps(t('new.local_1'), t('new.local_2'), t('new.local_3')), waiting(t('new.local_wait')))
  if (adding === 'key') return h('div', { key: 'key' }, back(t('new.key')), steps(t('new.key_1'), t('new.key_2'), t('new.key_3')),
    h('form', { class: 'two', onsubmit: e => { e.preventDefault(); newKey(e.target.elements.name.value) } },
      h('label', {}, h('span', {}, t('new.key_name')), h('input', { name: 'name', type: 'text', required: true, placeholder: t('new.key_like'), ready: el => setTimeout(() => el.focus(), 30) })),
      h('button', { class: 'main', disabled: busy.has('newkey') }, t('new.key_make'))))
  return h('div', { key: 'ways' }, h('h2', {}, t('new.title')),
    h('button', { class: 'way first', disabled: !good || busy.has('demo'), onclick: () => act('demo', tryDemo) }, busy.has('demo') ? h('span', { class: 'spin' }) : icon('chat'), h('span', {}, h('b', {}, chat ? t('demo.open') : t('demo.try')), h('small', {}, !good ? t('home.none') : chat ? t('demo.where') : t('demo.words'))), icon('right')),
    h('div', { class: 'ways' }, way('site', t('new.site'), t('new.site_how'), to('site')), way('local', t('new.local'), t('new.local_how'), to('local')), way('key', t('new.key'), t('new.key_how'), to('key'))))
}

const newKey = name => act('newkey', async () => {
  const v = await call('POST', '/ui/apps', { name })
  secret = { id: v.id, name, token: v.token }
  dialog = () => {
    const a = S.apps.find(x => x.id === secret.id), used = a && a.today > 0
    return h('div', {},
      h('h2', {}, t('key.title', { name: secret.name })),
      h('h3', {}, t('key.address')), code(`http://127.0.0.1:${S.port}/openai/v1`),
      h('h3', {}, 'Key'), code(secret.token), h('p', { class: 'note' }, t('key.once')),
      h('h3', {}, t('model')), code('default'), h('p', { class: 'note' }, t('key.default')),
      h('p', { class: 'waiting', role: 'status' }, used ? light('good', t('key.works', { name: secret.name })) : light('look', t('key.wait', { name: secret.name }))),
      h('div', { class: 'actions' }, button(t('done'), shut, used ? 'main' : 'plain')))
  }
})

// tick draws again by itself while something on the page counts: a test, the time to the next try, or a moment that passes.
let ticking = false
function tick() {
  if (ticking || !S) return
  const now = Date.now(), quick = Object.keys(began).length > 0
  const slow = [...fresh.values()].some(at => at > now) || S.apps.some(a => a.line && !a.line.on && new Date(a.line.next) > now)
  if (!quick && !slow) return
  ticking = true
  setTimeout(() => { ticking = false; draw() }, quick ? 100 : 500)
}
