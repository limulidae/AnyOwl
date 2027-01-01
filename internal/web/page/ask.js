'use strict'
// What waits for the person's yes: an app that wants to use their AI, and what an AI wants to do for one. What an app may do is said in
// sentences, the same before the yes and afterwards. The form is behind "Change".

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

const strength = ['no', 'ask', 'ask_or_box', 'box', 'yes']
const usual = 300

// wanted is what the person is asked to allow. Searching the web is offered with every new app: the line says so, and "Change" takes it off.
// Nothing an app asks for loosens a limit: those are the person's.
function wanted(l) {
  const n = l.needs || {}, has = l.more && S.apps.find(a => a.id === l.more)
  if (has) {
    const r = { ...structuredClone(has.rights), ai: has.ai || '', model: has.model || '', effort: has.effort || '', share: has.rights.share || 0, tokens: has.rights.tokens || 0, folders: structuredClone(has.rights.folders || []) }
    r.web ||= !!n.web
    if (n.choose && !r.choose) { r.choose = true; r.ais = (n.ais || []).filter(id => S.ai.some(a => a.id === id)) }
    r.ais = r.ais || []
    for (const f of n.folders || []) {
      const old = r.folders.find(x => x.path === f.path)
      old ? old.write ||= !!f.write : r.folders.push({ path: f.path, write: !!f.write })
    }
    if (r.folders.length && strength.indexOf(n.commands) > strength.indexOf(r.commands)) r.commands = n.commands
    r.commandsFor = { ...r.commandsFor }
    for (const [id, way] of asked(r, n)) if (strength.indexOf(way) > strength.indexOf(r.commandsFor[id] || r.commands)) r.commandsFor[id] = way
    return r
  }
  // One that is paid for by the question gets a limit from the start.
  const paid = S.ai.find(ready)?.way === 'key', commands = l.kind === 'local' ? (strength.indexOf(n.commands) > strength.indexOf('ask_or_box') ? n.commands : 'ask_or_box') : 'no'
  return { ai: '', ais: (n.ais || []).filter(id => S.ai.some(a => a.id === id)), choose: !!n.choose, commands, commandsFor: Object.fromEntries(asked({ ai: '', commands }, n)), folders: (n.folders || []).map(f => ({ path: f.path, write: f.write !== false })), effort: '', most: Math.min(n.daily || 100, usual), model: '', share: 0, tokens: paid ? 200000 : 0, web: true }
}

// own is what the app may do with single AIs, where that is something else than with the others.
const own = r => Object.entries(r.commandsFor || {}).filter(([, way]) => way !== r.commands)
const plain = r => ({ ais: r.choose ? r.ais || [] : [], choose: !!r.choose, commands: r.commands, commandsFor: Object.fromEntries(own(r)), folders: r.folders, most: Number(r.most) || 1, share: Number(r.share) || 0, tokens: Number(r.tokens) || 0, web: r.web })

const path = p => h('code', { title: p, class: 'path' }, p)
// workers are the AIs that may work in a folder for an app.
const workers = r => S.ai.filter(a => a.can.folders && (r.ai ? a.id === r.ai : yours(a)))
// fits tells whether an AI can be held to a way of running commands.
const fits = (a, way) => way === 'ask_or_box' ? fits(a, 'ask') || fits(a, 'box') : a.can.commands.includes(way) && (way !== 'box' || a.state.box)
// asked is what an app wants for single AIs: those that are here and can be held to it.
const asked = (r, n) => Object.entries(n.commandsFor || {}).filter(([id, way]) => way !== r.commands && workers(r).some(a => a.id === id && fits(a, way)))
// single are the AIs that need an answer of their own: they have one, or cannot be held to what is said for all.
const single = r => workers(r).filter(a => !fits(a, r.commands) || own(r).some(([id]) => id === a.id))
// mute are those that cannot ask before a command.
const mute = r => workers(r).filter(a => !fits(a, 'ask') && fits(a, 'box') && !own(r).some(([id]) => id === a.id))
// runs says how commands are run, and whether that is a risk.
function runs(r) {
  if (r.commands === 'yes') return [t('gives.commands_yes'), 'risk']
  const box = r.commands === 'box', of = box ? workers(r).filter(a => fits(a, 'box') && !own(r).some(([id]) => id === a.id)) : r.commands === 'ask_or_box' ? mute(r) : []
  const open = of.filter(a => a.reads).map(a => a.name)
  if (box) return open.length ? [t('gives.commands_box_reads', { ais: list(open) }), 'risk'] : [t('gives.commands_box')]
  if (!of.length) return [t('gives.commands_ask')]
  return open.length ? [t('gives.commands_ask_or_box_reads', { ais: list(of.map(a => a.name)), open: list(open) }), 'risk'] : [t('gives.commands_ask_or_box', { ais: list(of.map(a => a.name)) })]
}

// runsFor says the same for one AI.
function runsFor(id, way) {
  const a = S.ai.find(x => x.id === id), ai = a ? a.name : id
  if (way === 'ask_or_box') way = a && fits(a, 'ask') ? 'ask' : 'box'
  if (way === 'box' && a && a.reads) return [t('gives.for_box_reads', { ai }), 'risk']
  return [t({ no: 'gives.for_no', ask: 'gives.for_ask', box: 'gives.for_box', yes: 'gives.for_yes' }[way], { ai }), way === 'yes' ? 'risk' : '']
}

// searching says who searches the web for an app. A question that needs it goes to the next AI that can, if the person chose none for the app.
// One that is paid for by the question, or that never stands in for another, is not taken unasked.
function searching(r) {
  const first = S.ai.find(ready), who = r.ai ? S.ai.find(a => a.id === r.ai) : first && first.searches ? first : S.ai.find(a => ready(a) && a.searches && a.way !== 'key' && !a.direct)
  if (!who || !ready(who) && !r.ai) return t(first ? 'gives.web_none' : 'gives.web')
  return ready(who) && !who.searches ? t('gives.web_not', { ai: who.name }) : t(who === first || r.ai ? 'gives.web' : 'gives.web_by', { ai: who.name })
}

// chooseFrom is what an app that may choose can in fact take: the ticked ones, or, with none ticked by name, every ready
// one that is not paid for by the question. A paid one left out is said out loud, never just missing from the app's choice.
const chooseFrom = r => (r.ais || []).length ? S.ai.filter(a => r.ais.includes(a.id)) : S.ai.filter(a => ready(a) && a.way !== 'key')
const paidLeft = r => S.ai.filter(a => ready(a) && a.way === 'key' && !chooseFrom(r).includes(a))

// gives says what an app may do: a line for each thing, and what it costs. What is marked as new it did not have before.
function gives(r, before) {
  const has = before && before.rights, held = f => has && (has.folders || []).some(x => x.path === f.path && x.write === f.write)
  const line = (ic, words, new_, kind) => h('li', { class: kind || '' }, icon(ic), h('span', {}, words, has && new_ && h('i', { class: 'new' }, t('gives.new'))))
  const run = r.folders.length ? r.commands : 'no'
  return h('ul', { class: 'gives' },
    line('chat', t('gives.ask')),
    r.choose && line('chat', t('gives.choose', { ais: list(chooseFrom(r).map(a => a.name)) }), has && !has.choose),
    r.web ? line('site', searching(r), has && !has.web) : line('site', t('gives.web_off'), has && has.web, 'cannot'),
    r.folders.map(f => line('folder', parts(f.write ? 'gives.write' : 'gives.read', { folder: path(f.path) }), !held(f))),
    !r.folders.length && r.commands !== 'no' && line('folder', t('gives.folders_default')),
    run !== 'no' && line('run', runs(r)[0], has && has.commands !== run, runs(r)[1]),
    !r.folders.length && r.commands !== 'no' && line('run', t('gives.commands_default')),
    own(r).map(([id, way]) => line('run', runsFor(id, way)[0], has && ((has.commandsFor || {})[id] || has.commands) !== way, runsFor(id, way)[1])),
    run === 'no' && !own(r).length && line('shield', r.folders.length ? t('gives.no_others') : t('gives.no_files')))
}

// answers is who answers, and where it stops.
function answers(r) {
  const who = S.ai.find(a => a.id === r.ai) || S.ai.find(ready), n = number(Number(r.most) || 1)
  const name = who && [who.name, modelName(who, r.ai ? r.model || who.model : who.model)].filter(Boolean).join(' · ')
  return [who ? t(who.way === 'key' ? 'gives.paid' : 'gives.answers', { ai: name, n }) : t('gives.most', { n }), Number(r.share) > 0 && gap() + t('gives.share', { n: r.share }), Number(r.tokens) > 0 && gap() + t('gives.tokens', { n: Number(r.tokens) })]
}

// allowed is what an app may do, with the form for changing it behind one button.
function allowed(key, r, kind, before) {
  const open = 'rights ' + key, on = unfolded.has(open), who = S.ai.find(a => a.id === r.ai) || S.ai.find(ready)
  const left = r.choose ? paidLeft(r) : []
  return [h('p', { class: 'answers' + (who && who.way === 'key' ? ' paid' : '') }, answers(r), !on && [' ', button(t('change'), () => { unfolded.add(open); draw() }, 'link')]),
    r.choose && h('p', { class: 'note' }, chooseFrom(r).length > 0 && t('gives.choose', { ais: list(chooseFrom(r).map(a => a.name)) }) + ' ', left.length > 0 && t('gives.choose_paid_left', { ais: list(left.map(a => a.name)) })),
    on && rightsForm(key, r, kind)]
}

const addFolder = (r, p) => { if (p && !r.folders.some(f => f.path === p)) { r.folders.push({ path: p, write: true }); r.changed = true } draw() }

// Fields for the limits of an app.
const typed = (r, k, more) => h('input', { type: 'number', value: r[k] || '', oninput: e => { r[k] = e.target.value; r.changed = true; draw() }, ...more })
const shareOf = r => pick(String(r.share || 0), [['0', t('limit.none')], ...[90, 75, 50, 25, 10].map(n => [String(n), n + '%'])], v => set(r, 'share', Number(v)))

let noWindow = false // The desktop has none for choosing a folder. Then its path can be typed.
function rightsForm(key, r, kind) {
  const tells = (r.ai ? S.ai.filter(a => a.id === r.ai) : S.ai.filter(ready)).some(a => a.tells.plan)
  const first = S.ai.find(ready), who = r.ai ? S.ai.find(a => a.id === r.ai) : first
  return h('div', { class: 'rights', key: 'rights' },
    sw(t('right.choose'), r.choose, v => { r.choose = v; if (v && !(r.ais || []).length) r.ais = S.ai.filter(a => ready(a) && a.way !== 'key').map(a => a.id); r.changed = true; draw() }, t('right.choose_note')),
    r.choose && h('div', { class: 'folders' }, h('div', { class: 'label' }, t('right.choose_from')),
      S.ai.filter(a => yours(a)).map(a => h('label', { class: 'folder', key: 'choose ' + a.id },
        h('input', { type: 'checkbox', checked: chooseFrom(r).includes(a), onchange: e => { const now = chooseFrom(r).map(x => x.id); r.ais = e.target.checked ? [...now, a.id] : now.filter(id => id !== a.id); r.changed = true; draw() } }),
        h('span', {}, a.name + (a.way === 'key' ? ' · ' + t('right.choose_paid') : ''))))),
    h('div', { class: 'limits' },
      h('label', {}, h('span', {}, t('limit.answers')),
        pick(r.ai || '', [['', first ? t('limit.answers_first', { ai: first.name }) : t('limit.answers_none')], ...S.ai.filter(a => yours(a) || a.id === r.ai).map(a => [a.id, a.name])], v => { r.ai = v; r.model = ''; r.changed = true; draw() })),
      who && h('label', {}, h('span', {}, t('model')), modelPick(who, who.model, r.ai ? r.model : '', v => { r.ai = who.id; r.model = v; if (r.effort && !effortsOf(who, v || who.model).includes(r.effort)) r.effort = ''; r.changed = true; draw() })),
      who && effortRow(who, r.model || who.model, r.effort || '', v => set(r, 'effort', v)),
      h('label', { class: 'whole' }, h('span', {}, t('limit.questions')), typed(r, 'most', { min: 1, max: 100000 }))),
    h('details', { open: r.share > 0 || r.tokens > 0 }, h('summary', {}, t('limit.more')),
      h('div', { class: 'limits' },
        (tells || r.share > 0) && h('label', {}, h('span', {}, t('limit.share')), shareOf(r)),
        h('label', {}, h('span', {}, t('limit.tokens')), typed(r, 'tokens', { min: 0, step: 10000, placeholder: t('limit.none') })))),
    Number(r.share) > 0 && !tells && h('p', { class: 'careful' }, t('share.untold')))
}

// models is what can be chosen at one AI. Without a choice it is the one the AI takes by itself, and that one is named where it is known.
// Each stands there once. value is the one that was chosen, and stays there when the AI does not list it any more.
const usualOf = (a, own) => a.state.models.find(m => own ? m.id === own : m.usual)
const big = n => n >= 1e9 ? `${number(Math.round(n / 1e8) / 10)} GB` : `${number(Math.round(n / 1e6))} MB`

// sortedModels puts one family together, newest first, with the AI's own family before the others. The other families
// keep the order in which the AI first names them, as do models of one version. A model with no version in its name
// stands with the newest of its family, where the AI put it among them.
const ownFamilies = {
  antigravity: ['gemini'], anthropic: ['claude', 'opus', 'fable', 'sonnet', 'haiku'], claude: ['claude', 'opus', 'fable', 'sonnet', 'haiku'],
  codex: ['gpt', 'codex'], cohere: ['command'], deepseek: ['deepseek'], 'gemini-api': ['gemini'], 'grok-build': ['grok'],
  meta: ['muse', 'llama'], minimax: ['minimax'], mistral: ['mistral', 'magistral', 'ministral', 'codestral', 'devstral', 'pixtral', 'voxtral'],
  moonshot: ['kimi'], openai: ['gpt', 'codex'], xai: ['grok'], zai: ['glm'],
}
function sortedModels(a, list) {
  const said = m => {
    const id = String(m.id || '').split('/').pop(), source = /\d/.test(id) || !m.name ? id : m.name
    const words = source.toLowerCase().split(/[^a-z0-9]+/).filter(Boolean)
    const family = (words[0] || '').replace(/\d+$/, '')
    const series = ['claude', 'muse'].includes(family) && /^[a-z]+$/.test(words[1] || '') ? family + '-' + words[1] : family
    const variant = ['neon', 'carbon', 'helium', 'hydrogen', 'argon'].findIndex(word => words.includes(word))
    return { family, series, variant, version: [...source.replace(/(\d)p(\d)/gi, '$1.$2').matchAll(/\d+(?:\.\d+)?/g)].map(x => Number(x[0])) }
  }
  const rows = list.map((m, at) => ({ m, at, ...said(m) })), first = new Map(), newest = new Map()
  for (const row of rows) {
    if (!first.has(row.family)) first.set(row.family, row.at)
    if (!first.has(row.series)) first.set(row.series, row.at)
    if (row.version.length && compareVersion(row.version, newest.get(row.series) || []) < 0) newest.set(row.series, row.version)
  }
  const own = ownFamilies[a.id] || []
  const familyAt = row => own.includes(row.family) ? own.indexOf(row.family) : own.length + first.get(row.family)
  return rows.sort((x, y) =>
    familyAt(x) - familyAt(y) ||
    first.get(x.series) - first.get(y.series) ||
    compareVersion(x.version.length ? x.version : newest.get(x.series) || [], y.version.length ? y.version : newest.get(y.series) || []) ||
    (x.variant < 0 ? 99 : x.variant) - (y.variant < 0 ? 99 : y.variant) ||
    x.at - y.at).map(row => row.m)
}
function compareVersion(x, y) {
  for (let i = 0; i < Math.max(x.length, y.length); i++) if ((x[i] || 0) !== (y[i] || 0)) return (y[i] || 0) - (x[i] || 0)
  return 0
}
function modelPick(a, own, value, chosen) {
  const list = sortedModels(a, a.state.models), first = usualOf(a, own), name = modelName(a, own)
  const row = m => [m === first ? '' : m.id, [m === first ? t('model.usual', { model: m.name }) : m.name, m.size && big(m.size), m.use === 'in_use' && t('model.in_use')].filter(Boolean).join(' · ')]
  const rows = [...first ? [] : [['', name ? t('model.usual', { model: name }) : t('model.own', { ai: a.name })]], ...list.map(row)]
  if (value && !list.some(m => m.id === value)) rows.push([value, value])
  const now = value ? list.find(m => m.id === value) : first
  return [pick(first && value === first.id ? '' : value || '', rows, chosen, t('model')), now && now.use === 'at_rest' && h('small', { class: 'loads' }, t('model.loads', { ai: a.name }))]
}
const modelName = (a, id) => id ? (a.state.models.find(m => m.id === id) || { name: id }).name : a.state.called || (a.state.models.find(m => m.usual) || { name: a.state.usual }).name

// effortsOf is the efforts the chosen model really comes in. Where the program lists each effort as a model of its
// own, the model carries its efforts: one with none has no effort to choose. With no model chosen, every effort
// some model comes in stands there. An AI whose models carry no efforts offers the ones its adapter names.
const effortOrder = ['none', 'minimal', 'low', 'medium', 'high', 'xhigh', 'max', 'ultra', 'persistent']
function effortsOf(a, model) {
  const models = a.state.models || [], carried = models.some(m => (m.efforts || []).length > 0)
  const sort = list => [...new Set(list)].sort((x, y) => effortOrder.indexOf(x) - effortOrder.indexOf(y))
  const chosen = model && models.find(m => m.id === model)
  if (chosen) return (chosen.efforts || []).length > 0 ? sort(chosen.efforts) : carried ? [] : a.efforts || []
  const union = sort(models.flatMap(m => m.efforts || []))
  return union.length > 0 ? union : a.efforts || []
}

// effortRow is the Default effort choice for one AI and model, or nothing where that model has no effort.
function effortRow(a, model, value, chosen) {
  const levels = effortsOf(a, model)
  if (levels.length === 0) return false
  const rows = [['', t('effort.own', { ai: a.name })], ...levels.map(e => [e, t('effort.' + e)])]
  if (value && !levels.includes(value)) rows.push([value, value])
  return h('label', {}, h('span', {}, t('effort')), pick(value || '', rows, chosen, t('effort')))
}

// same asks the person to compare the code: nobody else can stand in for the app then.
const same = (check, words) => h('div', { class: 'same' }, h('b', { class: 'tag' }, h('span', { class: 'hole', 'aria-hidden': 'true' }), check), h('p', {}, words))

function linkCard(l) {
  const r = rightsOf(l.id, wanted(l)), site = l.kind === 'site', more = l.more && S.apps.find(a => a.id === l.more)
  const answer = async yes => {
    await call('POST', '/ui/links/' + l.id, yes ? { yes: true, ai: r.ai, model: r.model, effort: r.effort || '', rights: plain(r), replace: l.same && r.beside ? '' : l.same || '' } : { yes: false })
    draft.delete(l.id)
    if (!yes || more) return
    const old = new Set(S.apps.map(a => a.id))
    S = await call('GET', '/ui/state?rev=-1')
    won = (S.apps.find(a => !old.has(a.id)) || {}).id || null
    view = 'home'
  }
  return h('section', { class: 'card ask', key: l.id, 'aria-label': l.app },
    h('h2', {}, more ? t('link.more_title', { app: l.app }) : t('link.title', { app: l.app })),
    h('p', { class: 'from' }, site ? h('span', {}, parts('link.from_site', { site: h('b', {}, host(l.site)), account: h('b', {}, l.account) })) : l.kind === 'phone' ? onPhone(l) : t('app.local')),
    l.about && h('p', { class: 'quote' }, l.about),
    l.check && same(l.check, t('link.same_code', { app: l.app })),
    allowed(l.id, r, l.kind, more),
    l.same && h('div', { class: 'replaces' }, sw(t('link.replace', { app: l.app }), !r.beside, v => { r.beside = !v; draw() }, t('link.replace_note'))),
    h('div', { class: 'actions' },
      yesButton(l.id, soon => soon ? button(t('link.allow'), null, 'main', { disabled: true }) : pressing(l.id, t('link.allow'), () => answer(true), 'main')),
      button(t('link.no'), () => act(l.id, () => answer(false)))))
}

function wishCard(w) {
  const app = S.apps.find(a => a.id === w.app)
  const give = (yes, all) => act(w.id, () => call('POST', '/ui/wishes/' + w.id, { yes, all: !!all }))
  return h('section', { class: 'card ask wish', key: w.id },
    h('h2', {}, t('wish.title', { ai: nameOf(S.going.find(g => g.id === w.run)?.ai || ''), app: app ? app.name : '' })),
    h('p', { class: 'from' }, w.tool, ' · ', path(w.folder)),
    h('pre', { class: 'whole-text', tabindex: 0 }, w.what || w.tool),
    yesButton(w.id, soon => h('div', { class: 'actions' }, button(t('wish.once'), () => give(true), 'main', { disabled: soon }), button(t('wish.all', { tool: w.tool }), () => give(true, true), 'plain', { disabled: soon }), button(t('link.no'), () => give(false)))))
}

const knock = (site, code) => act('knock', async () => {
  came = null
  await call('POST', '/ui/knock', { site: site.trim(), code: code.trim() })
  dialog = null
  view = 'home'
  scrollTo(0, 0)
})

// cameCard is for a link that any page could have opened: nothing is called before the person has seen where to.
const cameCard = () => h('section', { class: 'card ask', key: 'came' },
  h('h2', {}, t('came.title', { site: host(came.site) })),
  same(came.code.slice(0, 4).toUpperCase(), t('came.words')),
  h('div', { class: 'actions' }, button(t('next'), () => knock(came.site, came.code), 'main', { disabled: busy.has('knock') }), button(t('link.no'), () => { came = null; draw() })))
