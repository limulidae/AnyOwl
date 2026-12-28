// See watch.yml. `look` prints new=[{ai, package, version}]; `tell` opens a pull request or an issue.
import { execFileSync } from 'node:child_process'
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'

// Those whose attacks run in internal/ai/cli_test.go.
const packages = { claude: '@anthropic-ai/claude-code', codex: '@openai/codex' }
const file = ai => `adapters/${ai}/` + readdirSync(`adapters/${ai}`).filter(f => /^v\d+\.json$/.test(f)).sort((a, b) => parseInt(b.slice(1)) - parseInt(a.slice(1)))[0]
const run = (c, ...a) => execFileSync(c, a, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim()

if (process.argv[2] === 'look') {
  const found = []
  for (const [ai, name] of Object.entries(packages)) {
    const { version } = await (await fetch(`https://registry.npmjs.org/${name}/latest`)).json()
    if (!/^\d+(\.\d+)+$/.test(version)) throw new Error(`${name}: ${version}`)
    if (!JSON.parse(readFileSync(file(ai))).program.tested.includes(version)) found.push({ ai, package: name, version })
  }
  console.log('new=' + JSON.stringify(found))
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
