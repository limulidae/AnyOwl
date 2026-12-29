'use strict'
// What each app took. Questions are the same everywhere, so they may be added up. Tokens may not: every AI cuts a text its own way, so
// they stand beside the AI that counted them, and are compared within it alone. Every number says itself what it is.

let counted = null    // What AnyOwl counted: by day, app, AI and model.
let span = 7       // How many days are shown.
let through = ''   // The AI the person looks at; empty for all of them.
let chosenDay = '' // The day whose numbers stand over the bars of one app.

async function loadUsage() {
  try { counted = await call('GET', '/ui/usage') } catch { return }
  draw()
}

// Days are names of days here, never moments: a day has 23 hours sometimes.
const noon = day => new Date(day + 'T12:00:00Z')
const dayBefore = (day, n) => new Date(noon(day) - n * 864e5).toISOString().slice(0, 10)
const lastDays = (n, until = counted.day) => Array.from({ length: n }, (_, i) => dayBefore(until, n - 1 - i))
const dayName = (day, how = { month: 'short', day: 'numeric' }) => new Intl.DateTimeFormat(lang, { ...how, timeZone: 'UTC' }).format(noon(day))

// newTokens is what an AI read for the first time, and what it wrote. What it takes from its cache is read again with every question of a
// conversation and weighs far less: added in, it would make a long talk look many times its size.
const newTokens = x => (x.in || 0) - (x.cached || 0) + (x.out || 0)
const none = () => ({ count: 0, tokens: 0, again: 0, untold: 0 })
const add = (all, x) => { all.count += x.count; all.tokens += newTokens(x); all.again += x.cached || 0; all.untold += x.untold || 0; return all }
const sum = list => list.reduce(add, none())
function groups(list, by) {
  const all = new Map()
  for (const x of list) { const k = by(x); all.set(k, [...all.get(k) || [], x]) }
  return all
}
const within = (n, until = counted.day) => { const from = dayBefore(until, n - 1); return counted.took.filter(x => x.day >= from && x.day <= until) }
// speaks tells whether tokens can be compared: an AI that says nothing of most of its answers cannot be measured by them.
const speaks_ = x => x.tokens > 0 && x.untold * 2 <= x.count

// amount is a number of tokens that can be taken in at a glance.
const amount = n => n < 10000 ? number(n) : new Intl.NumberFormat(lang, { notation: 'compact', maximumSignificantDigits: 3, useGrouping: 'always' }).format(n).replace(/(\d)(?=\p{Script=Han})/u, '$1 ')
const tokensOf = x => speaks_(x) ? t('usage.tokens', { n: amount(x.tokens) }) : t('usage.untold')
const questionsOf = n => many('usage.questions', n)
const share = (n, of) => { const p = of ? 100 * n / of : 0; return p > 0 && p < 1 ? '<1%' : Math.round(p) + '%' }

function whoIs(id) {
  const a = S.apps.find(x => x.id === id), was = counted.by[id] || {}
  // The small chat is called what this page calls it, also when it is gone.
  return { app: a, name: a ? a.name : was.own ? t('demo.name') : was.name || '' }
}

// nearLimit says how far an app is with what it may take today, once that is worth knowing.
function nearLimit(a) {
  if (!a || a.paused) return null
  const part = Math.max(a.today / a.rights.most, a.rights.tokens ? a.tokensToday / a.rights.tokens : 0)
  return part >= 1 ? h('span', { class: 'mark-bad' }, t('usage.full')) : part >= .8 ? h('span', { class: 'mark-wait' }, t('usage.near', { n: Math.floor(part * 100) })) : null
}

const spanName = n => t(n === 1 ? 'usage.today' : 'usage.days', { n })
const spans = () => h('div', { class: 'spans', role: 'group', 'aria-label': t('usage.span') }, [1, 7, 30].map(n => h('button', { type: 'button', class: span === n ? 'here' : '', 'aria-pressed': String(span === n), onclick: () => { span = n; draw() } }, spanName(n))))

function usagePage() {
  if (!counted) return null
  const now = within(span), ais = [...groups(now, x => x.ai)].map(([id, list]) => ({ id, ...sum(list) })).sort((a, b) => b.count - a.count)
  if (!ais.some(a => a.id === through)) through = ''
  const only = through || (ais.length === 1 ? ais[0].id : ''), of = only ? now.filter(x => x.ai === only) : now, all = sum(of)
  const apps = [...groups(of, x => x.app)].map(([id, list]) => ({ id, list, ...sum(list) }))
  // Tokens only where they can be compared: with one AI, that speaks of them for every app.
  const byTokens = !!only && apps.length > 0 && apps.every(speaks_), size = x => byTokens ? x.tokens : x.count
  apps.sort((a, b) => size(b) - size(a) || b.count - a.count)
  const [first, second] = apps
  const head = !first ? t(span === 1 ? 'usage.none_today' : 'usage.none', { n: span })
    : !second ? t('usage.only', { app: whoIs(first.id).name })
    : size(first) === size(second) ? t('usage.even') : t(!byTokens ? 'usage.most' : through ? 'usage.most_of' : 'usage.most_tokens', { app: whoIs(first.id).name, ai: nameOf(only) })
  return h('div', { class: 'usage' },
    h('div', { class: 'top' }, h('h1', {}, head), spans()),
    !first ? h('section', { class: 'card empty' }, t('usage.empty')) : [
      tiles(ais, now),
      (byTokens || ais.some(speaks_)) && h('p', { class: 'note explain' }, t('usage.token'), ais.length > 1 && gap() + t('usage.token_apart')),
      h('ul', { class: 'rows takes', 'aria-label': t('usage') }, apps.map(x => takeRow(x, only, byTokens, size(x), size(first), size(all)))),
      S.ai.some(a => a.way === 'subscription' && ais.some(x => x.id === a.id)) && h('p', { class: 'note explain' }, t('usage.not_plan')) ],
    counted.took.length > 0 && h('p', { class: 'foot' }, button(t('usage.clear'), () => ask(() => ({ title: t('usage.clear_title'), words: t('usage.clear_words'), yes: t('usage.clear'), kind: 'danger', act: async () => { await call('DELETE', '/ui/usage'); await loadUsage() } })), 'link soft')))
}

// tiles are the numbers over the list: the questions of all, and the tokens of each AI for itself. With more than one AI they choose.
function tiles(ais, now) {
  const all = sum(now), before = sum(within(span, dayBefore(counted.day, span)))
  const whole = counted.since <= dayBefore(counted.day, 2 * span - 1)
  const then = whole ? t(span === 1 ? 'usage.yesterday' : 'usage.before', { n: span, count: before.count }) : counted.since > dayBefore(counted.day, span - 1) ? t('usage.since', { day: dayName(counted.since) }) : ''
  const tile = (id, name, big, small) => {
    const kids = [h('small', {}, name), h('strong', {}, big), h('small', {}, small || '\u00a0')]
    return ais.length < 2 ? h('div', { class: 'tile' }, kids) : h('button', { type: 'button', class: 'tile' + (through === id ? ' here' : ''), 'aria-pressed': String(through === id), onclick: () => { through = id; draw() } }, kids)
  }
  return h('div', { class: 'tiles' },
    tile('', ais.length < 2 ? t('usage.all_apps') : t('usage.all'), parts(all.count === 1 ? 'usage.questions_one' : 'usage.questions', { n: h('b', {}, number(all.count)) }), then),
    ais.map(a => tile(a.id, nameOf(a.id), speaks_(a) ? parts('usage.tokens', { n: h('b', {}, amount(a.tokens)) }) : h('span', { class: 'untold' }, t('usage.untold')), ais.length < 2 ? '' : questionsOf(a.count))))
}

function takeRow(x, only, byTokens, size, most, all) {
  const { app, name } = whoIs(x.id)
  const each = [...groups(x.list, y => y.ai)].map(([id, list]) => [id, sum(list)]).sort(([, a], [, b]) => b.count - a.count)
  return h('li', { class: 'row', key: x.id }, h('button', { class: 'head take', onclick: () => { chosenDay = ''; sheet(() => useSheet(x.id)) } },
    h('span', { class: 'face' }, [...name][0]?.toUpperCase()),
    h('span', { class: 'what' },
      h('span', { class: 'line' }, h('b', {}, name), !app && h('small', {}, t('usage.gone')), nearLimit(app), h('strong', {}, byTokens ? tokensOf(x) : questionsOf(x.count))),
      h('span', { class: 'bar', fill: (100 * size / most).toFixed(1) + '%', 'aria-hidden': 'true' }),
      h('span', { class: 'line' },
        h('small', {}, byTokens ? questionsOf(x.count) : each.map(([id, y]) => h('span', { class: 'whole-word' }, only ? tokensOf(y) : speaks_(y) ? `${nameOf(id)} ${tokensOf(y)}` : t('usage.ai_untold', { ai: nameOf(id) })))),
        h('small', { class: 'part' }, t(byTokens ? 'usage.part_tokens' : 'usage.part', { part: share(size, all), ai: nameOf(only) })))),
    icon('right')))
}

// useSheet is one app: day by day, which AI answered, and where it stops.
function useSheet(id) {
  const { app: a, name } = whoIs(id), days = lastDays(Math.max(span, 7)), mine = within(days.length).filter(x => x.app === id)
  const list = within(span).filter(x => x.app === id), all = sum(list), ais = new Set(mine.map(x => x.ai))
  const tokens = ais.size === 1 && speaks_(sum(mine)), size = x => tokens ? x.tokens : x.count
  const bars = days.map(day => ({ day, ...sum(mine.filter(x => x.day === day)) })), most = Math.max(1, ...bars.map(size))
  const at = bars.find(b => b.day === chosenDay) || !a && bars.findLast(b => b.count) || bars.at(-1)
  const models = [...groups(list, x => x.ai + ' ' + (x.called || ''))].map(([key, l]) => ({ key, ai: l[0].ai, called: l[0].called, ...sum(l) })).sort((x, y) => y.count - x.count)
  return h('div', { class: 'about use', key: 'use ' + id }, h('h2', {}, name),
    h('p', { class: 'from' }, a ? [light(...appState(a)), h('span', {}, whereOf(a))] : t('usage.gone_words')),
    h('div', { class: 'day' }, h('b', {}, at.day === counted.day ? t('usage.today') : dayName(at.day, { month: 'long', day: 'numeric', weekday: 'short' })),
      h('span', {}, at.count ? [questionsOf(at.count), ais.size === 1 && tokensOf(at)].filter(Boolean).join(' · ') : t('usage.no_questions'))),
    h('div', { class: 'days' + (days.length > 7 ? ' many' : ''), role: 'group', 'aria-label': t('usage.by_day') }, bars.map(b => h('button', {
      type: 'button', key: b.day, class: b.day === at.day ? 'here' : '', fill: (100 * size(b) / most).toFixed(1) + '%', 'aria-pressed': String(b.day === at.day),
      'aria-label': `${dayName(b.day)}: ${questionsOf(b.count)}`, onclick: () => { chosenDay = b.day; draw() }, onmouseenter: () => { chosenDay = b.day; draw() } },
      h('i', { class: size(b) ? '' : 'zero' }), h('small', {}, dayLabel(b.day, days))))),
    models.length > 0 && [h('h3', {}, t('usage.who', { span: spanName(span) })),
      h('ul', { class: 'models' }, models.map(m => h('li', { key: m.key }, h('span', { class: 'who' }, h('b', {}, nameOf(m.ai)), m.called && h('small', {}, m.called)), h('span', { class: 'figures' }, h('b', {}, questionsOf(m.count)), h('small', {}, tokensOf(m))))))],
    models.some((m, i) => models.some((n, j) => j < i && n.ai === m.ai)) && h('p', { class: 'note' }, t('usage.bigger')),
    all.again > 0 && h('p', { class: 'note' }, t('usage.again', { n: amount(all.again) })),
    all.untold > 0 && all.untold < all.count && h('p', { class: 'note' }, many('usage.some_untold', all.untold)),
    a && [h('h3', {}, t('usage.limits')), limits(a),
      h('div', { class: 'actions' }, button(a.paused ? t('go_on') : t('pause'), () => pauseApp(a), a.paused ? 'main' : 'plain'), button(t('gives.title'), () => sheet(() => appSheet(id)), 'quiet'))])
}

// Under a week of bars stands every day; under a month, one in seven, counted back from today.
const dayLabel = (day, days) => days.length <= 7 ? dayName(day, { weekday: 'short' }) : (days.length - 1 - days.indexOf(day)) % 7 === 0 ? dayName(day, { month: 'numeric', day: 'numeric' }) : ''

// limits is where an app stops, beside how far it is today. What is changed holds at once.
function limits(a) {
  const r = appRights(a), tells = (r.ai ? S.ai.filter(x => x.id === r.ai) : S.ai.filter(ready)).some(x => x.tells.plan)
  if (r.changed && !r.timer) r.timer = setTimeout(keepRights, 800, a.id, r)
  const row = (words, k, now, of, more) => h('label', { class: 'limit' }, h('span', {}, words), typed(r, k, more), h('small', {}, now), of > 0 && h('span', { class: 'bar' + (of >= 1 ? ' full' : ''), fill: Math.min(100, 100 * of).toFixed(1) + '%', 'aria-hidden': 'true' }))
  return h('div', { class: 'limits' },
    row(t('limit.questions'), 'most', t('app.today', { n: a.today }), a.today / a.rights.most, { min: 1, max: 100000 }),
    row(t('limit.tokens'), 'tokens', a.tokensToday > 0 ? t('usage.today_tokens', { n: amount(a.tokensToday) }) : '', a.rights.tokens ? a.tokensToday / a.rights.tokens : 0, { min: 0, step: 10000, placeholder: t('limit.none') }),
    (tells || r.share > 0) && h('label', { class: 'whole' }, h('span', {}, t('limit.share')), shareOf(r)))
}
