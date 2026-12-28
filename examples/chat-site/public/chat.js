'use strict'
// The page talks to its own server only, like any page. That an AnyOwl stands behind the server is nothing it needs to know,
// but for the button that links one.

const $ = id => document.getElementById(id)
const words = {
  en: {
    title: 'Chat with the AI you already have', why: 'This site has no AI of its own and asks you for no key. AnyOwl on your computer answers with yours, as far as you allow.',
    code: 'code', same: 'AnyOwl shows you the same four letters before you say yes.', open: 'Open AnyOwl', nothing: 'Nothing opens?', command: 'Start AnyOwl, or run this in a terminal:',
    hello: 'You are connected. Say something.', off: 'Your computer is not connected', wait: 'Waiting for your computer', say: 'Write a message', send: 'Send', stop: 'Stop', on: 'your AI', lost: 'The connection to this site was lost. Try again.', switch: '中文',
  },
  'zh-TW': {
    title: '用你原本就有的 AI 來聊天', why: '這個網站自己沒有 AI，也不會跟你要 key。你電腦上的 AnyOwl 會在你允許的範圍內，用你的 AI 回答。',
    code: '核對碼', same: '按下允許之前，AnyOwl 會顯示同樣的四個字。', open: '打開 AnyOwl', nothing: '沒有反應？', command: '先啟動 AnyOwl，或在終端機執行：',
    hello: '連上了，說點什麼吧。', off: '你的電腦沒有連線', wait: '正在等你的電腦', say: '輸入訊息', send: '送出', stop: '停止', on: '你的 AI', lost: '和這個網站的連線斷了，請再試一次。', switch: 'English',
  },
}
let lang = localStorage.lang || (/^zh/i.test(navigator.language) ? 'zh-TW' : 'en')
let me = null, code = null, after = '', going = null, off = 0
const w = () => words[lang]

const api = async (path, body) => {
  const r = await fetch('/api/' + path, body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {})
  if (!r.ok) throw new Error(r.status)
  return r.status === 204 ? null : r.json()
}

function draw() {
  document.documentElement.lang = lang
  for (const el of document.querySelectorAll('[data-t]')) el.textContent = w()[el.dataset.t]
  $('lang').textContent = w().switch
  $('text').placeholder = w().say
  $('send').textContent = going ? w().stop : w().send
  if (!me) return
  const s = me.status, first = s && s.ai.find(a => a.ready)
  $('link').hidden = me.linked && !gone()
  $('ask').hidden = $('talk').hidden = !me.linked
  $('who').className = s && s.ready ? 'on' : ''
  $('who').textContent = !me.linked ? '' : s ? s.ready ? first.name : w().wait : w().off
  if (code) {
    $('check').textContent = code.code.slice(0, 4).toUpperCase()
    $('open').href = code.open
    $('command').textContent = `anyowl link ${code.site} ${code.code}`
  }
  if (me.linked && !$('talk').children.length) add('hello', w().hello)
  const hello = document.querySelector('.hello')
  if (hello) hello.textContent = w().hello
}

// Away for longer than a passing trouble: that computer may be gone for good, and another can be linked.
const gone = () => off && Date.now() - off > 30e3

const add = (kind, text) => {
  const el = document.createElement('div')
  el.className = kind
  el.textContent = text
  $('talk').append(el)
  $('talk').scrollTop = 1e9
  return el
}

async function ask(text) {
  document.querySelector('.hello')?.remove()
  add('mine', text)
  const el = add('answer wait', ''), words = el.appendChild(document.createTextNode(''))
  const id = going = crypto.randomUUID()
  draw()
  let last
  try {
    const r = await fetch('/api/ask', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id, text, after, lang }) })
    let rest = ''
    for (const from = r.body.pipeThrough(new TextDecoderStream()).getReader(); ;) {
      const { value, done } = await from.read()
      if (done) break
      const lines = (rest + value).split('\n')
      rest = lines.pop()
      for (const line of lines) {
        const e = last = JSON.parse(line)
        const low = $('talk').scrollHeight - $('talk').scrollTop - $('talk').clientHeight < 80
        if (e.type === 'text') words.data += e.text
        if (e.type === 'done') {
          words.data = e.text
          after = e.conversation || after
          el.append(Object.assign(document.createElement('small'), { textContent: [e.name, e.model].filter(Boolean).join(' · ') }))
        }
        if (low) $('talk').scrollTop = 1e9
      }
    }
  } catch { last = null }
  el.classList.remove('wait')
  if (!last || last.type === 'error') {
    if (last?.code === 'not_found') after = ''
    if (!last || last.code !== 'stopped') el.classList.add('bad')
    el.append(Object.assign(document.createElement(words.data ? 'small' : 'span'), { textContent: last ? [last.message, last.fix].filter(Boolean).join(' ') : w().lost }))
  }
  going = null
  draw()
  $('text').focus()
}

$('ask').onsubmit = e => {
  e.preventDefault()
  if (going) return api('stop', { id: going })
  const text = $('text').value.trim()
  if (!text) return
  $('text').value = ''
  ask(text)
}
$('text').onkeydown = e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); if (!going) $('ask').requestSubmit() } }
$('lang').onclick = () => { lang = localStorage.lang = lang === 'en' ? 'zh-TW' : 'en'; draw() }

async function follow() {
  for (;;) {
    try {
      const was = me && me.linked
      me = await api('me')
      off = me.linked && !me.status ? off || Date.now() : 0
      if ((!me.linked || gone()) && (!code || Date.now() - code.at > 9 * 60e3)) code = { ...await api('link', {}), at: Date.now() }
      if (me.linked && !gone()) code = null
      draw()
      if (me.linked && was === false) $('text').focus()
    } catch { /* The server is away for a moment. */ }
    await new Promise(r => setTimeout(r, me && me.status && me.status.ready ? 5000 : 1000))
  }
}
draw()
follow()
