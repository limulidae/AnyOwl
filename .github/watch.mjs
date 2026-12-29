// See watch.yml and versions.yml. `look` prints new=[{ai, package, version}]; `tell` opens a pull request or an issue. `all <ai> <from>`
// prints parts=["1.0.1 1.0.2", …], and `try <ai> <versions>` runs everything that attacks the adapters with each of them.
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// Those whose attacks run in internal/ai/cli_test.go.
const packages = { claude: '@anthropic-ai/claude-code', codex: '@openai/codex', copilot: '@github/copilot', 'grok-build': '@xai-official/grok', opencode: '@opencode/cli' }
// The first OpenCode has another package.
const packed = (ai, v) => ai === 'opencode' && v.startsWith('1.') ? 'opencode-ai' : packages[ai]
const file = ai => `adapters/${ai}/` + readdirSync(`adapters/${ai}`).sort((a, b) => b.localeCompare(a, 'en', { numeric: true }))[0]
const run = (c, ...a) => execFileSync(c, a, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim()

if (process.argv[2] === 'look') {
  const found = []
  for (const [ai, name] of Object.entries(packages)) {
    const { version } = await (await fetch(`https://registry.npmjs.org/${name}/latest`)).json()
    if (!/^\d+(\.\d+)+$/.test(version)) throw new Error(`${name}: ${version}`)
    if (!JSON.parse(readFileSync(file(ai))).program.tested.includes(version)) found.push({ ai, package: name, version })
  }
  console.log('new=' + JSON.stringify(found))
} else if (process.argv[2] === 'all') {
  const [, , , ai, from, most = '12'] = process.argv, number = v => v.split('.').map(Number)
  const newer = v => { const a = number(v), b = number(from); for (let i = 0; i < 3; i++) if (a[i] !== b[i]) return a[i] > b[i]; return true }
  const all = Object.keys((await (await fetch(`https://registry.npmjs.org/${packages[ai]}`)).json()).versions).filter(v => /^\d+(\.\d+)+$/.test(v) && newer(v))
  const parts = Array.from({ length: Math.min(all.length, Number(most)) }, () => [])
  all.forEach((v, i) => parts[i % parts.length].push(v))
  console.log('parts=' + JSON.stringify(parts.map(p => p.join(' '))))
} else if (process.argv[2] === 'try') {
  const [, , , ai, ...versions] = process.argv, win = process.platform === 'win32', say = {}
  const tests = join(tmpdir(), 'tests.exe')
  execFileSync('go', ['test', '-c', '-o', tests, './internal/ai'], { stdio: 'inherit' })
  for (const v of versions.flatMap(v => v.split(' '))) {
    const to = mkdtempSync(join(tmpdir(), 'program-'))
    const got = spawnSync('npm', ['install', '--global', '--prefix', to, '--no-fund', '--no-audit', `${packed(ai, v)}@${v}`], { encoding: 'utf8', shell: win })
    if (got.status) { say[v] = 'cannot be installed: ' + got.stderr.trim().split('\n')[0]; continue }
    const r = spawnSync(tests, ['-test.v', '-test.run', `/^${ai}$`, '-test.skip', '^TestUsage$', '-test.timeout', '5m'], { cwd: 'internal/ai', encoding: 'utf8', env: { ...process.env, ANYOWL_TEST_ANY: '1', ANYOWL_TEST_PATH: win ? to : join(to, 'bin') }, maxBuffer: 1 << 28 })
    const out = r.stdout + r.stderr, wrong = [...out.matchAll(/--- FAIL: (\S+\/\S+)/g)].map(m => m[1]), passed = [...out.matchAll(/--- PASS: (\S+\/\S+)/g)].length
    say[v] = r.status === 0 && passed ? `passed ${passed}` : `NOT ${wrong.join(' ') || 'ended ' + r.status}`
    if (r.status || !passed) console.log(`::group::${v}\n${out.split('\n').filter(l => !/^=== /.test(l)).join('\n').slice(-20000)}\n::endgroup::`)
    console.log(`RESULT ${process.platform} ${ai} ${v} ${say[v]}`)
    rmSync(to, { recursive: true, force: true, maxRetries: 5 })
  }
} else {
  const found = JSON.parse(process.env.NEW), what = found.map(n => `${n.ai} ${n.version}`).join(', ')
  if (process.env.PASSED === 'true') {
    for (const n of found) {
      const at = file(n.ai), text = readFileSync(at, 'utf8')
      writeFileSync(at, text.replace(/"tested": \[(.*?)\]/, (_, l) => `"tested": [${l ? l + ', ' : ''}"${n.version}"]`))
    }
    const branch = 'tested-' + found.map(n => `${n.ai}-${n.version}`).join('-')
    if (run('git', 'ls-remote', '--heads', 'origin', branch)) process.exit(0)
    run('git', 'config', 'user.name', 'github-actions[bot]')
    run('git', 'config', 'user.email', '41898282+github-actions[bot]@users.noreply.github.com')
    run('git', 'switch', '-c', branch)
    run('git', 'commit', '-am', `Tested with ${what}`)
    run('git', 'push', 'origin', branch)
    const words = `Everything that attacks the adapters passed with it on Linux, Windows and a Mac: ${process.env.RUN}`
    try { run('gh', 'pr', 'create', '--title', `Tested with ${what}`, '--body', words) } catch {
      // A repository can forbid its workflows to open pull requests.
      run('gh', 'issue', 'create', '--title', `Tested with ${what}`, '--body', `${words}\n\nMerge the branch \`${branch}\`.`)
    }
  } else {
    const title = `An adapter does not hold ${what}`
    const open = JSON.parse(run('gh', 'issue', 'list', '--state', 'open', '--json', 'title', '--limit', '100'))
    if (!open.some(i => i.title === title)) run('gh', 'issue', 'create', '--title', title, '--body', `The tests failed with the new version: ${process.env.RUN}\n\nUntil an adapter fits, people who have that version are told that it is too new, unless its own check passes.`)
  }
}
