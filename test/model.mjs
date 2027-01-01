// Asks a real open model through a real AnyOwl. Needs a running Ollama with a model in it. node test/model.mjs
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, readFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

const root = mkdtempSync(join(tmpdir(), 'owl-model-')), exe = join(root, 'anyowl.exe')
process.env.ANYOWL_HOME = join(root, 'home')
process.env.ANYOWL_NO_BROWSER = '1'
process.env.ANYOWL_NO_SAMPLES = '1'
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync(exe, ['start'], { stdio: 'inherit' })
const { default: anyowl } = await import('../clients/js/index.js')
const base = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(root, 'home', 'daemon.json'))).port
const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { encoding: 'utf8' }))[1]
const { key } = await (await fetch(base + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()
const person = async (method, path, body) => (await fetch(base + path, { method, headers: { 'X-Page-Key': key }, body: body && JSON.stringify(body) }))
try {
  let token = null
  const linking = anyowl.connect({ app: 'Test', onAsk: () => {}, keep: { get: async () => token, set: async t => { token = t } } })
  for (let link; !link; await wait(100)) {
    const s = await (await person('GET', '/ui/state?rev=-1')).json()
    if (link = s.links[0]) assert.equal((await person('POST', '/ui/links/' + link.id, { yes: true, rights: { most: 50 } })).status, 204)
  }
  const ai = await linking
  let words = [], began = Date.now(), first = 0
  for await (const w of ai.ask('Write three short sentences about tea.')) { first ||= Date.now() - began; words.push(w) }
  console.log(`ok   ${words.length} pieces, the first after ${first} ms: ${JSON.stringify(words.join('').slice(0, 120))}`)
  assert.ok(words.length > 5 && /tea/i.test(words.join('')))
  const v = await ai.ask('Mei is 34 years old.', { schema: { type: 'object', properties: { name: { type: 'string' }, age: { type: 'integer' } }, required: ['name', 'age'] } })
  console.log('ok   JSON: ' + JSON.stringify(v))
  assert.equal(typeof v, 'object')
  const talk = ai.talk()
  await talk.ask('My dog is called Biscuit. Say OK.')
  const back = await talk.ask('What is my dog called?')
  console.log('ok   conversation: ' + JSON.stringify(back.slice(0, 80)))
  assert.match(back, /biscuit/i)
  const whole = await ai.ask('Hi').whole
  console.log(`ok   answered by ${whole.name}, ${whole.model}, ${JSON.stringify(whole.used)}`)
  assert.ok(whole.used.out > 0)
  const slow = ai.ask('Write a story of two thousand words.')
  await wait(1500)
  began = Date.now()
  slow.catch(() => {})
  await slow.stop()
  console.log(`ok   stopped within ${Date.now() - began} ms`)
  console.log(spawnSync(exe, ['check', 'ollama'], { encoding: 'utf8' }).stdout)
} finally {
  execFileSync(exe, ['stop'], { stdio: 'inherit' })
}
process.exit(0)
