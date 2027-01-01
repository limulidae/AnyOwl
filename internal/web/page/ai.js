'use strict'
// The person's AIs: how each one is, the one button that gets it further, and adding another.

const nameOf = id => (S.ai.find(a => a.id === id) || { name: id }).name
const ready = a => a.ready
const doing = a => a.setup && !a.setup.over
// Theirs is what they have, and what is being set up for them.
const yours = a => a.way === 'key' ? a.hasKey : a.state.found || !!a.setup

// uses says what pays for the answers. Where the program does not tell the plan's name, nothing stands there; where the
// plan is called something other than the AI, that name stands.
const uses = a => a.way === 'subscription' ? a.account.plan ? t('uses.plan_named', { plan: a.account.plan }) : a.plan && a.plan !== a.name ? t('uses.plan_named', { plan: a.plan }) : a.plan ? '' : t('uses.own', { name: a.name }) : t('uses.' + a.way)

const limitOf = p => p.name && text('plan.name.' + p.name) || p.name || p.model || ''
const planOf = p => [limitOf(p), kindOf(p.kind)].filter(Boolean).join(' · ')
function kindOf(k) {
  const [n, unit] = String(k).split(' ')
  return text('plan.' + k) || Number(n) && text('plan.' + unit) && t('plan.' + unit, { n }) || String(k).replaceAll('_', ' ')
}

// amountOf is money in its currency, or what a company counts in its place.
function amountOf(n, unit) {
  if (/^[A-Z]{3}$/.test(unit || '')) try {
    const as = x => new Intl.NumberFormat(lang, { style: 'currency', currency: unit, currencyDisplay: 'narrowSymbol' }).format(x)
    return n > 0 && n < .005 ? '<' + as(.01) : as(n)
  } catch {}
  const said = new Intl.NumberFormat(lang, { maximumFractionDigits: 2 }).format(n)
  return unit ? text('unit.' + unit) ? t('unit.' + unit, { n: said }) : said + ' ' + unit : said
}

// partOf is a part of a whole, with the unit said once.
const partOf = (n, whole, unit) => t('plan.part', { n: /^[A-Z]{3}$/.test(unit || '') ? amountOf(n, unit) : amountOf(n), of: amountOf(whole, unit) })

// purse is what an AI says of balances and of what was spent, a line for each. What is left comes first.
const purse = a => [...a.money].sort((x, y) => (y.kind === 'balance') - (x.kind === 'balance')).map(m => {
  const several = m.kind === 'balance' && balances(a).length > 1
  if (m.kind === 'balance' && !balances(a).includes(m)) return null
  const n = m.kind === 'tokens' ? amount(m.amount) : amountOf(m.amount, m.in), key = 'money.' + m.kind + (m.last ? '_' + m.last.replace(' ', '_') : '')
  return h('div', { key: key + (m.in || '') }, h('dt', {}, several ? t('money.balance_in', { unit: m.in }) : t(text(key) ? key : 'money.' + m.kind)), h('dd', {}, m.whole ? partOf(m.amount, m.whole, m.in) : n, new Date(m.resets) > new Date() && h('small', {}, ' · ' + t('plan.anew', { when: when(m.resets) }))))
})
// balances are those with something in them, and an empty one only where there is no other.
const balances = a => { const all = a.money.filter(m => m.kind === 'balance'), some = all.filter(m => m.amount !== 0); return some.length ? some : all.slice(0, 1) }
const balance = a => balances(a)[0]

// planSheet is what the company's own page on the plan or the key shows, as far as the AI tells it. What it does not tell is said, with
// the way to that page.
function planSheet(a) {
  if (!a.state.signedIn || !a.looked) return null
  const paid = a.way !== 'local' || a.account.who, all = ready(a) && a.plans.length + a.money.length > 0, name = a.way === 'subscription' || a.place ? a.name : a.company || a.name
  const none = a.way !== 'local' && !all && ready(a)
  const words = none ? t(!a.mute && !a.silent ? 'plan.asking' : a.mute ? a.way === 'key' ? a.manage ? 'plan.mute_key' : 'plan.mute_own' : 'plan.mute' : a.way === 'key' ? 'plan.silent_key' : 'plan.silent', { name, program: a.program || a.name })
    : a.way === 'subscription' && all && a.together ? t('plan.together') : ''
  return h('section', { class: 'plan', key: 'plan' },
    (a.account.who || a.account.of) && h('p', { class: 'whose' }, h('span', {}, a.account.who || a.account.of), (a.account.who && a.account.of || a.way !== 'subscription' && a.account.plan) && h('small', {}, [a.account.who && a.account.of, a.way !== 'subscription' && a.account.plan && t('uses.plan_named', { plan: a.account.plan })].filter(Boolean).join(' · '))),
    a.account.ends && h('p', { class: 'whose' }, h('small', {}, t(a.way === 'key' && !a.account.plan ? 'key.ends' : 'plan.ends', { when: when(a.account.ends) }))),
    ready(a) && a.plans.length > 0 && h('div', { class: 'meters' }, meters(a.plans, true)),
    ready(a) && a.money.length > 0 && h('dl', { class: 'purse' }, purse(a)),
    paid && words && h('p', { class: 'own' }, h('small', {}, words)))
}

// usedUp is the limit that keeps an AI from answering now: one for all its models, with nothing left to go on beyond the plan.
function usedUp(a) {
  if (!ready(a) || a.money.some(m => m.kind === 'balance' && m.amount > 0 || m.kind === 'beyond' && !(m.amount >= m.whole))) return null
  return a.plans.filter(p => !p.model && !p.name && p.used >= 1 && new Date(p.resets) > new Date()).sort((x, y) => new Date(y.resets) - new Date(x.resets))[0]
}

function aiState(a) {
  const s = a.state, code = s.trouble && s.trouble.code
  if (away) return ['off', t('state.stopped')]
  if (doing(a)) return ['look', t('setup.' + a.setup.what)]
  if (!a.looked || a.looking && !s.found) return ['look', t('ai.looking')]
  if (a.off) return ['off', t('ai.off')]
  if (a.setup && a.setup.code === 'same' && !ready(a)) return ['wait', t('ai.unusable')]
  if (code === 'ai_too_old') return ['wait', t('ai.old')]
  if (code === 'ai_too_new') return ['wait', t('ai.new')]
  if (code === 'not_signed_in' && a.way === 'key') return ['bad', t('ai.key_refused')]
  if (s.slow && !ready(a)) return ['look', t('ai.slow')]
  if (code) return ['bad', t('ai.broken')]
  if (!s.found) return ['off', a.way === 'local' ? t('ai.not_running') : t('ai.not_here')]
  if (!s.signedIn) return ['wait', a.way === 'local' ? t('ai.no_model') : t('ai.signed_out')]
  return S.settings.paused ? ['off', t('state.paused')] : usedUp(a) ? ['wait', t('ai.used_up')] : ['good', t('ai.ready')]
}

const setUp = (a, what) => act('setup ' + a.id, async () => {
  await call('POST', `/ui/ai/${a.id}/setup`, { what })
  if (adding) { dialog = adding = null; view = 'home'; scrollTo(0, 0) }
})
const inWindow = (a, what) => act('window ' + a.id, async () => { await call('POST', `/ui/ai/${a.id}/terminal`, { what }); say(t('setup.window')) })
const setButton = (a, what, words, kind) => button(words || t('ai.' + what), () => (a.asks || []).includes(what) ? inWindow(a, what) : setUp(a, what), kind || 'main small', { disabled: busy.has('setup ' + a.id) || !!doing(a) })

// next is what an AI that cannot answer needs: a sentence, and the button that does it.
function next(a) {
  const s = a.state, code = s.trouble && s.trouble.code, now = a.setup, name = a.program
  const drop = (!s.found || ready(a)) && button(t(s.found ? 'newer.later' : 'cancel'), () => act('end ' + a.id, () => call('DELETE', `/ui/ai/${a.id}/setup`)), 'quiet small')
  const row = (words, ...buttons) => h('div', { class: 'next', key: 'next' }, words && h('p', {}, words), h('div', {}, buttons))
  if (doing(a)) {
    const stop = button(t('cancel'), () => act('end ' + a.id, () => call('DELETE', `/ui/ai/${a.id}/setup`)), 'quiet small')
    if (now.what !== 'signin') return row(t('setup.wait'), stop)
    return row(t('setup.browser'), now.open && h('a', { class: 'button small plain', href: now.open, target: '_blank', rel: 'noreferrer' }, t('setup.open')), stop)
  }
  if (now && now.code && (code !== 'ai_failed' || now.code === 'broken') && (!ready(a) || now.what === 'update' && now.code !== 'same')) {
    const again = setButton(a, now.what, t('setup.again')), window_ = S.screen && button(t('setup.in_window'), () => inWindow(a, now.what), 'small')
    if (now.code === 'admin') return row(t('setup.admin'), S.screen ? button(t('setup.in_window'), () => inWindow(a, now.what), 'main small') : again, drop)
    if (now.code === 'in_use') return row(t('setup.in_use', { name }), again, drop)
    if (now.code === 'same') return row(t('setup.same', { name }), setButton(a, now.what, t('setup.again'), 'small'))
    if (now.code === 'broken') return row(t('setup.broken', { name }), a.install && setButton(a, 'install'))
    return row(t('setup.failed'), again, window_, drop)
  }
  if (!a.looked || a.off || ready(a)) return null
  if (code === 'ai_too_old') return a.newer.state === 'latest' ? row(t('setup.same', { name })) : row(t('ai.old_words'), a.update && setButton(a, 'update', a.newer.version && t('ai.update_to', { version: a.newer.version })))
  if (s.slow) return row(t('ai.slow_words', { name }))
  // One button: a newer AnyOwl where there is one, and otherwise another look, for what AnyOwl can learn and at the program itself.
  if (code === 'ai_too_new') return row(t('ai.new_words', { name, version: s.version, known: s.known }), S.renew && !S.renew.step ? pressing('newer', t('ai.new_owl', { version: S.renew.version }), press(), 'main small')
    : pressing('look ' + a.id, t('ai.look'), async () => { if (S.adapters.can) await call('POST', '/ui/adapters', {}).catch(() => {}); await call('POST', `/ui/ai/${a.id}/look`) }, 'small'))
  if (code === 'not_signed_in' && a.way === 'key') return row('', button(t('ai.other_key'), () => keyFor(a.id), 'main small'))
  if (code) return row(a.way === 'subscription' ? t('ai.broken_words', { name }) : s.trouble.words, pressing('look ' + a.id, t('setup.again'), () => call('POST', `/ui/ai/${a.id}/look`), 'small'), a.install && a.way === 'subscription' && !s.version && setButton(a, 'install', t('setup.anew'), 'small plain'))
  if (!s.found) return a.install && a.way === 'subscription' ? row('', setButton(a, 'install')) : null
  if (!s.signedIn) return a.signIn ? row(s.apart ? t('setup.apart') : '', setButton(a, 'signin')) : a.way === 'local' ? row(t('ai.no_model_words', { name })) : null
  return null
}

// newer is there only when its owner has a newer version of the program than the one here.
function newer(a) {
  if (a.newer.state !== 'newer' || !a.update || !a.state.found || a.state.trouble || doing(a) || a.setup && a.setup.what === 'update' && a.setup.code) return null
  return h('div', { class: 'next', key: 'newer' }, h('p', {}, t('ai.newer_is', { version: a.newer.version })), h('div', {}, setButton(a, 'update', t('ai.update_to', { version: a.newer.version }), 'small')))
}

function aiCard(a) {
  const [kind, words] = aiState(a), id = 'ai ' + a.id
  const now = S.going.filter(g => g.ai === a.id && appName(g.app)), by = (now.length ? now : [...flows.values()].filter(f => f.ai === a.id)).map(g => S.apps.find(x => x.id === g.app)), one = by[0] && by.every(x => x === by[0]) ? ' ' + shadeOf(by[0]) : ''
  return h('article', { class: 'thing' + (isFresh(id) ? ' fresh' : '') + (ready(a) ? '' : ' none') + (now.length || began[a.id] || arriving('ai', a.id) ? ' talk' + one : ''), key: a.id, 'data-at': id },
    h('button', { class: 'open', onclick: () => sheet(() => aiSheet(a.id)) },
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, [a.way === 'local' ? t('uses.free') : uses(a), ready(a) && a.way === 'key' && balance(a) && t('money.left', { n: amountOf(balance(a).amount, balance(a).in) }), ready(a) && modelName(a, a.model)].filter(Boolean).join(' · '))),
      light(kind, words)),
    now.length > 0 && h('ul', { class: 'with' }, now.map(g => h('li', { key: g.id, class: shadeOf(S.apps.find(x => x.id === g.app)) }, face(appName(g.app)), h('span', {}, t(g.writing ? 'ai.answers' : 'ai.asked', { app: appName(g.app) }))))),
    ready(a) && a.plans.length > 0 && h('div', { class: 'meters' }, meters(a.plans)),
    usedUp(a) && h('small', { class: 'again', key: 'again' }, t('ai.used_up_until', { when: when(usedUp(a).resets) })),
    next(a))
}

// A long name that several limits share stands once above them, so that the bars keep their room.
function meters(plans, whole) {
  const above = p => limitOf(p).length > 10 && plans.filter(q => limitOf(q) === limitOf(p)).length > 1
  return plans.flatMap((p, i) => [above(p) && limitOf(p) !== limitOf(plans[i - 1] || {}) && h('small', { class: 'of' }, limitOf(p)), meter(p, whole, above(p) ? kindOf(p.kind) : planOf(p))].filter(Boolean))
}
const meter = (p, whole, name) => h('span', { class: 'meter' + (whole ? ' whole' : '') }, h('small', {}, name), h('span', { class: 'bar' + (p.used >= .9 ? ' full' : ''), fill: Math.min(100, p.used * 100) + '%' }), h('small', {}, t('plan.used', { n: Math.round(p.used * 100) })),
  whole && (p.whole || new Date(p.resets) > new Date()) && h('small', { class: 'resets' }, [p.whole && partOf(p.part || 0, p.whole, p.in), new Date(p.resets) > new Date() && t('plan.anew', { when: when(p.resets) })].filter(Boolean).join(' · ')))

const testButton = a => button(began[a.id] ? [h('span', { class: 'spin', 'aria-hidden': 'true' }), h('span', { class: 'clock' }, seconds(Date.now() - began[a.id]))] : t('ai.try'), () => test(a), 'small', { disabled: !!began[a.id] || S.settings.paused })
function testSaid(a) {
  const last = tried.get(a.id)
  if (began[a.id]) return h('small', { key: 'said' }, t('ai.trying'))
  if (!last) return a.way === 'key' && h('small', { key: 'said' }, t('ai.costs'))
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

// tools says what an AI can do beside writing, what is on or off by default, and what the person can switch. Nothing is
// switched off quietly: each tool stands there with its state, and a limit of the AI itself is said as its limit. Where its
// company takes money for each search, or another company searches, the person switches that on here, and sees that before.
function tools(a, change) {
  const q = a.search, name = a.company || a.name, runs = a.can.commands || []
  const states = { on: 'can.state_on', off: 'can.state_off', none: 'can.state_none' }
  const row = (ic, title, state, note) => h('li', { class: state === 'none' ? 'cannot' : '' }, icon(ic),
    h('span', {}, h('b', {}, title), h('i', { class: 'can-state ' + state }, t(states[state])), h('small', {}, note)))
  return h('section', { class: 'tools', key: 'tools' }, h('h3', {}, t('can.title')), h('p', { class: 'can-intro' }, t('can.intro', { ai: a.name })), h('ul', { class: 'gives' },
    q ? h('li', {}, icon('site'), sw(t('can.search'), q.on, v => change('search', { search: v }),
      [t('can.search_off_paid'), ' ', q.by ? t('can.search_by', { name: a.program, by: q.by }) : t(q.about ? 'can.costs_about' : 'can.costs', { name, price: amountOf(q.costs, 'USD') }), ' ', away_(t(q.by ? 'can.how' : 'can.prices'), q.url)]))
      : a.searches ? row('site', t('can.search'), 'on', t('can.search_on'))
        : row('site', t('can.search'), 'none', t('can.search_not')),
    a.can.folders ? row('folder', t('can.folders'), 'off', t('can.folders_off'))
      : row('shield', t('can.folders'), 'none', t('can.folders_none', { ai: a.name })),
    !a.can.folders || !runs.length ? row('run', t('can.commands'), 'none', t('can.commands_none', { ai: a.name }))
      : runs.includes('ask') ? row('run', t('can.commands'), 'off', t('can.commands_off'))
        : row('run', t('can.commands'), 'off', t('can.commands_no_ask', { ai: a.name }))))
}

// aiSheet is everything about one AI.
function aiSheet(id) {
  const a = S.ai.find(x => x.id === id), [kind, words] = aiState(a), s = a.state, last = tried.get(id)
  const change = (name, body) => act(name, () => call('PATCH', '/ui/ai/' + id, body))
  return h('div', { class: 'about' }, h('h2', {}, a.name), h('p', { class: 'from' }, light(kind, words), h('span', {}, uses(a))),
    next(a), newer(a),
    planSheet(a),
    ready(a) && s.models.length > 0 && h('label', {}, h('span', {}, t('model')), modelPick(a, '', a.model, v => change('model', { model: v }))),
    ready(a) && tools(a, change),
    ready(a) && h('div', { class: 'does' }, testButton(a), testSaid(a)),
    last && last.text && h('p', { class: 'quote' }, last.text),
    h('details', {}, h('summary', {}, t('details')),
      h('dl', {},
        a.plan && [h('dt', {}, t('ai.program')), h('dd', {}, a.program)],
        s.version && [h('dt', {}, t('ai.version')), h('dd', {}, s.version, a.newer.state === 'latest' ? h('small', {}, ' · ' + t('ai.newer_latest')) : a.newer.state === 'unknown' && h('small', {}, ' · ' + t('ai.newer_unknown')), s.fit === 'checked' && h('small', {}, ' · ' + t('ai.newer')))],
        a.whole && [h('dt', {}, t('ai.writes')), h('dd', {}, s.whole && s.whole.setting ? t('ai.writes_setting', { name: a.program, setting: s.whole.setting }) : t(a.whole === 'folder' ? 'ai.writes_folder' : 'ai.writes_always'))],
        s.path && [h('dt', {}, t('ai.where')), h('dd', {}, (s.copies || []).length > 1 ? pick(s.path, s.copies.map(c => [c.path, `${c.path}  ${c.version}`]), p => change('path', { path: p }), t('ai.which')) : h('code', {}, s.path))],
        a.setup && a.setup.code === 'failed' && a.setup.said && [h('dt', {}, t('ai.last_said')), h('dd', {}, h('code', {}, a.setup.said))],
        s.trouble && s.trouble.words && [h('dt', {}, t('ai.trouble')), h('dd', {}, s.trouble.words)],
        last && last.said && [h('dt', {}, t('ai.trouble')), h('dd', {}, last.said)]),
      (a.way === 'local' || a.place) && h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const f = e.target.elements; change('at', { address: f.at.value, ...(a.place && { name: f.called.value }) }) } }, a.place && h('label', {}, h('span', {}, t('ai.name')), h('input', { name: 'called', type: 'text', maxlength: 40, value: a.name })), h('label', {}, h('span', {}, t('ai.address')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', value: a.address })), h('button', { class: 'small' }, t('save'))),
      h('div', { class: 'actions' },
        pressing('look ' + id, t('ai.look'), () => call('POST', `/ui/ai/${id}/look`), 'small'))),
    h('div', { class: 'actions' },
      a.way === 'key' && a.hasKey && button(t('ai.other_key'), () => keyFor(id)),
      yours(a) && !doing(a) && button(a.off ? t('ai.switch_on') : t('ai.switch_off'), () => change('off', { off: !a.off }), a.off ? 'main' : 'plain'),
      a.way === 'key' && a.hasKey && button(t('remove'), () => ask(() => ({ title: t('ai.remove_title', { name: a.name }), words: t('ai.remove_words'), yes: t('remove'), kind: 'danger', act: () => call('PATCH', '/ui/ai/' + id, { key: '' }) })), 'quiet danger')),
    (!a.terms.clear && text('rules.' + a.id) && s.found || a.manage && s.signedIn && a.looked && (a.way !== 'local' || a.account.who)) && h('p', { class: 'own foot', key: 'foot' },
      !a.terms.clear && text('rules.' + a.id) && s.found && h('small', {}, t('rules.' + a.id)),
      away_(t('ai.terms'), a.terms.url),
      a.manage && s.signedIn && a.looked && (a.way !== 'local' || a.account.who) && away_(t(a.way === 'subscription' ? 'plan.manage' : 'plan.bills'), a.manage)))
}

// Adding one: what does the person have already?
const addAI = () => { adding = 'ai'; sheet(addAISheet) }
const back = (title, to, which = addAISheet) => h('div', { class: 'back' }, button(icon('left'), () => { adding = to; sheet(which) }, 'icon-button', { 'aria-label': t('back') }), h('h2', {}, title))
const way = (ic, title, words, onclick, more) => h('button', { class: 'way', onclick, ...more }, icon(ic), h('span', {}, h('b', {}, title), h('small', {}, words)), icon('right'))

function addAISheet() {
  if (adding === 'plan') {
    const all = S.ai.filter(a => a.way === 'subscription')
    const row = a => h('li', { key: a.id },
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, a.plan ? t('add.through', { name: a.program, company: a.company }) : t('add.other_plans')),
        !a.state.found && a.state.other && h('small', { class: 'other', title: a.state.other.path }, t('add.other', { name: a.program || a.name }))),
      ready(a) ? light('good', t('ai.ready')) : a.state.found ? button(t('add.see'), () => { adding = dialog = null; view = 'home'; draw() }, 'small')
        : a.install ? setButton(a, 'install') : h('a', { class: 'button small plain', href: a.official, target: '_blank', rel: 'noreferrer' }, t('add.get', { name: '' }).trim()))
    return h('div', { key: 'plan' }, back(t('add.plan'), 'ai'), h('ul', { class: 'choices' }, all.filter(a => a.plan).map(row)),
      h('details', {}, h('summary', {}, t('add.others')), h('ul', { class: 'choices' }, all.filter(a => !a.plan).map(row))))
  }
  if (adding === 'free') {
    const all = S.ai.filter(a => a.way === 'local'), known = ['ollama', 'lmstudio'], row = a => way('local', a.name, a.state.found ? t('add.found') : t('uses.local'), () => localFor(a.id), { key: a.id })
    return h('div', { key: 'free' }, back(t('add.free'), 'ai'),
      h('p', {}, t('add.free_words')),
      h('div', { class: 'ways' }, known.map(id => all.find(a => a.id === id)).filter(Boolean).map(row)),
      h('details', {}, h('summary', {}, t('add.others')), h('div', { class: 'ways' }, all.filter(a => !known.includes(a.id)).map(row))))
  }
  if (adding === 'key') return keyForm(null)
  return h('div', { key: 'ai' }, h('h2', {}, t('add.title')), addWays())
}
function addWays() {
  const to = x => () => { adding = x; sheet(addAISheet) }
  return h('div', { class: 'ways' }, way('plan', t('add.plan'), t('add.plan_words'), to('plan')), way('local', t('add.free'), t('add.free_how'), to('free')), way('key', t('add.key'), t('add.key_words'), to('key')))
}

let chosen = ''
const keyFor = id => { chosen = id; sheet(() => keyForm(id)) }

// keyForm takes a key of the person's own, and sees whether it works.
function keyForm(fixed) {
  const all = S.ai.filter(a => a.way === 'key' && (fixed || !a.hasKey)).sort((a, b) => (a.id === 'own') - (b.id === 'own') || a.name.localeCompare(b.name))
  const a = all.find(x => x.id === (fixed || chosen)), refused = a && a.hasKey && a.state.trouble
  const save = e => {
    e.preventDefault()
    const f = e.target.elements
    act('key', async () => {
      await call('PATCH', '/ui/ai/' + a.id, { key: f.key.value, ...(a.place && { address: f.address.value, name: f.name.value }) })
      S = await call('GET', '/ui/state?rev=-1')
      if (S.ai.find(x => x.id === a.id).state.trouble) { fixed || keyFor(a.id); return }
      dialog = adding = null
      chosen = ''
      view = 'home'
      scrollTo(0, 0)
    })
  }
  return h('div', { key: 'key' }, fixed ? h('h2', {}, t('add.key_again', { name: a.name })) : back(t('add.key'), 'ai'),
    !fixed && h('label', {}, h('span', {}, t('add.company')), pick(chosen, [['', t('add.choose')], ...all.map(x => [x.id, x.name])], v => { chosen = v; draw() }, t('add.company'))),
    a && h('form', { class: 'stack', key: a.id, onsubmit: save },
      a.place && h('label', {}, h('span', {}, t('add.name')), h('input', { name: 'name', type: 'text', maxlength: 40, placeholder: t('add.name_like'), value: a.hasKey ? a.name : '' })),
      a.place && h('label', {}, h('span', {}, t('ai.address')), h('input', { name: 'address', type: 'url', required: true, spellcheck: 'false', class: 'mono', placeholder: a.place, value: a.address || '' })),
      h('label', {}, h('span', {}, t('key')), h('input', { name: 'key', type: 'password', required: true, autocomplete: 'off', class: 'mono' })),
      refused && h('p', { class: 'careful' }, a.state.trouble.code === 'not_signed_in' ? t('add.refused', { name: a.company || a.name }) : a.state.trouble.words),
      h('p', { class: 'note' }, a.keyPage && [parts('add.key_where', { site: away_(host(a.keyPage), a.keyPage) }), ' '], t('add.key_note', { name: a.company || a.name })),
      h('div', { class: 'actions' }, h('button', { class: 'main', disabled: busy.has('key') }, busy.has('key') && h('span', { class: 'spin' }), t('add.save')), away_(t('ai.terms'), a.terms.url))),
    !a && S.ai.some(x => ready(x) && x.way !== 'key') && h('p', { class: 'note' }, t('add.key_instead'), ' ', button(t('new.title'), () => { adding = 'program-key'; sheet(addAppSheet) }, 'link')))
}

// localFor is for a program that runs open models here. It is found by itself as soon as it answers.
function localFor(id) {
  const there = async () => {
    await call('PATCH', '/ui/ai/' + id, { address: document.querySelector('dialog [name=at]').value })
    S = await call('GET', '/ui/state?rev=-1')
    const a = S.ai.find(x => x.id === id)
    if (!a.state.found) say(t('local.silent', { name: a.name }), true)
  }
  sheet(() => {
    const a = S.ai.find(x => x.id === id), name = a.name
    if (a.state.found) return h('div', { key: 'here' }, h('h2', {}, name), h('p', { class: 'well' }, icon('check'), a.state.models.length ? t('home.found', { name }) : t('ai.no_model_words', { name })), h('div', { class: 'actions' }, button(t('done'), shut, 'main')))
    return h('div', { key: 'local' }, back(name, 'free'),
      h('p', {}, t('local.start', { name })),
      doing(a) || a.setup && a.setup.code ? next(a) : [h('p', { class: 'waiting', role: 'status' }, light('look', t('local.wait', { name }))),
        h('div', { class: 'actions' }, a.install ? setButton(a, 'install') : h('a', { class: 'button', href: a.official, target: '_blank', rel: 'noreferrer' }, t('add.get', { name })))],
      h('details', {}, h('summary', {}, t('details')), h('form', { class: 'two', onsubmit: e => { e.preventDefault(); act('at', there) } },
        h('label', {}, h('span', {}, t('ai.address')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', value: a.address })), pressing('at', t('local.look'), there)), h('div', { class: 'actions' }, away_(t('local.how'), a.official), away_(t('ai.terms'), a.terms.url))))
  })
}
