// The least a site needs, with nothing but a WebSocket library: 17 lines. npm install ws && node server.js
// It forgets everything when it ends, and loses an answer whose line breaks. spec/README.md says how both are done right.
import { randomBytes } from 'node:crypto'
import { WebSocketServer } from 'ws'

const codes = new Map(), tokens = new Map(), lines = new Map(), answers = new Map()

new WebSocketServer({ port: 3000, path: '/porter' }).on('connection', line => {
  let account
  const say = m => line.send(JSON.stringify(m))
  line.on('message', data => {
    const m = JSON.parse(data)
    if (m.code) say((account = codes.get(m.code)) && codes.delete(m.code) ? { type: 'who', app: 'My site', account } : { type: 'refused' })
    else if (m.type === 'agree') { const token = randomBytes(32).toString('hex'); tokens.set(token, account); say({ type: 'linked', token }) }
    else if (m.type === 'hello') { account = tokens.get(m.token); say({ type: account ? 'welcome' : 'refused' }); if (account) lines.set(account, say) }
    else if (m.type === 'text') answers.get(m.id)?.(m.text)
  })
})

export const ask = (account, text, words) => { const id = randomBytes(9).toString('hex'); answers.set(id, words); lines.get(account)({ type: 'ask', id, text }) }

// Try it: link with the code this prints, and it asks as soon as your computer is there.
const code = randomBytes(5).toString('hex').toUpperCase()
codes.set(code, 'mei@example.com')
console.log(`ai-porter link http://localhost:3000/porter ${code}`)
const wait = setInterval(() => { if (lines.size) { clearInterval(wait); ask('mei@example.com', process.argv[2] || 'Say hello', words => process.stdout.write(words)) } }, 200)
