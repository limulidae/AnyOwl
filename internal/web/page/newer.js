'use strict'
// A newer AnyOwl. A quiet line says that there is one. Only the person's press installs it, and from then on they see every step: what comes
// down, that it is being installed, and in the end which version runs, or why it did not work.

const renewing = () => S && S.renew && S.renew.step
// Between two versions nobody answers. That is a part of it, for as long as an installation may take.
let quietSince = 0
const between = () => away && renewing() && Date.now() - quietSince < 240000
const press = how => () => call('POST', '/ui/renew', { seen: how === 'seen' })

// newerCard is what there is to say, on whatever page the person is. The line without a step is only for the first page and the settings.
function newerCard(quiet) {
  const r = S.renew
  if (S.renewed) return h('section', { class: 'card won on newer done', key: 'newer', role: 'status' }, h('span', { class: 'nest happy' }, owl('happy')),
    h('div', {}, h('h1', {}, t('newer.done', { version: S.renewed })), h('p', {}, t('newer.kept'))),
    h('div', { class: 'actions' }, pressing('newer', t('done'), press('seen'), 'main')))
  if (!r) return null
  if (r.code) return notInstalled(r)
  if (r.step) return updating(r)
  if (!quiet) return null
  return h('section', { class: 'newer line', key: 'newer' }, h('span', { class: 'spark' }, icon('up')),
    h('div', { class: 'who' }, h('b', {}, t('newer.title', { version: r.version })), h('p', {}, r.new[lang] || r.new.en), r.way === 'apt' && [h('p', { class: 'note' }, t('newer.apt')), code({ dnf: 'sudo dnf upgrade --refresh anyowl', zypper: 'sudo zypper refresh && sudo zypper update anyowl', aur: 'yay -S anyowl-bin', pacman: 'sudo pacman -Syu anyowl' }[S.managed] ?? 'sudo apt update && sudo apt install anyowl')]),
    r.way !== 'apt' && pressing('newer', t(r.way === 'store' ? 'newer.store' : 'newer.do'), press(), 'main'))
}

// notInstalled says in plain words what happened and the one thing to do about it. What only helps an expert stands below, small.
function notInstalled(r) {
  const by = r.code === 'held' && r.by ? '_by' : '', put = { app: r.by }
  const log = () => act('log', async () => { try { await call('POST', '/ui/renew', { log: true }) } catch { say(t('newer.log_at', { file: r.log })) } })
  return h('section', { class: 'card newer not', key: 'newer', role: 'status' }, h('h1', {}, t('newer.not', { version: r.version })),
    h('p', { class: 'why' }, t('why.' + r.code + by, put)), h('p', { class: 'fix' }, t('fix.' + r.code + by, put)),
    h('div', { class: 'actions' }, pressing('newer', t('setup.again'), press(), 'main'), button(t('newer.later'), () => act('seen', press('seen')), 'quiet')),
    h('p', { class: 'note' }, t('newer.old', { version: S.version }), r.said && [' · ', r.said], r.log && [' · ', button(t('newer.log'), log, 'link')]))
}

// updating shows the three steps. While Windows or Homebrew installs, no AnyOwl runs.
function updating(r) {
  const at = away && r.way === 'file' ? 2 : r.step === 'put' ? 1 : 0
  const step = (n, words, more) => h('li', { class: at > n ? 'done' : at === n ? 'now' : '' }, h('span', { class: 'mark' }, at > n ? icon('check') : at === n ? h('span', { class: 'spin' }) : null), h('span', { class: 'words' }, words), at === n && more)
  return h('section', { class: 'card newer now', key: 'newer', role: 'status' }, h('span', { class: 'nest busy' }, owl('busy')),
    h('h1', {}, t('newer.now', { version: r.version })), h('p', { class: 'lead' }, t(r.step === 'waits' ? 'newer.waits' : 'newer.keeps')),
    h('ol', { class: 'steps' },
      r.way !== 'brew' && step(0, t('newer.get'), [h('span', { class: 'bar', fill: r.done + '%' }), h('small', {}, r.done + '%')]),
      step(1, t(r.way === 'brew' ? 'newer.brew' : 'newer.put')),
      step(2, t('newer.start'))),
    r.way === 'msi' && at > 0 && h('p', { class: 'note' }, t('newer.windows')))
}
