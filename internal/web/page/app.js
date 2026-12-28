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

const t = (en, zh) => lang === 'zh-TW' ? zh : en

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

const wrong = code => ({
  site_address: t('That is not the address of a site.', '這不是網站的網址。'),
  site_insecure: t('A site has to be reached over https.', '網站必須用 https。'),
  site_no_door: t('That site does not work with AnyOwl.', '這個網站不支援 AnyOwl。'),
  site_unreachable: t('The site cannot be reached.', '連不上這個網站。'),
  site_odd: t('The site answered in a way AnyOwl does not understand.', '網站的回答 AnyOwl 看不懂。'),
  site_code: t('The site does not know this code. Codes are good once, for a short time: get a new one there.', '網站不認得這組碼。每組碼只能用一次，而且很快過期，請回網站拿新的。'),
  site_cut: t('Unlinked at the site', '已在網站那邊斷開'),
  site_closed: t('The site closed the line; trying again', '網站關掉了連線，正在重連'),
  links_many: t('Several requests are waiting already. Answer them first.', '已經有好幾個請求在等，先處理那些。'),
  link_over: t('This request is over.', '這個請求已經結束。'),
  wish_over: t('This is over already.', '這已經結束了。'),
  app_gone: t('This app is not linked any more.', '這個 app 已經斷開。'),
  folder_relative: t('Write the whole path of the folder.', '請寫資料夾的完整路徑。'),
  folder_missing: t('There is no such folder.', '沒有這個資料夾。'),
  folder_network: t('A folder on the network cannot be given. Use one on this computer.', '不能給網路上的資料夾，請用這台電腦裡的。'),
  folder_wide: t('That is too much: an app gets one project folder, not your home folder or the whole disk.', '範圍太大了：請給單一專案的資料夾，不要給整個家目錄或整顆硬碟。'),
  folder_secret: t('Keys and sign-ins are kept there. No app gets that folder.', '那裡放著金鑰和登入資料，不能給任何 app。'),
  no_screen: t('No window can be opened on this computer. Run the command in a terminal.', '這台電腦開不了視窗，請在終端機執行指令。'),
  adapters: t('The newer adapters could not be fetched. What you have goes on working.', '抓不到新的 adapter，現有的照常使用。'),
  name: t('Give it a name.', '請取個名字。'),
  disk: t('It could not be saved. Is the disk full?', '存不進去，硬碟是不是滿了？'),
  ticket: t('That address was used already or is too old.', '這個網址用過了，或已經過期。'),
}[code] || t('That did not work. Try again.', '沒有成功，請再試一次。'))

const failed = code => ({
  ai_failed: t('The AI did not manage to answer', 'AI 沒有答成'),
  limit_used_up: t('The AI’s allowance was used up', 'AI 的用量到上限'),
  ai_too_new: t('Too new: no adapter fits this version yet', '版本太新，還沒有對應的 adapter'),
  ai_too_old: t('Too old: it cannot be held safely', '版本太舊，沒辦法安全地限制它'),
  bad_request: t('The question was not well formed', '問題的格式不對'),
  blocked: t('Held back: the text told the AI to use this computer', '擋下了：文字裡叫 AI 去動這台電腦'),
  busy: t('Too many questions at once', '同時太多問題'),
  cannot: t('This AI cannot do that', '這個 AI 做不到'),
  daily_limit: t('The app’s limit for the day was reached', 'app 今天的額度用完了'),
  share_used_up: t('The app’s share of the plan was reached', 'app 能用的方案比例到了'),
  no_ai: t('No AI could answer', '沒有 AI 能回答'),
  not_allowed: t('Not allowed: you did not give it this right', '沒有允許：你沒給它這項權限'),
  not_found: t('It asked for something that is not here', '它要的東西不在這裡'),
  not_linked: t('Not linked', '沒有連上'),
  not_signed_in: t('Nobody is signed in', '還沒登入'),
  paused: t('Paused', '暫停中'),
  stopped: t('Stopped', '已停止'),
  took_too_long: t('Took too long', '花太久了'),
}[code] || code)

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
const took = ms => ms < 950 ? t('under a second', '不到一秒') : ms < 59500 ? t(`${Math.round(ms / 1000)} s`, `${Math.round(ms / 1000)} 秒`) : t(`${Math.round(ms / 60000)} min`, `${Math.round(ms / 60000)} 分`)

async function copy(text) {
  try { await navigator.clipboard.writeText(text); say(t('Copied', '已複製')) } catch { say(t('Select it and copy it by hand.', '請自己選起來複製。'), true) }
}
const code = (text, label) => h('div', { class: 'code' }, h('code', {}, text), button(label || t('Copy', '複製'), () => copy(text), 'small'))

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
    ['no', t('No commands', '不能執行指令')],
    ['ask', t('Commands, asking me first (it may look around in the folder without)', '可以執行指令，先問我（只是在資料夾裡查看就不問）')],
    ['box', t('Commands inside a sandbox', '可以執行指令，關在沙盒裡')],
    ['yes', t('Any command, without asking', '任何指令都可以，不問我')],
  ]
  return h('div', { class: 'rights' },
    h('div', { class: 'right given' }, h('span', { class: 'mark' }, icon('check')), h('span', {}, t('Ask questions and get answers in words', '問問題、拿到文字回答'))),
    h('div', { class: 'right' }, sw(t('Search the web', '搜尋網路'), r.web, v => set(r, 'web', v))),
    local && h('div', { class: 'right folders' },
      h('div', { class: 'label' }, t('Folders', '資料夾'), !r.folders.length && h('small', {}, t('None: it sees no file of yours', '沒有給：它看不到你的任何檔案'))),
      r.folders.map((f, i) => h('div', { class: 'folder', key: f.path }, icon('folder'), h('code', { title: f.path }, '\u200e' + f.path),
        pick(f.write ? 'w' : 'r', [['r', t('Read', '只能讀')], ['w', t('Read and change', '讀和改')]], v => { f.write = v === 'w'; r.changed = true; draw() }, t('What it may do in this folder', '在這個資料夾能做什麼')),
        button(icon('x'), () => { r.folders.splice(i, 1); if (!r.folders.length) r.commands = 'no'; r.changed = true; draw() }, 'icon-button', { 'aria-label': t('Take this folder away', '拿掉這個資料夾') }))),
      h('form', { class: 'add', onsubmit: e => { e.preventDefault(); const i = e.target.elements[0]; const p = i.value.trim(); if (p && !r.folders.some(f => f.path === p)) { r.folders.push({ path: p, write: false }); r.changed = true } i.value = ''; draw() } },
        h('input', { type: 'text', spellcheck: 'false', autocapitalize: 'off', placeholder: S.system === 'windows' ? 'C:\\Users\\…\\project' : '/home/…/project', 'aria-label': t('Whole path of a folder', '資料夾的完整路徑') }), h('button', { class: 'small' }, t('Add folder', '加資料夾'))),
      r.folders.length > 0 && pick(r.commands, commands, v => set(r, 'commands', v), t('Commands', '指令')),
      r.folders.length > 0 && r.commands === 'yes' && h('p', { class: 'careful' }, t('A command can reach everything you can, not only this folder. Choose this only for a program you trust as much as yourself.', '指令碰得到你碰得到的一切，不只這個資料夾。只有像信任自己一樣信任這個程式時才選。')),
      r.folders.length > 0 && r.commands === 'box' && h('p', { class: 'note' }, apart.length ? t(`A sandbox keeps commands from changing anything outside the folder. With ${apart.join(' and ')} they can still read every file you can.`, `沙盒讓指令改不到資料夾以外的東西。但 ${apart.join('、')} 的沙盒仍然讀得到你所有的檔案。`) : t('A sandbox keeps commands in the folder.', '沙盒把指令關在這個資料夾裡。'))),
    h('div', { class: 'right limits' },
      h('label', {}, h('span', {}, t('Questions a day', '一天幾個問題')), h('input', { type: 'number', min: 1, max: 100000, value: r.most, oninput: e => { r.most = e.target.value; r.changed = true; draw() } })),
      h('label', { class: 'answers' }, h('span', {}, t('Answered by', '由誰回答')),
        pick(r.ai || '', [['', t('The first of my AIs that can', '我的 AI 裡第一個做得到的')], ...S.ai.filter(a => yours(a) || a.id === r.ai).map(a => [a.id, a.name])], v => { r.ai = v; r.model = ''; r.changed = true; draw() })),
      !finer && button([icon('down'), t('More limits', '更多上限')], () => { unfolded.add('limits ' + key); draw() }, 'quiet small finer')),
    finer && h('div', { class: 'right limits' },
      h('label', {}, h('span', {}, t('Stop when my plan is used to', '我的方案用到多少就停')), pick(String(r.share || 0), [['0', t('no limit', '不限制')], ...[90, 75, 50, 25, 10].map(n => [String(n), n + '%'])], v => set(r, 'share', Number(v)))),
      h('label', {}, h('span', {}, t('Tokens a day', '一天幾個 token')), h('input', { type: 'number', min: 0, step: 10000, placeholder: t('no limit', '不限制'), value: r.tokens || '', oninput: e => { r.tokens = e.target.value; r.changed = true; draw() } })),
      Number(r.share) > 0 && !tells && h('p', { class: 'note wide' }, t(`${answers.map(a => a.name).join(', ') || t('No AI here', '')} does not say how much of the plan is used, so this limit cannot hold there.`, `${answers.map(a => a.name).join('、') || '這裡的 AI'} 不會說方案用了多少，所以這個上限在那裡沒有作用。`))),
    r.ai && r.model !== undefined && (S.ai.find(a => a.id === r.ai)?.state.models || []).length > 0 && h('div', { class: 'right' }, h('label', { class: 'answers' }, h('span', {}, t('Model', '模型')),
      pick(r.model || '', [['', t('As the app or the AI chooses', '由 app 或 AI 決定')], ...S.ai.find(a => a.id === r.ai).state.models.map(m => [m.id, m.name])], v => set(r, 'model', v)))))
}

const tag = check => h('div', { class: 'tag' }, h('span', { class: 'hole', 'aria-hidden': 'true' }), h('small', {}, t('code', '核對碼')), h('b', {}, check))

function linkCard(l) {
  const r = rightsOf(l.id, wanted(l)), site = l.kind === 'site', more = l.more
  const answer = async yes => {
    await call('POST', '/ui/links/' + l.id, yes ? { yes: true, ai: r.ai, rights: plain(r), replace: l.same && r.beside ? '' : l.same || '' } : { yes: false })
    draft.delete(l.id)
    if (yes) say(t(`${l.app} is linked`, `${l.app} 連上了`))
  }
  return h('section', { class: 'card ask', key: l.id, 'aria-label': l.app },
    l.check && tag(l.check),
    h('div', { class: 'body' },
      h('h2', {}, more ? t(`${l.app} asks for more`, `${l.app} 想要更多權限`) : t(`${l.app} wants to use your AI`, `${l.app} 想用你的 AI`)),
      h('p', { class: 'from' }, icon(site ? 'site' : 'local'), site ? [h('b', {}, host(l.site)), t(' · signed in there as ', '，登入的帳號是 '), h('b', {}, l.account)] : t('A program on this computer', '這台電腦上的程式')),
      l.about && h('p', { class: 'quote' }, l.about),
      l.check && h('p', { class: 'same' }, t(`${l.app} must be showing the same code. If it does not, say no.`, `${l.app} 那邊要顯示同一組碼。如果不一樣，請拒絕。`)),
      h('h3', {}, t('What it may do', '它可以做什麼')),
      more && h('p', { class: 'note' }, t('This is what it has now, with what it asks for added. Your limits stay as they are.', '下面是它現在有的，加上它這次想要的。你設的上限不變。')),
      (l.needs || {}).daily > r.most && h('p', { class: 'note' }, t(`It would like ${number(l.needs.daily)} questions a day.`, `它想要一天 ${number(l.needs.daily)} 個問題。`)),
      rightsForm(l.id, r, l.kind),
      l.same && h('div', { class: 'right' }, sw(t(`Take the place of the ${l.app} that is linked already`, `取代已經連結的那個 ${l.app}`), !r.beside, v => { r.beside = !v; draw() }, t('The old one can ask nothing any more. Switch this off when they are two programs.', '舊的就不能再問了。如果是兩個不同的程式，請關掉這一項。'))),
      h('div', { class: 'actions' },
        yesButton(l.id, soon => soon ? button(more ? t('Allow this', '允許') : t('Allow', '允許'), null, 'main', { disabled: true }) : pressing(l.id, more ? t('Allow this', '允許') : t('Allow', '允許'), () => answer(true), 'main')),
        button(t('No', '拒絕'), () => act(l.id, () => answer(false))))))
}

function wishCard(w) {
  const app = S.apps.find(a => a.id === w.app)
  const give = (yes, all) => act(w.id, () => call('POST', '/ui/wishes/' + w.id, { yes, all: !!all }))
  return h('section', { class: 'card ask wish', key: w.id },
    h('div', { class: 'body' },
      h('h2', {}, t(`May ${nameOf(S.going.find(g => g.id === w.run)?.ai || '')} do this for ${app ? app.name : ''}?`, `可以讓 ${nameOf(S.going.find(g => g.id === w.run)?.ai || '')} 替 ${app ? app.name : ''} 做這件事嗎？`)),
      h('p', { class: 'from' }, icon('folder'), h('code', {}, w.folder)),
      h('h3', {}, w.tool),
      h('pre', { class: 'whole-text', tabindex: 0 }, w.what || w.tool),
      yesButton(w.id, soon => h('div', { class: 'actions' }, button(t('Yes, this once', '可以，這一次'), () => give(true), 'main', { disabled: soon }), button(t('Yes to everything in this question', '這個問題裡的都可以'), () => give(true, true), 'plain', { disabled: soon }), button(t('No', '不行'), () => give(false))))))
}

// Apps

function appRow(a) {
  const now = S.going.filter(g => g.app === a.id), on = unfolded.has(a.id), site = a.kind === 'site', cut = a.line && a.line.trouble === 'site_cut'
  let state, kind
  if (a.paused || S.settings.paused) state = t('Paused', '暫停中'), kind = 'off'
  else if (now.length) state = t('Being answered now', '正在回答'), kind = 'busy'
  else if (site && !a.line.on) state = a.line.trouble ? wrong(a.line.trouble) : t('Connecting', '連線中'), kind = cut ? 'bad' : 'wait'
  else state = site ? t('Connected', '已連線') : t('Linked', '已連上'), kind = 'good'
  return h('li', { class: 'row' + (on ? ' on' : ''), key: a.id },
    h('button', { class: 'head', 'aria-expanded': String(on), onclick: () => { on ? (unfolded.delete(a.id), draft.delete(a.id)) : unfolded.add(a.id); draw() } },
      h('span', { class: 'face' }, [...a.name][0]?.toUpperCase()),
      h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, site ? `${host(a.site)} · ${a.account}` : t('Program on this computer', '這台電腦上的程式'))),
      h('span', { class: 'state' }, dot(kind), state),
      h('span', { class: 'count' }, h('b', {}, number(a.today)), h('small', {}, t(` of ${number(a.rights.most)} today`, ` / 今天 ${number(a.rights.most)}`))),
      icon(on ? 'up' : 'down')),
    now.map(g => h('div', { class: 'now', key: g.id }, h('span', { class: 'spin', 'aria-hidden': 'true' }), h('span', { class: 'title' }, g.title || t('A private question', '私密的問題')), g.ai && h('small', {}, nameOf(g.ai)), button(t('Stop', '停止'), () => act(g.id, () => call('POST', '/ui/stop', { app: a.id, id: g.id })), 'small'))),
    on && appMore(a, now))
}

function appMore(a) {
  const r = rightsOf(a.id, { ...a.rights, folders: a.rights.folders || [], share: a.rights.share || 0, tokens: a.rights.tokens || 0, ai: a.ai || '', model: a.model || '' })
  return h('div', { class: 'more' },
    a.about && h('p', { class: 'quote' }, a.about),
    rightsForm(a.id, r, a.kind),
    h('div', { class: 'actions' },
      r.changed && pressing('save ' + a.id, t('Save', '儲存'), async () => {
        await call('PATCH', '/ui/apps/' + a.id, { ai: r.ai, model: r.model, rights: plain(r) })
        draft.delete(a.id)
        say(t('Saved', '已儲存'))
      }, 'main'),
      r.changed && button(t('Undo', '復原'), () => { draft.delete(a.id); draw() }),
      button(a.paused ? t('Go on', '恢復') : t('Pause', '暫停'), () => act('pause ' + a.id, () => call('PATCH', '/ui/apps/' + a.id, { paused: !a.paused }))),
      button(t('Unlink', '斷開'), () => ask({
        title: t(`Unlink ${a.name}?`, `要斷開 ${a.name} 嗎？`),
        words: t('It can ask nothing any more, and what is being answered stops. To use it again you link it anew.', '它不能再問任何事，正在回答的也會停下來。之後要用得重新連結。'),
        yes: t('Unlink', '斷開'), kind: 'danger', act: () => call('DELETE', '/ui/apps/' + a.id),
      }), 'quiet danger')))
}

function linkApp() {
  let site = '', key = ''
  dialog = () => h('div', {},
    h('h2', {}, t('Link an app', '連結一個 app')),
    h('h3', {}, icon('site'), t('A website', '網站')),
    h('p', {}, t('Press the AnyOwl button there, or type in what it shows you.', '在網站上按「AnyOwl」按鈕，或把它顯示的資料填進來。')),
    h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const f = e.target.elements; knock(f.site.value, f.code.value) } },
      h('label', {}, h('span', {}, t('Address of the site', '網站網址')), h('input', { name: 'site', type: 'text', required: true, spellcheck: 'false', autocapitalize: 'off', placeholder: 'your.site', ready: el => setTimeout(() => el.focus(), 30) })),
      h('label', {}, h('span', {}, t('Code', '連結碼')), h('input', { name: 'code', type: 'text', required: true, spellcheck: 'false', autocomplete: 'off', class: 'mono' })),
      h('button', { class: 'main', disabled: busy.has('knock') }, t('Go on', '下一步'))),
    h('h3', {}, icon('local'), t('A program on this computer', '這台電腦上的程式')),
    h('p', {}, t('Nothing to do here: start the program. It asks, and the request shows up on this page.', '這裡不用做什麼，直接打開那個程式。它會來問，請求會出現在這一頁。')),
    h('h3', {}, icon('key'), t('A program that wants an OpenAI address and key', '要填 OpenAI 網址和 key 的程式')),
    h('p', {}, t('Give the program a name. You get an address and a key to paste into its settings.', '替它取個名字，你會拿到網址和 key，貼進它的設定。')),
    h('form', { class: 'two', onsubmit: e => { e.preventDefault(); newKey(e.target.elements.name.value) } },
      h('label', {}, h('span', {}, t('Name', '名字')), h('input', { name: 'name', type: 'text', required: true })),
      h('button', { disabled: busy.has('newkey') }, t('Make a key', '產生 key'))))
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
    h('h2', {}, t(`Paste these into ${secret.name}`, `把這兩個貼進 ${secret.name}`)),
    h('p', {}, t('The key is shown only now. It works on this computer alone.', 'key 只顯示這一次，而且只在這台電腦上有用。')),
    h('h3', {}, t('Address (base URL)', '網址（base URL）')), code(`http://127.0.0.1:${S.port}/openai/v1`),
    h('h3', {}, 'Key'), code(secret.token),
    h('h3', {}, t('Model', '模型')), code('default'),
    h('p', { class: 'note' }, t('“default” leaves the choice to you, on this page.', '「default」表示用哪個 AI 由你在這一頁決定。')),
    h('div', { class: 'actions' }, button(t('Done', '好了'), shut, 'main')))
})

// cameCard is for a link that any page could have opened: nothing is called before the person has seen where to.
const cameCard = () => h('section', { class: 'card ask', key: 'came' }, tag(came.code.slice(0, 4).toUpperCase()),
  h('div', { class: 'body' }, h('h2', {}, t(`Link ${host(came.site)}?`, `要連結 ${host(came.site)} 嗎？`)),
    h('p', { class: 'same' }, t('Go on only if you came from there just now, and it shows the same code.', '你剛剛就是從那裡過來、而且它顯示同一組碼，才繼續。')),
    h('div', { class: 'actions' }, button(t('Go on', '下一步'), () => knock(came.site, came.code), 'main', { disabled: busy.has('knock') }), button(t('No', '拒絕'), () => { came = null; draw() }))))

function apps() {
  const none = !S.apps.length, can = S.ai.filter(ready)
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, t('Apps', 'Apps')), button(t('Link an app', '連結 app'), linkApp, 'main')),
    none ? h('section', { class: 'card first' },
      h('h2', {}, t('Lend your AI to your apps, and nothing else', '把你的 AI 借給 app 用，其他什麼都不給')),
      h('p', { class: 'note' }, t('An app gets answers in words. It sees no file, no key and no sign-in of yours, unless you give it a folder yourself.', 'app 拿到的只有文字回答。你的檔案、key 和登入它都看不到，除非你自己給它某個資料夾。')),
      h('ol', {},
        h('li', { class: can.length ? 'done' : '' }, h('b', {}, t('An AI that is ready', '一個準備好的 AI')), h('span', {}, can.length ? can.map(a => a.name).join(t(', ', '、')) : S.ai.every(a => a.looked) ? t('None yet.', '還沒有。') : t('Looking…', '正在找…')), !can.length && button(t('Set one up', '去設定'), () => go('ai'), 'main')),
        h('li', {}, h('b', {}, t('An app that asks', '一個會來問的 app')), h('span', {}, t('Press “AnyOwl” on a site, or start a program that knows it.', '在網站上按「AnyOwl」，或打開支援它的程式。')), button(t('Link an app', '連結 app'), linkApp)),
        h('li', {}, h('b', {}, t('No app yet?', '手邊沒有 app？')), h('span', {}, t('Try the small chat that comes along. Run this in a terminal:', '試試內附的小聊天網站，在終端機執行：')), code('anyowl demo')))) :
      h('ul', { class: 'rows' }, S.apps.map(appRow)),
    !none && h('p', { class: 'foot' }, t('Unlinking or pausing stops an app at once.', '斷開或暫停會讓 app 立刻停下來。')))
}

// AI

const ways = { subscription: t => t('Your plan', '你的方案'), key: t => t('API key', 'API key'), local: t => t('On your computer', '在你的電腦上') }
const kindOf = k => ({ five_hour: t('5 hours', '5 小時'), seven_day: t('week', '一週'), seven_day_opus: t('week, Opus', '一週（Opus）'), seven_day_sonnet: t('week, Sonnet', '一週（Sonnet）') }[k] || String(k).replaceAll('_', ' '))

function aiState(a) {
  const s = a.state
  if (!a.looked) return ['wait', t('Looking…', '正在看…')]
  if (a.off) return ['off', t('Switched off', '已關閉')]
  if (s.trouble) return ['bad', failed(s.trouble.code)]
  if (a.way === 'key' && !a.hasKey) return ['off', t('No key yet', '還沒有 key')]
  if (!s.found) return ['off', a.way === 'local' ? t('Not running', '沒有在執行') : t('Not on this computer', '這台電腦沒有')]
  if (!s.signedIn) return ['wait', a.way === 'local' ? t('No model yet', '還沒有模型') : t('Not signed in', '還沒登入')]
  return ['good', t('Ready', '可以用')]
}

function inWindow(a, what) {
  const command = what === 'signin' ? a.signIn : a.install
  const title = what === 'signin' ? t(`Sign in to ${a.name}`, `登入 ${a.name}`) : a.state.found ? t(`Update ${a.name}`, `更新 ${a.name}`) : t(`Install ${a.name}`, `安裝 ${a.name}`)
  dialog = () => {
    const now = S.ai.find(x => x.id === a.id)
    const over = what === 'signin' ? now.state.signedIn : now.state.found && !now.state.trouble
    if (over) return h('div', {}, h('h2', {}, title), h('p', { class: 'well' }, icon('check'), what === 'signin' ? t(`You are signed in. ${a.name} is ready.`, `已經登入，${a.name} 可以用了。`) : t(`${a.name} ${now.state.version || ''} is here.`, `${a.name} ${now.state.version || ''} 裝好了。`)),
      h('div', { class: 'actions' }, what === 'install' && !now.state.signedIn && now.signIn ? button(t('Now sign in', '接著登入'), () => inWindow(now, 'signin'), 'main') : button(t('Done', '好了'), shut, 'main')))
    return h('div', {}, h('h2', {}, title),
      h('p', {}, what === 'signin' ? [t(`${a.name} asks for it itself, in a window of its own. AnyOwl never sees your password or sign-in.`, `由 ${a.name} 自己在它的視窗裡處理，AnyOwl 看不到你的密碼和登入資料。`), now.state.apart && t(` ${a.name} sends your own notes along with every question. So that no app gets them, it is signed in once more for AnyOwl alone; your own sign-in stays as it is.`, `${a.name} 每次都會附上你寫給它的個人說明。為了不讓 app 拿到，這裡要替 AnyOwl 另外登入一次；你原本的登入不受影響。`)] : t(`This is ${a.company}’s own installer, from ${a.company}’s own address:`, `這是 ${a.company} 官方的安裝指令，從官方網址下載：`)),
      code(command),
      S.screen ? h('p', { class: 'note' }, t('A window opens and runs it before your eyes. This page follows by itself.', '會開一個視窗，在你眼前執行。這一頁會自己跟上。')) : h('p', { class: 'note' }, t('This computer has no screen: run it in your terminal there. This page follows by itself.', '這台電腦沒有螢幕，請在它的終端機執行。這一頁會自己跟上。')),
      h('div', { class: 'actions' }, S.screen && pressing('window', what === 'signin' ? t('Open the window', '打開視窗') : t('Run it now', '現在執行'), async () => { await call('POST', `/ui/ai/${a.id}/terminal`, { what }); say(t('A window was opened.', '視窗打開了。')) }, 'main'),
        pressing('look', t('Look again', '再看一次'), () => call('POST', `/ui/ai/${a.id}/look`)), button(t('Close', '關閉'), shut)))
  }
  draw()
}

const rules = a => h('p', { class: 'quote' + (a.terms.clear ? '' : ' unclear') }, lang === 'zh-TW' && a.terms.saysZh || a.terms.says, ' ', away_(t('Read the rules', '看原文'), a.terms.url))

function keyFor(a) {
  dialog = () => {
    const now = S.ai.find(x => x.id === a.id), s = now.state
    return h('div', {}, h('h2', {}, a.hasKey ? t(`Another key for ${a.name}`, `換一把 ${a.name} 的 key`) : a.place && a.id === 'own' ? t('Add a service by its address', '用網址加上一家服務') : t(`Add ${a.name}`, `加上 ${a.name}`)),
      h('p', {}, a.keyPage ? [t('You make the key at ', '到 '), away_(host(a.keyPage), a.keyPage), t('. ', ' 產生。')] : null, t('It is kept on this computer and sent to this service alone, which charges you for each question.', 'key 只存在這台電腦，只會送給這家服務，由它向你收每個問題的費用。')),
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
          say(t(`${a.name} is ready`, `${a.name} 可以用了`))
        })
      } },
        a.place && h('label', {}, h('span', {}, t('Address of your own', '你自己的網址')), h('input', { name: 'address', type: 'url', required: true, spellcheck: 'false', class: 'mono', placeholder: a.place, value: a.address || '' })),
        h('label', {}, h('span', {}, 'Key'), h('input', { name: 'key', type: 'password', required: true, autocomplete: 'off', class: 'mono', ready: el => setTimeout(() => el.focus(), 30) })),
        now.hasKey && s.trouble && h('p', { class: 'careful' }, s.trouble.words),
        h('div', { class: 'actions' }, h('button', { class: 'main', disabled: busy.has('key') }, busy.has('key') && h('span', { class: 'spin' }), t('Save and check', '儲存並檢查')))))
  }
  draw()
}

// localFor is for a program that runs open models here: how it is started is its own matter.
function localFor(a) {
  const there = async () => {
    await call('PATCH', '/ui/ai/' + a.id, { address: document.querySelector('dialog [name=at]').value })
    S = await call('GET', '/ui/state?rev=-1')
    const n = S.ai.find(x => x.id === a.id).state
    if (!n.found) say(t('Nothing answers there.', '那裡沒有人回應。') + (n.trouble ? ' ' + n.trouble.words : ''), true)
  }
  dialog = () => {
    const now = S.ai.find(x => x.id === a.id)
    if (now.state.found) return h('div', {}, h('h2', {}, a.name), h('p', { class: 'well' }, icon('check'), now.state.models.length ? t(`${a.name} is here, with ${now.state.models.length} models.`, `找到 ${a.name} 了，有 ${now.state.models.length} 個模型。`) : t(`${a.name} is here, but has no model yet. Get one with it.`, `找到 ${a.name} 了，但還沒有模型，請用它下載一個。`)), h('div', { class: 'actions' }, button(t('Done', '好了'), shut, 'main')))
    return h('div', {}, h('h2', {}, a.name), rules(a),
      h('p', {}, t('Start it, with a model loaded. AnyOwl looks for it at ', '先啟動它並載入模型。AnyOwl 會到這裡找它：'), h('code', {}, now.address), t('. ', '。'), away_(t('How to start it', '怎麼啟動'), a.official)),
      a.install && button(t('Not installed yet?', '還沒安裝？'), () => inWindow(a, 'install'), 'small'),
      h('form', { class: 'two', onsubmit: e => { e.preventDefault(); act('at', there) } },
        h('label', {}, h('span', {}, t('Another address', '換一個網址')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', value: now.address })), pressing('at', t('Look there', '去那裡找'), there, 'main')))
  }
  draw()
}

function step(a) {
  const s = a.state
  if (!a.looked || a.off) return null
  if (a.way === 'key' && !a.hasKey) return button(t('Add a key', '加上 key'), () => keyFor(a))
  if (s.trouble && s.trouble.code === 'not_signed_in' && a.way === 'key') return button(t('Another key', '換一把 key'), () => keyFor(a))
  if (s.trouble && s.trouble.code === 'ai_too_old' && a.install) return button(t('Update', '更新'), () => inWindow(a, 'install'))
  if (!s.found && a.install) return button(t('Install', '安裝'), () => inWindow(a, 'install'))
  if (s.found && !s.signedIn && !s.trouble && a.signIn) return button(t('Sign in', '登入'), () => inWindow(a, 'signin'), 'main')
  return null
}

function aiRow(a, i, all) {
  const [kind, words] = aiState(a), on = unfolded.has(a.id), s = a.state
  const move = by => { const ids = all.map(x => x.id); ids.splice(i, 1); ids.splice(i + by, 0, a.id); act('order', () => call('PATCH', '/ui/settings', { order: ids })) }
  return h('li', { class: 'row ai' + (on ? ' on' : ''), key: a.id },
    h('div', { class: 'line' },
      h('span', { class: 'place' }, all.length > 1 && [button(icon('up'), () => move(-1), 'icon-button', { disabled: i === 0, 'aria-label': t('Earlier', '往前') }), button(icon('down'), () => move(1), 'icon-button', { disabled: i === all.length - 1, 'aria-label': t('Later', '往後') })]),
      h('button', { class: 'head', 'aria-expanded': String(on), onclick: () => { on ? unfolded.delete(a.id) : unfolded.add(a.id); draw() } },
        h('span', { class: 'who' }, h('b', {}, a.name), h('small', {}, [ways[a.way](t), s.version].filter(Boolean).join(' · '))),
        h('span', { class: 'state' }, dot(kind), words), icon(on ? 'up' : 'down')),
      step(a)),
    a.plans.filter(p => p.used >= 0).length > 0 && h('div', { class: 'plans' }, a.plans.filter(p => p.used >= 0).map(p => h('div', { class: 'plan' }, h('span', {}, kindOf(p.kind)), h('span', { class: 'bar' + (p.used >= .9 ? ' full' : ''), fill: Math.min(100, p.used * 100) + '%' }), h('b', {}, Math.round(p.used * 100) + '%'), new Date(p.resets) > new Date() && h('small', {}, t('anew ', '重算：'), when(p.resets))))),
    on && aiMore(a))
}

function aiMore(a) {
  const s = a.state, can = a.can, last = tried.get(a.id)
  const cans = [can.stream && t('words as they are written', '邊寫邊送'), can.images && t('images', '看圖'), can.web && t('web search', '搜尋網路'), can.folders && t('folders', '資料夾'), can.continue && t('conversations', '接著聊')].filter(Boolean)
  return h('div', { class: 'more' },
    s.trouble && h('p', { class: 'careful' }, s.trouble.words),
    h('dl', {},
      s.version && [h('dt', {}, t('Version', '版本')), h('dd', {}, s.version, s.fit !== 'none' && h('small', {}, s.fit === 'tested' ? t(` adapter v${s.adapter}, tested with this version`, ` adapter v${s.adapter}，這個版本測過`) : t(` adapter v${s.adapter}, newer than tested; it passed the check`, ` adapter v${s.adapter}，比測過的新，自我檢查通過`)))],
      s.path && a.way !== 'key' && [h('dt', {}, t('Where', '位置')), h('dd', {}, (s.copies || []).length > 1 ? pick(s.path, s.copies.map(c => [c.path, `${c.path}  ${c.version}`]), path => act('path', () => call('PATCH', '/ui/ai/' + a.id, { path })), t('Which copy', '用哪一份')) : h('code', {}, s.path))],
      h('dt', {}, t('Can do', '能做的')), h('dd', {}, cans.join(t(', ', '、'))),
      s.models.length > 0 && a.way !== 'subscription' ? [h('dt', {}, t('Model', '模型')), h('dd', {}, pick(a.model, [['', s.usual ? t(`${s.usual} (chosen by AnyOwl)`, `${s.usual}（AnyOwl 選的）`) : t('Its own choice', '由它自己決定')], ...s.models.map(m => [m.id, m.name])], v => act('model', () => call('PATCH', '/ui/ai/' + a.id, { model: v })), t('The model that is used when an app asks for none', 'app 沒指定時用的模型')))] : s.models.length > 0 && [h('dt', {}, t('Models', '模型')), h('dd', {}, s.models.slice(0, 12).map(m => m.name).join(t(', ', '、')), s.models.length > 12 && t(` and ${s.models.length - 12} more`, `，還有 ${s.models.length - 12} 個`))],
      h('dt', {}, t('Rules', '規定')), h('dd', { class: a.terms.clear ? '' : 'unclear' }, lang === 'zh-TW' && a.terms.saysZh || a.terms.says, ' ', away_(t('Read them', '看原文'), a.terms.url)),
      h('dt', {}, t('Reached by', '管道')), h('dd', {}, a.way === 'subscription' ? t(`${a.company}’s own program, unchanged`, `${a.company} 官方的程式，原封不動`) : a.id === 'own' ? t('The address you gave', '你填的網址') : a.way === 'key' ? t(`${a.company}’s official API`, `${a.company} 官方 API`) : t('The program’s own address on this computer', '這個程式在本機開的網址'), ' ', away_(t('Documentation', '官方文件'), a.official)),
      a.tried !== 'real' && [h('dt', {}, t('Tried', '測試')), h('dd', {}, a.tried === 'stand-in' ? t('With the real program and a stand-in for the AI; not yet with a real account.', '用真的程式加上假的 AI 測過，還沒用真帳號試過。') : t('Not yet with a real account.', '還沒用真帳號試過。'))]),
    (a.way === 'local' || a.place) && h('form', { class: 'two', onsubmit: e => { e.preventDefault(); const v = e.target.elements.at.value; act('at', () => call('PATCH', '/ui/ai/' + a.id, { address: v })) } }, h('label', {}, h('span', {}, t('Address', '網址')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', value: a.address })), h('button', { class: 'small' }, t('Save', '儲存'))),
    last && h('p', { class: last.code ? 'careful' : 'well' }, last.code ? [failed(last.code), last.said && h('small', {}, last.said)] : [icon('check'), h('span', {}, `“${last.text}”`, h('small', {}, [last.model, took(last.ms)].filter(Boolean).join(' · ')))]),
    h('div', { class: 'actions' },
      ready(a) && pressing('try ' + a.id, busy.has('try ' + a.id) ? t('Asking…', '正在問…') : t('Test it: say hello', '測試：說聲哈囉'), async () => { tried.delete(a.id); tried.set(a.id, await call('POST', `/ui/ai/${a.id}/try`)) }),
      pressing('look ' + a.id, t('Look again', '再看一次'), () => call('POST', `/ui/ai/${a.id}/look`)),
      a.way === 'key' && a.hasKey && button(t('Another key', '換一把 key'), () => keyFor(a)),
      a.way === 'key' && a.hasKey && button(t('Take the key away', '拿掉 key'), () => act('nokey', () => call('PATCH', '/ui/ai/' + a.id, { key: '' })), 'quiet danger'),
      yours(a) && button(a.off ? t('Switch on', '打開') : t('Switch off', '關閉'), () => act('off', () => call('PATCH', '/ui/ai/' + a.id, { off: !a.off })), 'quiet')))
}

function ais() {
  const mine = S.ai.filter(yours), rest = S.ai.filter(a => !yours(a))
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, 'AI')),
    mine.length > 0 && h('p', { class: 'lead' }, t('An app is answered by the first of these that is ready and can do what it asks, unless you chose one for it.', 'app 會由下面第一個可以用、又做得到的來回答，除非你替它指定了。')),
    mine.length > 0 && h('ul', { class: 'rows' }, mine.map(aiRow)),
    mine.length > 1 && h('div', { class: 'card slim' }, sw(t('When one is used up, go on with the next', '一個用完了，就換下一個'), S.settings.moveOn, v => act('moveOn', () => call('PATCH', '/ui/settings', { moveOn: v })), t('Off: the app is told that the limit is reached. The next one may be an API key that costs money.', '關著的時候，app 會收到「用量到上限」。下一個可能是要付費的 API key。'))),
    S.adapters.can && h('div', { class: 'card slim' }, sw(t('Look for newer adapters every day', '每天看看有沒有新的 adapter'), !S.settings.noFetch, v => act('noFetch', () => call('PATCH', '/ui/settings', { noFetch: !v })),
      S.adapters.serial ? t(`In use: those of ${S.adapters.made}. They are signed and hold no code.`, `目前用的是 ${S.adapters.made} 的版本。都有簽章，裡面沒有程式碼。`) : t('In use: those that came with this AnyOwl.', '目前用的是這個版本內附的。')),
      h('div', { class: 'actions' }, pressing('newer', t('Look now', '現在看'), async () => { const v = await call('POST', '/ui/adapters', {}); say(v.new ? t('Newer adapters are in use.', '換成新的 adapter 了。') : t('There are none newer.', '已經是最新的。')) }, 'small'),
        S.adapters.serial > 0 && pressing('back', t('Go back to those that came along', '換回內附的'), () => call('POST', '/ui/adapters', { back: true }), 'small quiet'))),
    ['subscription', 'local', 'key'].map(w => {
      const some = rest.filter(a => a.way === w).sort((a, b) => (a.id === 'own') - (b.id === 'own'))
      return some.length > 0 && h('div', { key: w }, h('h2', { class: 'group' }, w === 'subscription' ? t('With a plan you pay for already', '用你已經付費的方案') : w === 'local' ? t('Open models on your own computer', '在自己電腦上跑的開源模型') : t('With an API key', '用 API key')),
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
      h('span', { class: 'who' }, h('b', {}, d.title || t('A private question', '私密的問題')), h('small', {}, [d.name, d.ai && nameOf(d.ai), (d.in || d.out) && `${number((d.in || 0) + (d.out || 0))} token${t('s', '')}`, d.code && failed(d.code), d.times > 1 && t(`${number(d.times)} times`, `${number(d.times)} 次`)].filter(Boolean).join(' · '))),
      h('span', { class: 'count' }, h('small', {}, when(d.at)), h('small', {}, took(d.ms)))),
    on && h('div', { class: 'more' },
      d.folder && h('p', { class: 'from' }, icon('folder'), h('code', {}, d.folder)),
      d.text && [h('h3', {}, t('Asked', '問')), h('pre', {}, d.text)],
      (d.did || []).length > 0 && [h('h3', {}, t('Did', '做了')), h('ul', { class: 'did' }, d.did.map(x => h('li', { class: x.ok ? '' : 'no' }, h('b', {}, x.tool), ' ', h('code', {}, x.what))))],
      d.answer && [h('h3', {}, t('Answered', '答')), h('pre', {}, d.answer)],
      d.code && h('p', { class: 'careful' }, failed(d.code), d.said && h('small', {}, d.said)),
      !d.text && !d.answer && !d.code && h('p', { class: 'note' }, t('The words were not kept.', '沒有保留內容。'))))
}

function log() {
  return h('div', {},
    h('div', { class: 'top' }, h('h1', {}, t('History', '紀錄')), past && past.length > 0 && button(t('Clear', '清空'), () => ask({ title: t('Clear the history?', '要清空紀錄嗎？'), words: t('It is deleted from this computer.', '會從這台電腦刪掉。'), yes: t('Clear', '清空'), kind: 'danger', act: async () => { await call('DELETE', '/ui/log'); past = [] } }))),
    h('p', { class: 'lead' }, t('What every app asked, and what the AI did for it. Kept on this computer for 14 days.', '每個 app 問了什麼、AI 替它做了什麼。只留在這台電腦，保存 14 天。')),
    past === null ? h('p', { class: 'note' }, '…') : past.length ? h('ul', { class: 'rows' }, past.map(logRow)) : h('section', { class: 'card empty' }, t('Nothing was asked yet.', '還沒有人問過問題。')),
    h('div', { class: 'card slim' }, sw(t('Leave the words out', '不要保留內容'), S.settings.noWords, v => act('noWords', () => call('PATCH', '/ui/settings', { noWords: v })), t('Only when, which app and which AI is kept from then on.', '之後只記時間、哪個 app、哪個 AI。'))))
}

// The whole

const shut = () => { dialog = null; secret = null; draw() }
function ask(q) {
  dialog = () => h('div', {}, h('h2', {}, q.title), h('p', {}, q.words), h('div', { class: 'actions' }, button(q.yes, () => act('ask', async () => { await q.act(); dialog = null }), q.kind || 'main'), button(t('Keep it', '不要'), shut)))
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
  if (barred && elsewhere) return h('main', { class: 'alone' }, h('section', { class: 'card' }, h('h1', {}, 'AnyOwl'), h('p', { class: 'well' }, icon('check'), t('This page has opened anew in your usual browser. Go on there; you can close this one.', '這一頁已在你平常用的瀏覽器重新打開，請到那邊繼續，這一頁可以關掉。')), languages()))
  if (barred) return h('main', { class: 'alone' }, h('section', { class: 'card' }, h('h1', {}, 'AnyOwl'), h('p', {}, t('This browser is not known here yet. Run this on the computer that AnyOwl runs on:', '這個瀏覽器還沒被認得。在執行 AnyOwl 的那台電腦上執行：')), code('anyowl'), h('p', { class: 'note' }, t('It opens this page and lets this browser in. That way no other program or website can use the page.', '它會打開這一頁，並讓這個瀏覽器進來。這樣別的程式和網站就用不了這一頁。')), languages()))
  if (!S) return h('main', { class: 'alone' }, h('p', { class: 'note' }, away ? t('AnyOwl is not running. Start it with: anyowl', 'AnyOwl 沒有在執行。用這個指令啟動：anyowl') : '…'))
  const waits = S.links.length + S.wishes.length + (came ? 1 : 0)
  document.title = (waits ? `(${waits}) ` : '') + 'AnyOwl'
  const tab = (id, words) => h('button', { class: view === id ? 'here' : '', 'aria-current': view === id ? 'page' : undefined, onclick: () => go(id) }, icon(id, id !== 'log'), h('span', {}, words))
  return h('div', { class: 'whole' },
    h('header', {}, h('div', { class: 'in' },
      h('a', { class: 'mark', href: '#', onclick: e => { e.preventDefault(); go('apps') } }, h('span', { class: 'logo', 'aria-hidden': 'true' }), 'AnyOwl'),
      h('nav', {}, tab('apps', 'Apps'), tab('ai', 'AI'), tab('log', t('History', '紀錄'))),
      h('div', { class: 'end' }, languages(), pressing('all', S.settings.paused ? t('Go on', '恢復') : t('Pause all', '全部暫停'), () => call('PATCH', '/ui/settings', { paused: !S.settings.paused }), S.settings.paused ? 'main small' : 'small')))),
    h('main', {},
      away && h('p', { class: 'strip bad' }, t('AnyOwl does not answer. Start it again with: anyowl', 'AnyOwl 沒有回應。用這個指令重新啟動：anyowl')),
      S.settings.paused && h('p', { class: 'strip' }, t('Everything is paused. No app is answered.', '全部暫停中，任何 app 都不會得到回答。')),
      S.mended && h('p', { class: 'strip' }, t('The settings could not be read, so the last good copy is in use and everything was paused. Look through your apps, then go on. The broken file: ', '設定檔讀不出來，現在用的是上一份好的，並先全部暫停。請看過你的 app 再按恢復。壞掉的檔案：'), h('code', {}, S.mended)),
      h('div', { class: 'waits', 'aria-live': 'polite' }, S.wishes.map(wishCard), came && cameCard(), S.links.map(linkCard)),
      view === 'ai' ? ais() : view === 'log' ? log() : apps(),
      h('footer', {}, `AnyOwl ${S.version}`, button(t('Shut out other browsers', '讓其他瀏覽器都登出'), () => act('others', async () => { await call('DELETE', '/ui/browsers'); say(t('Only this browser can open the page now.', '現在只有這個瀏覽器進得來。')) }), 'quiet small'))),
    h('dialog', { onclose: () => { if (dialog) shut() }, onclick: e => { if (e.target.tagName === 'DIALOG') shut() } }, dialog && h('div', { class: 'sheet' }, button(icon('x'), shut, 'icon-button shut', { 'aria-label': t('Close', '關閉') }), dialog())),
    h('div', { class: 'toast' + (toast ? ' up' : '') + (toast && toast.bad ? ' bad' : ''), role: 'status' }, toast ? toast.text : ''))
}

const languages = () => h('button', { class: 'small quiet', lang: lang === 'zh-TW' ? 'en' : 'zh-TW', onclick: () => { lang = lang === 'zh-TW' ? 'en' : 'zh-TW'; if (S && !barred) call('PATCH', '/ui/settings', { lang }).catch(() => {}); draw() } }, lang === 'zh-TW' ? 'English' : '中文')

async function follow() {
  let rev = -1, count = -1
  for (;;) {
    try {
      const v = await call('GET', '/ui/state?rev=' + rev)
      if (rev === -1 && v.settings.lang) lang = v.settings.lang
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
  lang = /^zh/i.test(navigator.language) ? 'zh-TW' : 'en'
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
