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
    const r = { ...structuredClone(has.rights), ai: has.ai || '', model: has.model || '', share: has.rights.share || 0, tokens: has.rights.tokens || 0, folders: structuredClone(has.rights.folders || []) }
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
  const paid = S.ai.find(ready)?.way === 'key', commands = (n.folders || []).length ? n.commands || 'no' : 'no'
  return { ai: '', ais: (n.ais || []).filter(id => S.ai.some(a => a.id === id)), choose: !!n.choose, commands, commandsFor: (n.folders || []).length ? Object.fromEntries(asked({ ai: '', commands }, n)) : {}, folders: (n.folders || []).map(f => ({ path: f.path, write: !!f.write })), most: Math.min(n.daily || 100, usual), model: '', share: 0, tokens: paid ? 200000 : 0, web: true }
}

// own is what the app may do with single AIs, where that is something else than with the others.
const own = r => Object.entries(r.folders.length && r.commandsFor || {}).filter(([, way]) => way !== r.commands)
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

// gives says what an app may do: a line for each thing, and what it costs. What is marked as new it did not have before.
function gives(r, before) {
  const has = before && before.rights, held = f => has && (has.folders || []).some(x => x.path === f.path && x.write === f.write)
  const line = (ic, words, new_, kind) => h('li', { class: kind || '' }, icon(ic), h('span', {}, words, has && new_ && h('i', { class: 'new' }, t('gives.new'))))
  const run = r.folders.length ? r.commands : 'no'
  return h('ul', { class: 'gives' },
    line('chat', t('gives.ask')),
    r.choose && line('chat', t('gives.choose', { ais: list(S.ai.filter(a => (r.ais || []).length ? r.ais.includes(a.id) : a.way !== 'key' && ready(a)).map(a => a.name)) }), has && !has.choose),
    r.web ? line('site', searching(r), has && !has.web) : line('site', t('gives.web_off'), has && has.web, 'cannot'),
    r.folders.map(f => line('folder', parts(f.write ? 'gives.write' : 'gives.read', { folder: path(f.path) }), !held(f))),
    run !== 'no' && line('run', runs(r)[0], has && has.commands !== run, runs(r)[1]),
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
  return [gives(r, before), h('p', { class: 'answers' + (who && who.way === 'key' ? ' paid' : '') }, answers(r), !on && [' ', button(t('change'), () => { unfolded.add(open); draw() }, 'link')]), on && rightsForm(key, r, kind)]
}

const addFolder = (r, p) => { if (p && !r.folders.some(f => f.path === p)) { r.folders.push({ path: p, write: false }); r.changed = true } draw() }

// Fields for the limits of an app.
const typed = (r, k, more) => h('input', { type: 'number', value: r[k] || '', oninput: e => { r[k] = e.target.value; r.changed = true; draw() }, ...more })
const shareOf = r => pick(String(r.share || 0), [['0', t('limit.none')], ...[90, 75, 50, 25, 10].map(n => [String(n), n + '%'])], v => set(r, 'share', Number(v)))

let noWindow = false // The desktop has none for choosing a folder. Then its path can be typed.
function rightsForm(key, r, kind) {
  const tells = (r.ai ? S.ai.filter(a => a.id === r.ai) : S.ai.filter(ready)).some(a => a.tells.plan)
  const first = S.ai.find(ready), who = r.ai ? S.ai.find(a => a.id === r.ai) : first
  return h('div', { class: 'rights', key: 'rights' },
    sw(t('right.web'), r.web, v => set(r, 'web', v), t('right.web_note')),
    sw(t('right.choose'), r.choose, v => { r.choose = v; if (v && !(r.ais || []).length) r.ais = S.ai.filter(a => ready(a) && a.way !== 'key').map(a => a.id); r.changed = true; draw() }, t('right.choose_note')),
    r.choose && h('div', { class: 'folders' }, h('div', { class: 'label' }, t('right.choose_from')),
      S.ai.filter(a => yours(a)).map(a => h('label', { class: 'folder', key: 'choose ' + a.id },
        h('input', { type: 'checkbox', checked: (r.ais || []).includes(a.id), onchange: e => { r.ais = e.target.checked ? [...(r.ais || []), a.id] : (r.ais || []).filter(id => id !== a.id); r.changed = true; draw() } }),
        h('span', {}, a.name + (a.way === 'key' ? ' · ' + t('right.choose_paid') : ''))))),
    kind === 'local' && h('div', { class: 'folders' },
      h('div', { class: 'label' }, t('folders')), h('small', { class: 'rights-note' }, t('right.folders_note')),
      r.folders.map((f, i) => h('div', { class: 'folder', key: f.path }, h('code', { title: f.path }, '\u200e' + f.path),
        pick(f.write ? 'w' : 'r', [['r', t('folder.read')], ['w', t('folder.write')]], v => { f.write = v === 'w'; r.changed = true; draw() }, t('folder.may')),
        button(icon('x'), () => { r.folders.splice(i, 1); if (!r.folders.length) { r.commands = 'no'; r.commandsFor = {} } r.changed = true; draw() }, 'icon-button', { 'aria-label': t('folder.remove') }))),
      S.screen && pressing('folder', [icon('plus'), t('folder.add')], async () => { try { const v = await call('POST', '/ui/folder'); if (v.path) addFolder(r, v.path) } catch (e) { noWindow = e.code === 'folder'; throw e } }, 'small'),
      (!S.screen || noWindow) && h('form', { class: 'add', onsubmit: e => { e.preventDefault(); const i = e.target.elements[0]; addFolder(r, i.value.trim()); i.value = '' } },
        h('input', { type: 'text', spellcheck: 'false', autocapitalize: 'off', placeholder: '/home/…/project', 'aria-label': t('folder.path') }), h('button', { class: 'small' }, t('folder.add'))),
      r.folders.length > 0 && h('label', { class: 'commands' }, h('span', {}, t('commands'), h('small', { class: 'rights-note' }, t('right.commands_note'))), pick(r.commands, strength.filter(c => c !== 'ask_or_box' || c === r.commands || mute(r).length).map(c => [c, t('commands.' + c)]), v => set(r, 'commands', v))),
      r.folders.length > 0 && single(r).map(a => h('label', { class: 'commands', key: 'for ' + a.id }, h('span', {}, t('commands.for', { ai: a.name })),
        pick((own(r).find(([id]) => id === a.id) || ['', ''])[1], [['', t(fits(a, r.commands) ? 'commands.for_same' : 'commands.for_none')], ...strength.filter(c => c !== r.commands && (fits(a, c) && c !== 'ask_or_box' || own(r).some(([id, way]) => id === a.id && way === c))).map(c => [c, t('commands.' + c)])], v => { r.commandsFor = { ...r.commandsFor, [a.id]: v }; if (!v) delete r.commandsFor[a.id]; r.changed = true; draw() })))),
    h('div', { class: 'limits' },
      h('label', {}, h('span', {}, t('limit.answers')),
        pick(r.ai || '', [['', first ? t('limit.answers_first', { ai: first.name }) : t('limit.answers_none')], ...S.ai.filter(a => yours(a) || a.id === r.ai).map(a => [a.id, a.name])], v => { r.ai = v; r.model = ''; r.changed = true; draw() })),
      who && h('label', {}, h('span', {}, t('model')), modelPick(who, who.model, r.ai ? r.model : '', v => { r.ai = who.id; r.model = v; r.changed = true; draw() })),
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
function modelPick(a, own, value, chosen) {
  const list = a.state.models, first = usualOf(a, own), name = modelName(a, own)
  const row = m => [m === first ? '' : m.id, [m === first ? t('model.usual', { model: m.name }) : m.name, m.size && big(m.size), m.use === 'in_use' && t('model.in_use')].filter(Boolean).join(' · ')]
  const rows = [...first ? [] : [['', name ? t('model.usual', { model: name }) : t('model.own', { ai: a.name })]], ...list.map(row)]
  if (value && !list.some(m => m.id === value)) rows.push([value, value])
  const now = value ? list.find(m => m.id === value) : first
  return [pick(first && value === first.id ? '' : value || '', rows, chosen, t('model')), now && now.use === 'at_rest' && h('small', { class: 'loads' }, t('model.loads', { ai: a.name }))]
}
const modelName = (a, id) => id ? (a.state.models.find(m => m.id === id) || { name: id }).name : a.state.called || (a.state.models.find(m => m.usual) || { name: a.state.usual }).name

// same asks the person to compare the code: nobody else can stand in for the app then.
const same = (check, words) => h('div', { class: 'same' }, h('b', { class: 'tag' }, h('span', { class: 'hole', 'aria-hidden': 'true' }), check), h('p', {}, words))

function linkCard(l) {
  const r = rightsOf(l.id, wanted(l)), site = l.kind === 'site', more = l.more && S.apps.find(a => a.id === l.more)
  const answer = async yes => {
    await call('POST', '/ui/links/' + l.id, yes ? { yes: true, ai: r.ai, model: r.model, rights: plain(r), replace: l.same && r.beside ? '' : l.same || '' } : { yes: false })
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
    h('h3', {}, t('gives.title')),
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
