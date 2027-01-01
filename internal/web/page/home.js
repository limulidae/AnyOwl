'use strict'
// The first page: the person's AIs on one side, their apps on the other, this computer between them, and a line for every connection
// there is. Nothing here is acted: a line is whole when the connection is, and something moves on it only while a question is answered.

let began = {}          // When each test was started here.
let won = null          // The app that was allowed just now, until the person has seen that it is connected.
let adding = null       // What is being added, while a sheet for it is open.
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
  const eye = x => [h('circle', { class: 'white', cx: x, cy: 15.5, r: 6 }), h('g', { class: 'eye' }, h('circle', { class: 'pupil', cx: x, cy: 15.5, r: 2.9 }), h('circle', { class: 'glint', cx: x + 1, cy: 14.4, r: 1 }))]
  return h('svg', { class: 'owl ' + mood, viewBox: '0 0 32 32', 'aria-hidden': 'true' },
    h('path', { class: 'head', d: 'M2.5 3.5C7 3.5 12.5 5 16 8.5 19.5 5 25 3.5 29.5 3.5 28.8 6.5 29 9.5 29 13v5c0 7.5-5.5 12.5-13 12.5S3 25.5 3 18v-5c0-3.5.2-6.5-.5-9.5Z' }),
    h('g', { class: 'open' }, eye(10), eye(22)),
    h('path', { class: 'shut', d: 'M6.5 16c1.8 1.9 5.2 1.9 7 0M18.5 16c1.8 1.9 5.2 1.9 7 0' }),
    h('path', { class: 'glad', d: 'M6.5 17c1.8-3 5.2-3 7 0M18.5 17c1.8-3 5.2-3 7 0' }),
    h('path', { class: 'beak', d: 'M13.8 19.5h4.4L16 24Z' }))
}

// needed is what waits for the person: an AI that should answer and cannot, or an app that lost its connection. One that they have beside
// the AI that answers, and that no app was given to, is not worth a headline.
function needed(mine, good) {
  const given = S.apps.find(x => x.ai && !x.paused && S.ai.some(a => a.id === x.ai && a.looked && !doing(a) && (a.off || !a.state.found)))
  if (given) {
    const a = S.ai.find(a => a.id === given.ai)
    return [t(a.off ? 'need.off' : a.way === 'local' ? 'need.open' : 'need.gone', { name: a.name }), t('home.app_waits', { app: given.name })]
  }
  const first = good[0], full = first && (S.apps.length > 0 || good.every(usedUp)) && usedUp(first)
  if (full) {
    const next = S.settings.moveOn && good.find(a => a !== first && !usedUp(a))
    return [t('need.limit', { name: first.name }), next ? t('home.others', { ai: next.name }) : t('ai.used_up_until', { when: when(full.resets) })]
  }
  for (const a of mine) {
    const broken = a.state.trouble && a.state.trouble.code === 'ai_failed' // It worked here before, or it would not be shown.
    if (!broken && good.length && S.ai.indexOf(a) > S.ai.indexOf(good[0]) && !S.apps.some(x => x.ai === a.id)) continue
    if (ready(a) || a.off || doing(a) || !a.looked || !a.state.found || a.state.slow) continue
    const code = a.state.trouble && a.state.trouble.code, stuck = a.setup && a.setup.code === 'same'
    const what = stuck || code === 'ai_too_new' ? 'wait' : code === 'ai_too_old' ? 'update' : code === 'not_signed_in' && a.way === 'key' ? 'key' : code ? 'look' : a.way === 'local' ? 'model' : 'signin'
    return [t('need.' + what, { name: a.name }), good.length ? t('home.others', { ai: good[0].name }) : t(S.apps.length ? 'home.not_now' : 'home.almost_how')]
  }
  const lost = S.apps.find(a => a.kind === 'site' && !a.paused && a.line && !a.line.on && a.line.trouble)
  if (lost) return lost.line.trouble === 'site_cut' ? [t('home.cut', { app: lost.name }), t('home.cut_how')] : [t('home.lost', { app: lost.name }), t('home.lost_how')]
  return null
}

const appName = id => (S.apps.find(a => a.id === id) || {}).name || ''

// headline is the one sentence that matters now, and one more on it.
function headline(mine, good, news, asked, looking) {
  const n = S.apps.reduce((all, a) => all + a.today, 0), today = n ? many('home.today', n) : t('home.today_none'), then = S.apps.length ? today : t('home.no_apps')
  if (away) return [t('home.away')]
  if (S.settings.paused) return [t('home.paused'), t('home.paused_how')]
  if (news) return [t(S.apps.includes(news) ? 'link.done' : 'home.found', { app: news.name, name: news.name }), then]
  const need = needed(mine, good)
  if (need) return need
  if (S.going.length > 1) return [t('home.asked_many', { n: S.going.length }), [...new Set(S.going.map(g => appName(g.app)))].join(' · ')]
  if (asked) return [t(asked.writing ? 'home.answers' : 'home.asked', { ai: asked.ai ? nameOf(asked.ai) : 'AnyOwl', app: appName(asked.app) }), asked.title || t('log.private')]
  if (!good.length) return looking ? [t('home.looking'), t('home.looking_how')] : mine.length ? [t('home.almost'), t('home.almost_how')] : [t('home.none'), t('home.none_how')]
  if (mine.some(a => !ready(a) && !a.off)) return [t('home.found', { name: good[0].name }), then]
  return [S.apps.length ? t('home.good') : many('home.ready', good.filter(a => !usedUp(a)).length), then]
}

function home() {
  const mine = S.ai.filter(yours), searched = S.ai.filter(a => a.looking && !yours(a) && a.way !== 'key')
  const good = mine.filter(ready), asked = S.going[0], trying = Object.keys(began), asleep = away || S.settings.paused
  const looking = S.ai.some(a => a.way !== 'key' && (a.looking || !a.looked))
  const news = S.apps.find(a => isFresh('app ' + a.id)) || S.ai.find(a => isFresh('ai ' + a.id))
  const mood = asleep ? 'asleep' : news ? 'happy' : asked || trying.length || mine.some(doing) ? 'busy' : looking ? 'looks' : 'awake'
  const goes = goingNow(), all = goes.length && goes.every(g => g.writing) ? ' gets' : goes.length && goes.every(g => !g.writing) ? ' sends' : ''
  const [head, lead] = headline(mine, good, news, asked, looking)
  return h('div', { class: 'home' },
    won && S.apps.some(a => a.id === won) ? wonCard() : !away && (S.renewed || S.renew && S.renew.code) ? null : h('div', { class: 'say', role: 'status', key: 'say' }, h('h1', {}, head), away ? wake() : lead && h('p', { class: 'lead' + (asked ? ' one' : '') }, lead)),
    !away && !S.renewed && S.renew && !S.renew.code && newerCard(true),
    !mine.length && !searched.length && !S.apps.length && !S.installed.length && !S.samples.length && !asleep ? h('section', { class: 'hub start', key: 'start' },
      h('div', { class: 'nest ' + mood }, owl(mood)), looking ? null : addWays())
    : h('section', { class: 'hub' + (asleep ? ' asleep' : '') + (goes.length || flows.size ? ' talks' : ''), key: 'hub', inert: away },
      h('svg', { class: 'wires', 'aria-hidden': 'true' }, [...mine, ...searched].map(aiWire), S.apps.map(appWire)),
      h('canvas', { class: 'drops', 'aria-hidden': 'true', key: 'drops' }),
      h('div', { class: 'side ais' }, h('h2', {}, t('home.ais')),
        mine.map(aiCard),
        searched.length > 0 && h('div', { class: 'seek', key: 'seek' }, searched.map(a => h('span', { class: 'chip', key: a.id, 'data-at': 'ai ' + a.id }, h('span', { class: 'spin' }), a.name))),
        good.length > 1 && h('label', { class: 'first', key: 'first' }, h('span', {}, t('home.first')), pick(good[0].id, good.map(a => [a.id, a.name]), id => act('order', () => call('PATCH', '/ui/settings', { order: [id, ...S.ai.map(a => a.id).filter(x => x !== id)] })), t('home.first'))),
        h('button', { class: 'quiet small add', key: 'add', onclick: addAI }, icon('plus'), t('add.title'))),
      h('div', { class: 'middle', 'data-at': 'owl' }, h('div', { class: 'nest ' + mood }, owl(mood + all)), h('b', {}, 'AnyOwl'), h('small', {}, t('home.here'))),
      h('div', { class: 'side apps' }, (good.length > 0 || S.apps.length > 0 || S.installed.length > 0 || S.samples.length > 0) && h('h2', {}, t('home.your_apps')),
        S.apps.map(appCard), alone_().map(installedCard), S.samples.map(sampleCard),
        !S.apps.length && !S.installed.length && !S.samples.length && good.length > 0 && h('div', { class: 'slot', key: 'slot' }, h('p', {}, t('new.words')), button([icon('plus'), t('new.title')], addApp, 'main')),
        S.apps.length + S.installed.length + S.samples.length > 0 && h('button', { class: 'quiet small add', key: 'add', onclick: addApp }, icon('plus'), t('new.title')))),
    h('p', { class: 'foot promise' }, icon('shield'), t('home.promise')))
}

// searchCard asks once about the apps from before: they were allowed when most AIs could not search here.
const searchCard = () => {
  const apps = S.settings.webSeen || away || S.renew || S.renewed || won || !S.ai.some(a => a.searches) ? [] : S.apps.filter(a => !a.rights.web)
  const say_ = yes => () => call('POST', '/ui/search', { yes })
  return apps.length ? h('section', { class: 'newer line', key: 'search' }, h('span', { class: 'spark' }, icon('site')),
    h('div', { class: 'who' }, h('b', {}, t('search.card')), h('p', {}, t('search.card_words', { apps: list(apps.map(a => a.name)) }))),
    pressing('search', t('link.allow'), say_(true), 'main'), pressing('search', t('newer.later'), say_(false), 'quiet')) : null
}

// wake is for when AnyOwl itself has stopped: the page cannot start it, but the computer can.
const wake = () => h('div', { class: 'wake' }, h('a', { class: 'button', href: 'anyowl://open' }, t('home.wake')),
  h('details', {}, h('summary', {}, t('home.wake_how')), code('anyowl')))

const many = (key, n) => t(n === 1 && text(key + '_one') ? key + '_one' : key, { n })

// Lines. Where they run is measured after the page is written. One on which nothing goes is grey; what goes over one is in flow.js.
const wire = (id, kind) => h('g', { key: id, class: 'wire ' + kind, 'data-wire': id }, h('path', { class: 'base', pathLength: 1 }), h('path', { class: 'dots' }))
function aiWire(a) {
  const id = 'ai ' + a.id, kind = a.looking ? 'look' : !ready(a) ? 'none' : began[a.id] || S.going.some(g => g.ai === a.id) || arriving('ai', a.id) ? 'on used' : 'on'
  return wire(id, kind + (isFresh(id) ? ' fresh' : ''))
}
function appWire(a) {
  const id = 'app ' + a.id, kind = a.paused ? 'none' : !linked(a) ? 'down' : a.open === 'closed' ? 'rest' : S.going.some(g => g.app === a.id && g.ai) || arriving('app', a.id) ? 'on used' : 'on'
  return wire(id, kind + (isFresh(id) ? ' fresh' : ''))
}

function place() {
  const hub = document.querySelector('.hub:not(.start)'), middle = hub && hub.querySelector('.nest')
  if (!hub) return flow()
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
      const x = r.left - all.left, rail = 18, down = Math.sign(oy - y) || 1, ox = o.left - all.left + 8
      d = `M${x} ${y} H${rail + 9} Q${rail} ${y} ${rail} ${y + 9 * down} V${oy - 9 * down} Q${rail} ${oy} ${rail + 9} ${oy} H${ox}`
    } else {
      const x = (app ? r.left : r.right) - all.left, ox = (app ? o.right - 6 : o.left + 6) - all.left, mid = (x + ox) / 2
      d = `M${x} ${y} C${mid} ${y} ${mid} ${oy} ${ox} ${oy}`
    }
    for (const p of g.children) if (p.getAttribute('d') !== d) p.setAttribute('d', d)
  }
  flow()
}
addEventListener('resize', place)

// light is how something is, in one glance and in one word.
const light = (kind, words) => h('span', { class: 'light ' + kind }, h('i', { 'aria-hidden': 'true' }), words)

function appState(a) {
  const l = a.line || {}
  if (away) return ['off', t('state.stopped')]
  if (a.paused || S.settings.paused) return ['off', t('state.paused')]
  const run = S.going.filter(g => g.app === a.id)
  if (run.length) return ['busy', t(run.every(g => g.writing) ? 'state.answered' : 'state.asking')]
  if (a.kind === 'phone') return phoneState(a)
  // Of a program here AnyOwl says that it is open or closed only where it can see that.
  if (a.kind !== 'site') return a.open === 'open' ? ['good', t('state.open')] : a.open ? ['off', t('state.closed')] : ['can', t('state.allowed')]
  if (l.on) return ['good', t('state.connected')]
  return l.trouble === 'site_cut' ? ['bad', t('state.cut')] : ['wait', t('state.connecting')]
}
const whereOf = a => a.kind === 'phone' ? onPhone(a) : a.kind !== 'site' ? t('app.local') : [host(a.site), h('span', { class: 'account' }, a.account)]

function appCard(a, i) {
  const id = 'app ' + a.id, now = S.going.filter(g => g.app === a.id), l = a.line || {}
  const down = a.kind === 'site' && !l.on && l.trouble && !a.paused && !S.settings.paused, cut = l.trouble === 'site_cut'
  // Where there is little room, those of which there is nothing to say get one line each.
  const has = installedOf(a), still = i > 2 && linked(a) && !a.paused && !now.length && !isFresh(id) && !has
  return h('article', { class: 'thing app' + (still ? ' still' : '') + (isFresh(id) ? ' fresh' : '') + (linked(a) && !a.paused && a.open !== 'closed' ? '' : ' none') + (now.length || arriving('app', a.id) ? ' talk ' + shadeOf(a) : ''), key: a.id, 'data-at': id },
    h('button', { class: 'open', onclick: () => sheet(() => appSheet(a.id)) },
      face(a.name),
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, a.sample ? t('sample.tag') : whereOf(a))),
      light(...appState(a))),
    now.map(g => h('div', { class: 'asking', key: g.id }, h('span', { class: 'title' }, g.ai && h('b', {}, nameOf(g.ai) + ' '), g.title || t('log.private')), button(t('stop'), () => act(g.id, () => call('POST', '/ui/stop', { app: a.id, id: g.id })), 'small'))),
    down && h('div', { class: 'next' }, h('p', {}, cut ? t('app.cut') : wrong(l.trouble)), h('div', {}, cut ? button(t('remove'), () => removeApp(a), 'small') : button(t('state.again'), () => act('again ' + a.id, () => call('POST', `/ui/apps/${a.id}/again`)), 'small'))),
    phoneNext(a),
    a.paused && h('div', { class: 'next' }, h('div', {}, button(t('go_on'), () => pauseApp(a), 'main small'), has && opens(has))),
    !down && !a.paused && !now.length && h('div', { class: 'does' },
      h('small', {}, new Date(a.last).getFullYear() > 2000 ? t('app.last', { ago: ago(a.last) }) : t('app.never')), has ? opens(has) : a.kind === 'site' && toSite(a)))
}

// toSite opens the website that an app is.
const toSite = a => h('a', { class: 'button small plain', href: a.site.replace(/^ws/, 'http').replace(/^(\w+:\/\/[^/]+).*/, '$1/'), target: '_blank', rel: 'noreferrer' }, t('install.open'))

const pauseApp = a => act('pause ' + a.id, () => call('PATCH', '/ui/apps/' + a.id, { paused: !a.paused }))
const removeApp = a => ask(() => ({ title: t('app.remove_title', { name: a.name }), words: t('app.remove_words'), yes: t('remove'), kind: 'danger', act: () => call('DELETE', '/ui/apps/' + a.id) }))

const sheet = f => { dialog = f; draw() }

// appRights are an app's rights as they are being changed.
const appRights = a => rightsOf(a.id, { ...a.rights, folders: a.rights.folders || [], share: a.rights.share || 0, tokens: a.rights.tokens || 0, ai: a.ai || '', model: a.model || '' })

// appSheet is everything about one app: what it may do, and how to take that back.
function appSheet(id) {
  const a = S.apps.find(x => x.id === id)
  if (!a) { setTimeout(shut); return h('div', {}) }
  const r = appRights(a), has = installedOf(a)
  if (r.changed && !r.timer) r.timer = setTimeout(keepRights, 800, id, r)
  return h('div', { class: 'about' }, h('h2', {}, a.name), h('p', { class: 'from' }, light(...appState(a)), h('span', {}, whereOf(a))),
    h('div', { class: 'does' }, has ? opens(has, 'main small') : a.kind === 'site' ? toSite(a) : h('small', {}, t('app.elsewhere'))),
    a.sample && h('p', { class: 'note' }, t('sample.words')),
    h('h3', {}, t('gives.title')),
    allowed(id, r, a.kind),
    has && installedRow(has),
    a.kind === 'phone' && a.came && h('p', { class: 'note' }, t('phone.came', { ago: ago(a.came) })),
    h('p', { class: 'note' }, t('app.today', { n: a.today }), ' ', button(t('usage.see'), async () => { view = 'usage'; chosenDay = ''; await loadUsage(); sheet(() => useSheet(a.id)) }, 'link')),
    h('div', { class: 'actions' }, button(a.paused ? t('go_on') : t('pause'), () => pauseApp(a), a.paused ? 'main' : 'plain'), has ? uninstall(has) : button(t('remove'), () => removeApp(a), 'danger')))
}

// keepRights saves what was changed, as soon as it was: what the page shows is what holds.
async function keepRights(id, r) {
  clearTimeout(r.timer)
  r.timer = null
  r.changed = false
  try {
    await call('PATCH', '/ui/apps/' + id, { ai: r.ai, model: r.model, rights: plain(r) })
    if (!r.changed) say(t('saved'))
  } catch (e) {
    draft.delete(id)
    say(wrong(e.code), true)
  }
}

// wonCard is the moment after the yes. It says "connected" only when it is.
function wonCard() {
  const a = S.apps.find(x => x.id === won)
  if (!a) return null
  const on = linked(a)
  return h('section', { class: 'card won' + (on ? ' on' : ''), key: 'won' },
    h('span', { class: 'seal' }, on ? icon('check') : h('span', { class: 'spin' })),
    h('div', {}, h('h1', {}, on ? t('link.done', { app: a.name }) : t('won.wait', { app: a.name })),
      h('p', {}, a.kind === 'site' ? t('won.site', { site: host(a.site) }) : t(a.kind === 'phone' ? 'won.phone' : 'won.local')),
      h('p', { class: 'note' }, answers({ ...a.rights, ai: a.ai, model: a.model }))),
    h('div', { class: 'actions' }, button(t('done'), () => { won = null; draw() }, 'main')))
}

// addApp waits for an app to ask. The other ways are for what cannot.
function addApp() { adding = 'app'; sheet(addAppSheet) }
function addAppSheet() {
  if (adding === 'program-key') return h('div', { key: 'key' }, back(t('new.key'), 'app', addAppSheet), h('p', {}, t('new.key_words')),
    h('form', { class: 'two', onsubmit: e => { e.preventDefault(); newKey(e.target.elements.name.value) } },
      h('label', {}, h('span', {}, t('new.key_name')), h('input', { name: 'name', type: 'text', required: true, placeholder: t('new.key_like'), ready: el => setTimeout(() => el.focus(), 30) })),
      h('button', { class: 'main', disabled: busy.has('newkey') }, t('new.key_make'))))
  return h('div', { key: 'app' }, h('h2', {}, t('new.title')),
    h('p', {}, t('new.words')),
    h('p', { class: 'waiting', role: 'status' }, light('look', t('new.wait'))),
    h('div', { class: 'ways' }, S.phone.can && way('phone', t('phone.title'), t('phone.sub'), addPhone), way('down', t('install.title'), t('install.how'), installApp)),
    h('details', {}, h('summary', {}, t('new.others')),
      h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const f = e.target.elements; knock(f.site.value, f.code.value) } },
        h('label', {}, h('span', {}, t('new.site_address')), h('input', { name: 'site', type: 'text', required: true, spellcheck: 'false', autocapitalize: 'off', placeholder: 'your.site' })),
        h('label', {}, h('span', {}, t('new.site_code')), h('input', { name: 'code', type: 'text', required: true, spellcheck: 'false', autocomplete: 'off', class: 'mono' })),
        h('button', { disabled: busy.has('knock') }, t('next'))),
      h('div', { class: 'ways' }, way('key', t('new.key'), t('new.key_how'), () => { adding = 'program-key'; draw() }))))
}

const newKey = name => act('newkey', async () => {
  const v = await call('POST', '/ui/apps', { name })
  secret = { id: v.id, name, token: v.token }
  dialog = () => {
    const a = S.apps.find(x => x.id === secret.id), used = a && a.today > 0
    return h('div', {},
      h('h2', {}, t('key.title', { name: secret.name })),
      h('h3', {}, t('key.address')), code(`http://127.0.0.1:${S.port}/openai/v1`),
      h('h3', {}, t('key')), code(secret.token), h('p', { class: 'note' }, t('key.once')),
      h('h3', {}, t('model')), code('default'),
      h('p', { class: 'waiting', role: 'status' }, used ? light('good', t('key.works', { name: secret.name })) : light('look', t('key.wait', { name: secret.name }))),
      h('div', { class: 'actions' }, button(t('done'), shut, used ? 'main' : 'plain')))
  }
})

// tick draws again by itself while something on the page counts: a test, the time to the next try, or a moment that passes. What passed
// while the page was drawn may still show, so it counts from when the drawing began.
let ticking = false
function tick(from = Date.now()) {
  if (ticking || !S) return
  const quick = Object.keys(began).length > 0
  const slow = [...fresh.values()].some(at => at > from)
  if (!quick && !slow) return
  ticking = true
  setTimeout(() => { ticking = false; draw() }, quick ? 100 : 500)
}
