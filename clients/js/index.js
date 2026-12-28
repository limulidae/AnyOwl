// For programs on the person's own computer. The whole of it is plain HTTP, written down in spec/README.md.
import { execFile } from 'node:child_process'
import { chmod, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { homedir } from 'node:os'
import { dirname, join } from 'node:path'
import { createHmac, randomUUID } from 'node:crypto'
import { AI, PorterError } from './answer.js'

export { PorterError }

const home = () => process.env.AI_PORTER_HOME || join(homedir(), '.ai-porter')
const wait = ms => new Promise(r => setTimeout(r, ms))

/** The person's own ai-porter, which proves that it is: another program could stand on its port and wait for a token. */
async function find() {
  try {
    const { port, secret } = JSON.parse(await readFile(join(home(), 'daemon.json'), 'utf8'))
    const at = `http://127.0.0.1:${port}`, prove = randomUUID()
    const { proof } = await (await fetch(`${at}/v1?prove=${prove}`, { signal: AbortSignal.timeout(2000) })).json()
    if (proof === createHmac('sha256', secret).update(prove).digest('hex')) return at
  } catch { /* Not running. */ }
}

/** The ai-porter that came along as a package of its own, when the app brought one. */
function brought() {
  const exe = process.platform === 'win32' ? 'ai-porter.exe' : 'ai-porter'
  try { return createRequire(import.meta.url).resolve(`@ai-porter/${process.platform}-${process.arch}/${exe}`) } catch { return null }
}

async function start(exe) {
  await new Promise((yes, no) => execFile(exe, ['start'], { windowsHide: true, timeout: 30_000 }, e => e ? no(e) : yes()))
  for (let i = 0; i < 50; i++) {
    const at = await find()
    if (at) return at
    await wait(100)
  }
}

/** Where the token is kept: a file only this person can read. */
function file(app) {
  const name = app.toLowerCase().replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-|-$/g, '') || 'app'
  const at = join(process.platform === 'win32' && process.env.APPDATA || process.env.XDG_CONFIG_HOME || join(homedir(), '.config'), name, 'ai-porter.token')
  return {
    get: () => readFile(at, 'utf8').then(s => s.trim(), () => null),
    async set(token) {
      if (!token) return rm(at, { force: true })
      await mkdir(dirname(at), { recursive: true })
      await writeFile(at, token, { mode: 0o600 })
      await chmod(at, 0o600)
    },
  }
}

const say = ({ app, check, open, opened }) => console.error(opened
  ? `ai-porter asks you in your browser whether ${app} may use your AI. Its code is ${check}.`
  : `Open ai-porter's page (run "ai-porter page" on this computer) and allow ${app}. Its code is ${check}.`)

/**
 * Connects this program with the person's ai-porter. The first time, the person is asked; after that it goes by itself.
 */
export async function connect({ app, about, needs, exe, keep = file(app), onAsk = say, signal } = {}) {
  if (!app) throw new TypeError('connect needs { app: "The name of your app" }')
  let at = await find()
  const own = exe ?? brought()
  if (!at && own) at = await start(own)
  if (!at) throw new PorterError({ code: 'not_running', message: 'ai-porter is not running on this computer.', fix: 'Start it, or get it at https://github.com/limulidae/ai-porter' })

  const call = async (method, path, body, token) => {
    let r
    try {
      r = await fetch(at + path, { method, headers: { 'Accept-Language': Intl.DateTimeFormat().resolvedOptions().locale, ...(body && { 'Content-Type': 'application/json' }), ...(token && { Authorization: 'Bearer ' + token }) }, body: body && JSON.stringify(body), signal })
    } catch (e) {
      if (signal?.aborted) throw signal.reason
      throw new PorterError({ code: 'not_running', message: 'ai-porter does not answer any more.', fix: 'Start it again.', said: String(e.cause ?? e) })
    }
    if (r.status === 204) return null
    if (!r.ok) throw new PorterError(await r.json().catch(() => ({})))
    return r
  }
  const json = async (...a) => { const r = await call(...a); return r && r.json() }

  /** Asks the person, and waits for as long as they need. */
  const link = async (more, token) => {
    const asked = await json('POST', '/v1/connect', { app, about, needs: more }, token)
    onAsk({ app, ...asked })
    for (;;) {
      const v = await json('GET', `/v1/connect/${asked.id}?wait=25`)
      if (v.status === 'yes') return v.token
      if (v.status === 'no') throw new PorterError({ code: 'refused', message: `The person did not allow ${app}.`, fix: 'Ask again only when they want it.' })
    }
  }

  let token = await keep.get()
  if (token) {
    try { await call('GET', '/v1/status', undefined, token) } catch (e) {
      if (e.code !== 'not_linked') throw e
      token = null
    }
  }
  if (!token) await keep.set(token = await link(needs))

  const ai = new AI(question => {
    const id = question.id ?? randomUUID()
    return {
      stop: () => json('DELETE', '/v1/ask/' + id, undefined, token),
      events: (async function* () {
        // The question goes on when the line breaks. Asked again by its id, it is the same one and gives what has not been seen.
        for (let seen = 0, tries = 0; ;) {
          try {
            const r = await call('POST', '/v1/ask', { ...question, id, seen, stream: true }, token)
            for await (const e of lines(r.body)) {
              seen = e.n
              yield e
              if (e.type === 'done' || e.type === 'error') return
            }
          } catch (e) {
            if (e instanceof PorterError && e.code !== 'not_running' || signal?.aborted) throw e
            if (++tries > 5) throw e
          }
          await wait(200 * 2 ** tries)
        }
      })(),
    }
  })
  return Object.assign(ai, {
    /** What this app may do, and which AIs can answer it. */
    status: () => json('GET', '/v1/status', undefined, token),
    /** Asks the person for more than was given. */
    needs: async more => { await link(more, token) },
    /** Forgets a conversation. */
    forget: id => call('DELETE', '/v1/conversations/' + encodeURIComponent(id), undefined, token),
    stopAll: () => json('POST', '/v1/stop', undefined, token),
    /** Unlinks this app. */
    unlink: async () => { await call('DELETE', '/v1/connection', undefined, token); await keep.set(null) },
  })
}

async function* lines(body) {
  let rest = ''
  for await (const part of body.pipeThrough(new TextDecoderStream())) {
    const all = (rest + part).split('\n')
    rest = all.pop()
    for (const l of all) if (l.trim()) yield JSON.parse(l)
  }
}

export default { connect, PorterError }
