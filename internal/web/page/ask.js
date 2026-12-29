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

// wanted is what the person is asked to allow. Nothing an app asks for loosens a limit: those are the person's.
function wanted(l) {
  const n = l.needs || {}, has = l.more && S.apps.find(a => a.id === l.more)
  if (has) {
    const r = { ...structuredClone(has.rights), ai: has.ai || '', model: has.model || '', share: has.rights.share || 0, tokens: has.rights.tokens || 0, folders: structuredClone(has.rights.folders || []) }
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
  return { ai: '', commands: (n.folders || []).length ? n.commands || 'no' : 'no', folders: (n.folders || []).map(f => ({ path: f.path, write: !!f.write })), most: Math.min(n.daily || 100, usual), model: '', share: 0, tokens: paid ? 200000 : 0, web: !!n.web }
}

const plain = r => ({ commands: r.commands, folders: r.folders, most: Number(r.most) || 1, share: Number(r.share) || 0, tokens: Number(r.tokens) || 0, web: r.web })

const path = p => h('code', { title: p, class: 'path' }, p)
// workers are the AIs that may work in a folder for an app.
const workers = r => S.ai.filter(a => a.can.folders && (r.ai ? a.id === r.ai : yours(a)))
// mute are those that cannot ask before a command.
const mute = r => workers(r).filter(a => !a.can.commands.includes('ask'))
// runs says how commands are run, and whether that is a risk.
function runs(r) {
  if (r.commands === 'yes') return [t('gives.commands_yes'), 'risk']
  const box = r.commands === 'box', of = box ? workers(r) : r.commands === 'ask_or_box' ? mute(r) : []
  const open = of.filter(a => a.reads).map(a => a.name)
  if (box) return open.length ? [t('gives.commands_box_reads', { ais: list(open) }), 'risk'] : [t('gives.commands_box')]
  if (!of.length) return [t('gives.commands_ask')]
  return open.length ? [t('gives.commands_ask_or_box_reads', { ais: list(of.map(a => a.name)), open: list(open) }), 'risk'] : [t('gives.commands_ask_or_box', { ais: list(of.map(a => a.name)) })]
}

// gives says what an app may do: a line for each thing, and what it costs. What is marked as new it did not have before.
function gives(r, before) {
  const has = before && before.rights, held = f => has && (has.folders || []).some(x => x.path === f.path && x.write === f.write)
  const line = (ic, words, new_, kind) => h('li', { class: kind || '' }, icon(ic), h('span', {}, words, has && new_ && h('i', { class: 'new' }, t('gives.new'))))
  const run = r.folders.length ? r.commands : 'no'
  return h('ul', { class: 'gives' },
    line('chat', t('gives.ask')),
    r.web && line('site', t('gives.web'), has && !has.web),
    r.folders.map(f => line('folder', parts(f.write ? 'gives.write' : 'gives.read', { folder: path(f.path) }), !held(f))),
    run !== 'no' && line('run', runs(r)[0], has && has.commands !== run, runs(r)[1]),
    run === 'no' && line('shield', r.folders.length ? t('gives.no_others') : t('gives.no_files')))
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

function rightsForm(key, r, kind) {
  const tells = (r.ai ? S.ai.filter(a => a.id === r.ai) : S.ai.filter(ready)).some(a => a.tells.plan)
  const first = S.ai.find(ready), who = r.ai ? S.ai.find(a => a.id === r.ai) : first
  const typed = (k, more) => h('input', { type: 'number', value: r[k] || '', oninput: e => { r[k] = e.target.value; r.changed = true; draw() }, ...more })
  return h('div', { class: 'rights', key: 'rights' },
    sw(t('right.web'), r.web, v => set(r, 'web', v)),
    kind === 'local' && h('div', { class: 'folders' },
      h('div', { class: 'label' }, t('folders')),
      r.folders.map((f, i) => h('div', { class: 'folder', key: f.path }, h('code', { title: f.path }, '\u200e' + f.path),
        pick(f.write ? 'w' : 'r', [['r', t('folder.read')], ['w', t('folder.write')]], v => { f.write = v === 'w'; r.changed = true; draw() }, t('folder.may')),
        button(icon('x'), () => { r.folders.splice(i, 1); if (!r.folders.length) r.commands = 'no'; r.changed = true; draw() }, 'icon-button', { 'aria-label': t('folder.remove') }))),
      S.screen && pressing('folder', [icon('plus'), t('folder.add')], async () => { const v = await call('POST', '/ui/folder'); if (v.path) addFolder(r, v.path) }, 'small'),
      !S.screen && h('form', { class: 'add', onsubmit: e => { e.preventDefault(); const i = e.target.elements[0]; addFolder(r, i.value.trim()); i.value = '' } },
        h('input', { type: 'text', spellcheck: 'false', autocapitalize: 'off', placeholder: '/home/…/project', 'aria-label': t('folder.path') }), h('button', { class: 'small' }, t('folder.add'))),
      r.folders.length > 0 && h('label', { class: 'commands' }, h('span', {}, t('commands')), pick(r.commands, strength.filter(c => c !== 'ask_or_box' || c === r.commands || mute(r).length).map(c => [c, t('commands.' + c)]), v => set(r, 'commands', v)))),
    h('div', { class: 'limits' },
      h('label', {}, h('span', {}, t('limit.answers')),
        pick(r.ai || '', [['', first ? t('limit.answers_first', { ai: first.name }) : t('limit.answers_none')], ...S.ai.filter(a => yours(a) || a.id === r.ai).map(a => [a.id, a.name])], v => { r.ai = v; r.model = ''; r.changed = true; draw() })),
      who && h('label', {}, h('span', {}, t('model')), pick(r.ai ? r.model || '' : '', models(who, who.model), v => { r.ai = who.id; r.model = v; r.changed = true; draw() })),
      h('label', { class: 'whole' }, h('span', {}, t('limit.questions')), typed('most', { min: 1, max: 100000 }))),
    h('details', { open: r.share > 0 || r.tokens > 0 }, h('summary', {}, t('limit.more')),
      h('div', { class: 'limits' },
        (tells || r.share > 0) && h('label', {}, h('span', {}, t('limit.share')), pick(String(r.share || 0), [['0', t('limit.none')], ...[90, 75, 50, 25, 10].map(n => [String(n), n + '%'])], v => set(r, 'share', Number(v)))),
        h('label', {}, h('span', {}, t('limit.tokens')), typed('tokens', { min: 0, step: 10000, placeholder: t('limit.none') })))),
    Number(r.share) > 0 && !tells && h('p', { class: 'careful' }, t('share.untold')))
}

// models is what can be chosen at one AI. Without a choice it is the one the AI takes by itself, and that one is named where it is known.
const models = (a, own) => { const usual = modelName(a, own); return [['', usual ? t('model.usual', { model: usual }) : t('model.own', { ai: a.name })], ...a.state.models.map(m => [m.id, m.name])] }
const modelName = (a, id) => id ? (a.state.models.find(m => m.id === id) || { name: id }).name : a.state.called || a.state.usual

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
    !l.own && h('p', { class: 'from' }, site ? h('span', {}, parts('link.from_site', { site: h('b', {}, host(l.site)), account: h('b', {}, l.account) })) : t('app.local')),
    l.about && h('p', { class: 'quote' }, l.own ? t('demo.words') : l.about),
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
