'use strict'
// An app from an address on GitHub. The page says whose it is before anything is downloaded, and nothing of it runs before the person opens it.

// Where an installed app is found without AnyOwl.
const also = { windows: 'install.also_windows', mac: 'install.also_mac', linux: 'install.also_linux' }

let offered = null, picked = new Set()
const installApp = () => { offered = null; sheet(installSheet) }
const mib = n => n >= 1e8 ? big(n) : `${number(Math.round(n / 1e5) / 10)} MB`

function installSheet() {
  const now = S.installing
  if (now) return installing(now)
  const look = e => {
    e.preventDefault()
    const address = e.target.elements.address.value
    act('look app', async () => {
      offered = await call('POST', '/ui/install/look', { address })
      const can = offered.apps.filter(a => a.file)
      picked = new Set(can.length === 1 ? [can[0].name] : [])
    })
  }
  if (!offered) return h('div', { key: 'where' }, back(t('install.title'), 'app', addAppSheet), h('p', {}, t('install.words')),
    h('form', { class: 'two', onsubmit: look },
      h('label', {}, h('span', {}, t('install.address')), h('input', { name: 'address', type: 'text', inputmode: 'url', required: true, spellcheck: 'false', autocapitalize: 'off', placeholder: 'github.com/…', ready: el => setTimeout(() => el.focus(), 30) })),
      h('button', { class: 'main', disabled: busy.has('look app') }, busy.has('look app') && h('span', { class: 'spin' }), t('next'))))
  const can = offered.apps.filter(a => a.file), owner = offered.repo.split('/')[0], one = offered.apps.length === 1
  const row = a => h('li', { key: a.name },
    h('label', { class: a.file ? '' : 'not' },
      !one && h('input', { type: 'checkbox', checked: picked.has(a.name), disabled: !a.file, onchange: e => { e.target.checked ? picked.add(a.name) : picked.delete(a.name); draw() } }),
      h('span', { class: 'who' }, !one && h('b', {}, a.name), a.about && h('small', {}, a.about),
        h('small', {}, !a.file ? t('install.not_here') : a.have === offered.tag ? t('install.have') : mib(a.size)))))
  return h('div', { key: 'which' }, h('div', { class: 'back' }, button(icon('left'), installApp, 'icon-button', { 'aria-label': t('back') }), h('h2', {}, one ? t('install.one', { app: offered.apps[0].name }) : t('install.which'))),
    h('p', { class: 'careful' }, t('install.who', { owner })),
    h('ul', { class: 'offers' }, offered.apps.map(row)),
    S.store && h('p', { class: 'note' }, t('install.store')),
    h('div', { class: 'actions' },
      S.store ? h('a', { class: 'button main', href: offered.page, target: '_blank', rel: 'noreferrer' }, t('install.on_github'))
        : can.length > 0 && button(t('ai.install'), () => act('install', () => call('POST', '/ui/install', { repo: offered.repo, tag: offered.tag, names: [...picked] })), 'main', { disabled: !picked.size || busy.has('install') }),
      !S.store && away_(t('install.on_github'), offered.page)))
}

// installing shows how far each app is, and in the end the button that opens it.
function installing(now) {
  const good = now.apps.filter(a => a.id), seen = () => act('seen', async () => { await call('POST', '/ui/install', { seen: true }); shut() })
  return h('div', { key: 'now' }, h('h2', { role: 'status' }, !now.over ? t('install.now') : good.length ? t('install.done') : t('install.failed')),
    h('ul', { class: 'offers' }, now.apps.map(a => h('li', { key: a.name }, h('span', { class: 'who' }, h('b', {}, a.name),
      a.code ? h('small', { class: 'mark-bad' }, wrong(a.code)) : !a.id && h('span', { class: 'bar', fill: a.done + '%' })),
      a.id && opens(S.installed.find(i => i.id === a.id) || a, now.apps.length === 1 ? 'main' : 'small')))),
    now.over && good.length > 0 && h('p', {}, t('install.then')),
    now.over && good.some(a => (S.installed.find(i => i.id === a.id) || {}).menu) && h('p', { class: 'note' }, t(also[S.system])),
    now.over && good.length > 0 && S.system !== 'linux' && h('p', { class: 'note' }, S.system === 'windows' ? t('install.system_windows') : t('install.system_mac')),
    now.over && h('div', { class: 'actions' }, button(t('done'), seen)))
}

// opens is the button for an app that AnyOwl installed. One that is open already comes to the front.
const opens = (i, kind) => button(t(i.runs ? 'install.show' : 'install.open'), () => openApp(i.id), kind || 'small')
const openApp = id => act('open ' + id, async () => { await call('POST', `/ui/installed/${id}/open`); say(t('install.opening')) })
const installedOf = a => a.kind !== 'local' ? null : S.installed.find(i => i.name === a.name)
const alone_ = () => S.installed.filter(i => !S.apps.some(a => installedOf(a) === i))

// A card for a sample app that is still coming, or could not come. It is never shown as here before it is.
const sampleCard = v => h('article', { class: 'thing app none', key: 'sample ' + v.name },
  h('div', { class: 'open' },
    face(v.name), h('span', { class: 'who' }, h('b', {}, v.name), h('small', {}, t('sample.tag'))),
    v.code ? light('bad', t('install.failed')) : light('look', t('install.now'))),
  v.code ? h('div', { class: 'next' }, h('p', {}, wrong(v.code)),
      h('div', {}, button(t('state.again'), () => act('samples', () => call('POST', '/ui/samples/retry')), 'small'),
        button(t('remove'), () => act('sample ' + v.name, () => call('DELETE', '/ui/samples/' + encodeURIComponent(v.name))), 'small')))
    : h('div', { class: 'does' }, h('small', {}, t('sample.coming')), h('span', { class: 'bar', fill: v.done + '%' })))

// A card for one that is installed and has not asked for anything yet.
const installedCard = i => h('article', { class: 'thing app none', key: 'installed ' + i.id },
  h('button', { class: 'open', onclick: () => sheet(() => installedSheet(i.id)) },
    face(i.name), h('span', { class: 'who' }, h('b', {}, i.name), h('small', {}, i.sample ? t('sample.tag') : t('app.local'))), i.runs ? light('good', t('state.open')) : light('off', t('state.closed'))),
  h('div', { class: 'does' }, h('small', {}, t('app.never')), opens(i)))

function installedSheet(id) {
  const i = S.installed.find(x => x.id === id)
  if (!i) { setTimeout(shut); return h('div', {}) }
  return h('div', { class: 'about' }, h('h2', {}, i.name), h('p', { class: 'from' }, i.runs ? light('good', t('state.open')) : light('off', t('state.closed')), h('span', {}, t('app.local'))),
    i.about && h('p', {}, i.about), i.sample && h('p', { class: 'note' }, t('sample.words')), h('div', { class: 'does' }, opens(i, 'main small')), h('p', { class: 'note' }, t('install.then')), installedRow(i), h('div', { class: 'actions' }, uninstall(i)))
}
// installedRow says where an app came from, and where else it is found.
const installedRow = i => h('div', { class: 'installed' }, h('small', {}, away_(i.repo, `https://github.com/${i.repo}`), ` · ${i.tag}`), i.menu && h('small', {}, t(also[S.system])))
const uninstall = i => button(t('install.remove'), () => ask(() => ({ title: t('install.remove_title', { name: i.name }), words: t('install.remove_words'), yes: t('remove'), kind: 'danger', act: () => call('DELETE', '/ui/installed/' + i.id) })), 'danger')
