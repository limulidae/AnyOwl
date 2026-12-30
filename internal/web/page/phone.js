'use strict'
// An app on the person's phone: the code that lets one in, how it stands with those that are here, and what a difficult network needs.

const codeOf = c => c.slice(0, 5) + '-' + c.slice(5)

function addPhone() { adding = 'phone'; startCode(false); sheet(addPhoneSheet) }
const startCode = anew => act('code', () => call('POST', '/ui/phone', { new: anew }))
const endCode = () => call('DELETE', '/ui/phone').catch(() => {})

function addPhoneSheet() {
  const c = S.phone.code, waits = busy.has('code')
  return h('div', { key: 'phone', class: 'phone' }, h('div', { class: 'back' }, button(icon('left'), () => { endCode(); adding = 'app'; sheet(addAppSheet) }, 'icon-button', { 'aria-label': t('back') }), h('h2', {}, t('phone.title'))),
    c ? h('div', { class: 'scan' },
      qrPicture(c.address, t('phone.picture')),
      h('ol', {},
        h('li', {}, h('b', {}, t('phone.scan')), h('small', {}, t('phone.scan_how'))),
        h('li', {}, h('b', {}, t('phone.type')), h('span', { class: 'typed' }, codeOf(c.code)))))
      : h('div', { class: 'scan none' }, waits ? h('span', { class: 'spin' }) : [h('p', {}, t('phone.over')), button(t('phone.new'), () => startCode(true), 'main')]),
    c && (c.trouble ? h('p', { class: 'careful' }, t('wrong.meet_off')) : h('p', { class: 'waiting', role: 'status' }, light('look', t('phone.wait')))),
    c && h('p', { class: 'note' }, t('phone.good', { time: new Intl.DateTimeFormat(lang, { hour: 'numeric', minute: '2-digit' }).format(new Date(c.until)) }), S.system === 'windows' && gap() + t('phone.windows')),
    h('details', {}, h('summary', {}, t('phone.how')), h('p', { class: 'note' }, t('phone.how_words'))))
}

const onPhone = a => t('app.phone', { phone: a.account || t('phone') })

// phoneState is how it stands with one. That it is not connected is usual: it comes when the person opens it.
function phoneState(a) {
  const l = a.line || {}
  return l.on ? ['good', t('state.connected')] : l.trouble === 'meet_off' ? ['wait', t('state.connecting')] : ['off', t('state.resting')]
}
// phoneNext is what stands on its card when something is in the way.
function phoneNext(a) {
  const l = a.line || {}
  if (a.kind !== 'phone' || l.on || !l.trouble || a.paused || S.settings.paused) return null
  return h('div', { class: 'next' }, h('p', {}, l.trouble === 'no_way' ? t('phone.no_way', { when: when(l.since) }) : t('wrong.meet_off')),
    l.trouble === 'no_way' && h('div', {}, button(t('phone.helps'), () => sheet(noWaySheet), 'small')))
}

const noWaySheet = () => h('div', {}, h('h2', {}, t('phone.helps')),
  h('p', {}, t('phone.why')),
  h('ul', { class: 'brought' }, h('li', {}, t('phone.help_net')), h('li', {}, t('phone.help_same')), h('li', {}, t('phone.help_relay'))),
  h('div', { class: 'actions' }, button(t('phone.relay'), () => sheet(relaySheet)), away_(t('phone.more'), 'https://github.com/limulidae/AnyOwl/blob/main/docs/phone.md#when-no-direct-connection-is-possible')))

const phoneSet = (name, body) => act(name, async () => { await call('PATCH', '/ui/phone', body); say(t('saved')); dialog = null })

function relaySheet() {
  const s = S.settings
  return h('div', {}, h('h2', {}, t('phone.relay')), h('p', {}, t('phone.relay_words')),
    h('form', { class: 'fields', onsubmit: e => { e.preventDefault(); const f = e.target.elements; phoneSet('relay', { relay: f.at.value, relayAs: f.as.value, ...(f.pass.value && { password: f.pass.value }) }) } },
      h('label', {}, h('span', {}, t('phone.relay_at')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', autocapitalize: 'off', placeholder: 'turn:relay.example.com:3478', value: s.relay || '' })),
      h('label', {}, h('span', {}, t('phone.relay_as')), h('input', { name: 'as', type: 'text', autocomplete: 'off', spellcheck: 'false', value: s.relayAs || '' })),
      h('label', {}, h('span', {}, t('phone.relay_pass')), h('input', { name: 'pass', type: 'password', autocomplete: 'off', placeholder: S.phone.password ? '••••••••' : '' })),
      h('div', { class: 'actions' }, h('button', { class: 'main', disabled: busy.has('relay') }, t('save')), s.relay && button(t('remove'), () => phoneSet('relay', { relay: '', relayAs: '', password: '' }), 'quiet danger'))))
}

const meetSheet = () => h('div', {}, h('h2', {}, t('phone.meet')), h('p', {}, t('phone.meet_words')),
  h('form', { class: 'fields', onsubmit: e => { e.preventDefault(); phoneSet('meet', { meet: e.target.elements.at.value }) } },
    h('label', {}, h('span', {}, t('phone.meet_at')), h('input', { name: 'at', type: 'text', class: 'mono', spellcheck: 'false', autocapitalize: 'off', placeholder: S.phone.usual, value: S.settings.meet || '' })),
    h('p', { class: 'note' }, t('phone.meet_note')),
    h('div', { class: 'actions' }, h('button', { class: 'main', disabled: busy.has('meet') }, t('save')))))

const phoneSettings = () => S.phone.can && [button(t('phone.relay'), () => sheet(relaySheet), 'small'), button(t('phone.meet'), () => sheet(meetSheet), 'small')]
