'use strict'
// The owl that a computer shows while AnyOwl runs. This page says once where it is, and can switch it off.

const bars = { windows: ['tray.show', 'tray.card_windows'], mac: ['tray.show_mac', 'tray.card_mac'], linux: ['tray.show_linux', 'tray.card_linux'] }

const owlSwitch = () => h('li', { key: 'owl' }, sw(t(bars[S.system][0]), !S.settings.noOwl, v => act('noOwl', () => call('PATCH', '/ui/settings', { noOwl: !v })), t('tray.show_note')))

// owlCard waits until the first steps are done: there is one thing at a time to look at.
const owlCard = () => S.owl && !away && !S.settings.noOwl && !S.settings.owlSeen && !S.renew && !S.renewed && !won && S.ai.some(ready) ? h('section', { class: 'newer line sits', key: 'sits' }, corner(),
  h('div', { class: 'who' }, h('b', {}, t('tray.card')), h('p', {}, t(bars[S.system][1]))),
  pressing('owl', t('tray.seen'), () => call('PATCH', '/ui/settings', { owlSeen: true }))) : null

// corner is a small picture of the place where the owl sits. In the menu bar of a Mac it has no color, as all that is there.
function corner() {
  const box = (x, y, w, ht, r, cls) => h('rect', { x, y, width: w, height: ht, rx: r, class: cls }), clock = (x, y) => [box(x, y, 18, 3, 1.5, 'ink'), box(x + 4, y + 6, 14, 3, 1.5, 'ink')]
  const at = (x, y, size) => h('g', { class: S.system === 'mac' ? 'owl plain' : 'owl', transform: `translate(${x} ${y}) scale(${size / 32})` }, owl('awake').kids)
  const windows = [box(0, 54, 120, 22, 0, 'strip'), box(34, 18, 50, 30, 6, 'strip'), at(48, 22, 22), h('path', { class: 'line', d: 'M54 67l5-5 5 5' }), clock(94, 60)]
  const top = [box(0, 0, 120, 20, 0, 'strip'), at(52, 1, 18), clock(94, 5), h('path', { class: 'line', d: 'M61 40v-12M56 33l5-5 5 5' })]
  return h('svg', { class: 'corner', viewBox: '0 0 120 76', 'aria-hidden': 'true' }, S.system === 'windows' ? windows : top)
}
