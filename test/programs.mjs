// Runs the programs in examples/program against a real ai-porter whose AI only pretends. From the root: node test/programs.mjs [sum-up.php …]
import { execFileSync, spawn } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

const all = {
  'sum-up.mjs': ['node', 'sum-up.mjs'],
  'sum-up.py': [process.platform === 'win32' ? 'python' : 'python3', 'sum-up.py'],
  'sum-up.php': ['php', 'sum-up.php'],
  'SumUp.java': ['java', 'SumUp.java'],
  'csharp': ['dotnet', 'run', '--project', 'csharp', '--'],
  'sum-up.go': ['go', 'run', 'sum-up.go'],
}
const wanted = process.argv.slice(2).length ? process.argv.slice(2) : Object.keys(all)
const root = mkdtempSync(join(tmpdir(), 'porter-programs-'))
const home = join(root, 'home'), exe = join(root, 'ai-porter.exe'), standin = join(root, 'standin.exe'), text = join(root, 'text.txt')
const port = 9700 + process.pid % 200
const env = { ...process.env, AI_PORTER_HOME: home, AI_PORTER_NO_BROWSER: '1', PYTHONPATH: resolve('clients/python') }
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', standin, './cmd/standin'], { stdio: 'inherit' })
const model = spawn(standin, ['127.0.0.1:' + port], { stdio: 'ignore' })
mkdirSync(home, { recursive: true })
writeFileSync(join(home, 'state.json'), JSON.stringify({ ais: { ollama: { address: `http://127.0.0.1:${port}/v1` } }, apps: [], paths: [] }))
writeFileSync(text, 'A long text, "with quotes",\n and 長 letters. <<say It is about three things: 一, two and three.>>')
execFileSync(exe, ['start'], { env, stdio: 'inherit' })
const base = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(home, 'daemon.json'))).port
const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { env, encoding: 'utf8' }))[1]
const page = (await fetch(base + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).headers.get('set-cookie').split(';')[0]
const person = async (method, path, body) => {
  const r = await fetch(base + path, { method, headers: { cookie: page, 'content-type': 'application/json' }, body: body && JSON.stringify(body) })
  return r.status === 204 ? null : r.json()
}
// Each program keeps its token where the person's settings are, <settings>/<app>/ai-porter.token: another place for each here.
const run = name => {
  const [c, ...a] = all[name], p = spawn(c, [...a, text], { cwd: resolve('examples/program'), env: { ...env, XDG_CONFIG_HOME: join(root, name), APPDATA: join(root, name) } })
  const r = { out: '', err: '' }
  p.stdout.setEncoding('utf8').on('data', s => { r.out += s })
  p.stderr.setEncoding('utf8').on('data', s => { r.err += s })
  r.end = new Promise(go => p.on('close', go))
  return r
}
let failed = false
const deadline = setTimeout(() => { console.log('NOT  it takes too long'); process.exit(1) }, 170_000)
try {
  if (wanted.includes('sum-up.mjs')) {
    execFileSync('npm', ['install', '--silent', '--no-fund', '--no-audit'], { cwd: 'examples/program', stdio: 'inherit', shell: process.platform === 'win32' })
  }
  for (const name of wanted) {
    const first = run(name)
    let over = false, link
    first.end.then(() => { over = true })
    while (!over && !link) {
      const { links } = await person('GET', '/ui/state?rev=-1')
      if (!(link = links[0])) await wait(100)
    }
    const shown = link && (await wait(300), (first.out + first.err).includes(link.check))
    if (link) await person('POST', '/ui/links/' + link.id, { yes: true, rights: { most: 100 } })
    await first.end
    const again = run(name)
    const code = await again.end
    const want = 'It is about three things: 一, two and three.'
    const bad = !link ? 'it never asked to be connected' : !shown ? 'it did not show the four letters ' + link.check
      : !first.out.includes(want) ? 'the first answer is wrong' : again.out.trim() !== want || code ? 'the second time it says something else' : ''
    if (bad) { failed = true; console.log(`NOT  ${name}: ${bad}\n--- first\n${first.out}${first.err}--- again\n${again.out}${again.err}`) } else console.log('ok   ' + name)
  }
} finally {
  execFileSync(exe, ['stop'], { env, stdio: 'inherit' })
  model.kill()
  clearTimeout(deadline)
}
process.exit(failed ? 1 : 0)
