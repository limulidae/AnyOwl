// The code in docs/<language>/program.md and website.md does what the page says: each piece runs as it stands there, against a real
// AnyOwl whose AI only pretends. node test/docs.mjs (Python needs uvicorn, websockets and starlette)
import { execFileSync, spawn } from 'node:child_process'
import { cpSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

const root = mkdtempSync(join(tmpdir(), 'owl-docs-')), home = join(root, 'home'), port = 9900 + process.pid % 90
const exe = join(root, 'anyowl.exe'), standin = join(root, 'standin.exe')
const env = { ...process.env, ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1', PYTHONPATH: resolve('clients/python'), PYTHONUNBUFFERED: '1' }
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', standin, './cmd/standin'], { stdio: 'inherit' })
const model = spawn(standin, ['127.0.0.1:' + port], { stdio: 'ignore' })
mkdirSync(join(root, 'node_modules'), { recursive: true })
mkdirSync(home)
cpSync('clients/js', join(root, 'node_modules/anyowl'), { recursive: true })
writeFileSync(join(home, 'state.json'), JSON.stringify({ ais: { ollama: { address: `http://127.0.0.1:${port}/v1` } }, apps: [], paths: [] }))
execFileSync(exe, ['start'], { env, stdio: 'inherit' })
const base = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(home, 'daemon.json'))).port
const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { env, encoding: 'utf8' }))[1]
const page = (await (await fetch(base + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()).key
const person = async (method, path, body) => {
  const r = await fetch(base + path, { method, headers: { 'X-Page-Key': page, 'content-type': 'application/json' }, body: body && JSON.stringify(body) })
  return r.status === 204 ? null : r.json()
}

const pieces = (lang, file, title) => [...readFileSync(`docs/${lang}/${file}.md`, 'utf8').matchAll(/^```\S+ (.+)\n([\s\S]*?)\n```$/gm)].filter(m => m[1] === title).map(m => m[2])
let n = 0
async function run(name, file, code, want) {
  const at = join(root, ++n + file)
  writeFileSync(at, code)
  const p = spawn(file.endsWith('py') ? (process.platform === 'win32' ? 'python' : 'python3') : 'node', [at], { cwd: root, env: { ...env, XDG_CONFIG_HOME: join(root, 'c' + n), APPDATA: join(root, 'c' + n) } })
  let said = '', over = false, knocked
  for (const s of [p.stdout, p.stderr]) s.setEncoding('utf8').on('data', d => { said += d })
  p.on('close', () => { over = true })
  for (let asked = false, i = 0; !over && i < 150; i++) {
    const code = /CODE (\S+) (\S+)/.exec(said)
    if (code && !asked) { asked = true // The site may say its code a moment before it listens: then once more.
      person('POST', '/ui/knock', { site: code[1], code: code[2] }).then(r => { knocked = JSON.stringify(r); asked = r?.code !== 'site_unreachable' }) }
    for (const l of (await person('GET', '/ui/state?rev=-1')).links ?? []) if (!l.need) await person('POST', '/ui/links/' + l.id, { yes: true, rights: { most: 100 } }).catch(() => {})
    await wait(100)
  }
  const missing = want.filter(w => !said.includes(w))
  if (over && !p.exitCode && !missing.length) return console.log('ok   ' + name)
  p.kill()
  failed = true
  console.log(`NOT  ${name}: ${over ? 'ended with ' + p.exitCode : 'did not end'}; missing: ${missing}; knock: ${knocked}\n${said}`)
}
let failed = false
const hello = 'Hello from the stand-in.'
const city = code => code.replace(/(The capital of France|法國的首都)/, '$1 <<say {\\"city\\": \\"Paris\\"}>>').replace(/'(The capital of France|法國的首都)([^']*)'/, (_, a, b) => `'${a}${b.replaceAll('\\"', '"')}'`)
try {
  await Promise.all(['en', 'zh-TW'].map(async (lang, k) => {
    const at = port + 100 + 2 * k // Each site has a port of its own.
    const [js, more] = pieces(lang, 'program', 'JavaScript'), [py, morePy] = pieces(lang, 'program', 'Python')
    await run(`${lang}: a program in JavaScript`, '.mjs', `${js}\n${city(more)}\nconsole.log('city', city)\nprocess.exit(0)`, [hello, 'city Paris'])
    await run(`${lang}: a program in Python`, '.py', `${py}\n${city(morePy)}\nprint('city', city)`, [hello, 'city Paris'])
    const site = pieces(lang, 'website', 'Node'), sitePy = pieces(lang, 'website', 'Python')
    const own = (s, p) => s.replace('https://your.site', 'http://127.0.0.1:' + p)
    await run(`${lang}: a website in Node`, '.mjs', `import http from 'node:http'\nconst server = http.createServer().listen(${at}, '127.0.0.1'), res = process.stdout\n${own(site[0], at)}\n${site[1]}\nconsole.log('CODE http://127.0.0.1:${at}/owl', new URL(open).searchParams.get('code') ?? open, check)\nwhile (!(await owl.status('mei')).ready) await new Promise(r => setTimeout(r, 50))\n${site[2]}\nprocess.exit(0)`, [hello])
    const inner = s => s.split('\n').map(l => '    ' + l).join('\n')
    await run(`${lang}: a website in Python`, '.py', `import asyncio, os, urllib.parse, uvicorn\nfrom starlette.applications import Starlette\napp = Starlette()\n${own(sitePy[0], at + 1)}\nasync def main():\n    asyncio.create_task(uvicorn.Server(uvicorn.Config(app, port=${at + 1}, log_level="error")).serve())\n${inner(sitePy[1])}\n    print("CODE http://127.0.0.1:${at + 1}/owl", urllib.parse.parse_qs(urllib.parse.urlparse(link["open"]).query)["code"][0], flush=True)\n    while not (await owl.status('mei'))['ready']: await asyncio.sleep(0.05)\n${inner(sitePy[2].replace('...', 'print(words, end="", flush=True)'))}\n    os._exit(0)\nasyncio.run(main())`, [hello])
  }))
} finally {
  execFileSync(exe, ['stop'], { env, stdio: 'inherit' })
  model.kill()
}
process.exit(failed ? 1 : 0)
