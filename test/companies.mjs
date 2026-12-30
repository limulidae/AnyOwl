// Asks the companies whose keys people can use, without a key or with a wrong one, whether their address, the way they refuse and their list of models are
// still as AnyOwl expects. Two small questions to each, once a day at most: node test/companies.mjs [groq …]
import { readFileSync, readdirSync } from 'node:fs'
import { setTimeout as wait } from 'node:timers/promises'

const wanted = process.argv.slice(2)
const all = readdirSync('adapters', { withFileTypes: true }).filter(d => d.isDirectory()).map(d => readdirSync('adapters/' + d.name).filter(f => f.endsWith('.json')).sort().at(-1) && JSON.parse(readFileSync(`adapters/${d.name}/${readdirSync('adapters/' + d.name).sort().at(-1)}`)))
  .filter(a => a.way === 'key' && a.address && (!wanted.length || wanted.includes(a.ai)))
// The words of a refusal are where internal/ai/http.go looks for them, or they are all that it says.
const words = ({ json: v, text }) => v === undefined ? !text.includes('<') && text.length < 300 && text.trim() : [v?.error?.message, v?.message, v?.[0]?.error?.message, v?.error, v?.detail].find(m => typeof m === 'string' && m)
async function ask(at, key, body) {
  for (let again = 0; ; again++) {
    try {
      const r = await fetch(at, { method: body ? 'POST' : 'GET', redirect: 'manual', signal: AbortSignal.timeout(20_000), headers: { 'User-Agent': 'anyowl-test', ...key, ...(body && { 'Content-Type': 'application/json' }) }, body: body && JSON.stringify(body) })
      const text = await r.text()
      let json
      try { json = JSON.parse(text) } catch { /* It is not. */ }
      if (r.status < 500 || again) return { status: r.status, json, text }
    } catch (e) { if (again) return { status: 0, text: String(e.cause || e) } }
    await wait(5000)
  }
}
let failed = false
await Promise.all(all.map(async a => {
  const wrong = [], key = a.speaks === 'anthropic' ? { 'x-api-key': 'wrong', 'anthropic-version': '2023-06-01' } : { Authorization: 'Bearer wrong' }
  let list = await ask(a.address + '/models')
  if (list.status === 404) list = await ask(a.address + '/models', key) // Gemini says so to whoever has none.
  const refuses = r => [401, 402, 403].includes(r.status) || r.status === 400 && /\bapi.?key\b|authorization header/i.test(words(r))
  // A model that there is: some look at its name before they look for a key.
  const model = a.offers?.[0] || list.status === 200 && list.json?.data?.find?.(m => !/embed|image|audio|tts|whisper/i.test(m.id))?.id || 'none'
  const door = await ask(a.address + (a.speaks === 'anthropic' ? '/messages' : '/chat/completions'), key, { model, max_tokens: 1, messages: [{ role: 'user', content: 'Hi' }] })
  let says = ''
  if (list.status === 200) {
    const ids = Array.isArray(list.json?.data) ? list.json.data.map(m => m.id) : null
    if (!ids || !ids.length || ids.some(i => typeof i !== 'string')) wrong.push('its list has another form: ' + list.text.slice(0, 200))
    else {
      says = `lists ${ids.length} models without a key`
      for (const o of a.offers || []) if (!ids.includes(o)) wrong.push(`it does not list ${o}, which AnyOwl offers`)
    }
  } else if (refuses(list)) {
    if (!words(list)) wrong.push(`AnyOwl finds no words in its refusal: ${list.text.slice(0, 200)}`)
    says = `lists nothing: ${list.status} ${words(list)}`
  } else if (list.status === 404) says = 'keeps no list' // Then the adapter offers models by name.
  else wrong.push(`the list of models: ${list.status} ${list.text.slice(0, 200)}`)
  if (list.status === 404 && !a.offers) wrong.push('it keeps no list, and the adapter names no models')
  if (!refuses(door)) wrong.push(`a question with a wrong key: ${door.status} ${door.text.slice(0, 200)}`)
  else if (!words(door)) wrong.push(`AnyOwl finds no words in its refusal of a question: ${door.text.slice(0, 200)}`)
  if (wrong.length && list.status === 200 && list.json?.data?.length < 60) wrong.push('it lists ' + list.json.data.map(m => m.id).join(', '))
  if (wrong.length) failed = true
  console.log(`${wrong.length ? 'NOT ' : 'ok  '} ${a.ai}: ${says}${wrong.map(w => '\n       ' + w.replace(/\s+/g, ' ')).join('')}`)
}))
process.exit(failed ? 1 : 0)
