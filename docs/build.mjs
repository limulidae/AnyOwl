// Makes the documentation's pages out of docs, spec and adapters: node docs/build.mjs [folder]
// Code in the pages that names a file is that file, which CI runs. A link that leads nowhere stops the build.
import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..'), [folder, ...more] = process.argv.slice(2), out = folder || join(root, 'site')
if (more.length || folder?.startsWith('-')) { console.error('use: node docs/build.mjs [folder]'); process.exit(1) }
const read = f => readFileSync(join(root, f), 'utf8')
const repo = 'https://github.com/limulidae/AnyOwl'
const nav = [
  ['Build', [['index', 'Start here'], ['website', 'A website'], ['program', 'A program'], ['phone', 'An app on the phone'], ['agents', 'With a coding agent']]],
  ['Look up', [['reference', 'The protocol'], ['afar', 'The protocol for phones'], ['apps', 'Apps in a repository'], ['errors', 'All errors'], ['ways', 'Supported AIs']]],
  ['Use', [['install', 'Install'], ['use', 'Use AnyOwl'], ['safety', 'Safety'], ['privacy', 'Privacy']]],
]

// Pages that are made out of what the program itself uses.

const errors = JSON.parse(read('spec/errors.json'))
const adapters = readdirSync(join(root, 'adapters'), { withFileTypes: true }).filter(d => d.isDirectory()).map(d => {
  const last = readdirSync(join(root, 'adapters', d.name)).sort((a, b) => b.localeCompare(a, 'en', { numeric: true }))[0]
  return JSON.parse(read(`adapters/${d.name}/${last}`))
}).filter(a => a.ai !== 'own')

const cell = s => String(s).replaceAll('|', '\\|')
const made = {
  errors: () => `# All errors

Every error has three parts. \`code\` is for your program. \`message\` says what happened, and \`fix\` says what to do. These two are for the person who uses your app: show them one after the other. They are in English. If your app speaks another language, write your own text for each \`code\`.

The number is the HTTP status that programs on the same computer get. The text after the arrow is for you, the developer.

| Code | What people read |
| --- | --- |
${errors.map(e => `| \`${e.code}\`<br>${e.status} | ${cell(e.message)} ${cell(e.fix)}${e.dev ? `<br>→ ${cell(e.dev)}` : ''} |`).join('\n')}

The packages add three codes of their own: \`not_running\` (AnyOwl is not running on this computer), \`refused\` (the person did not allow the app) and \`computer_off\` (no computer of this person is connected to the website). An app on a phone [has a few more](phone.md#in-a-web-app).
`,
  ways: () => {
    const heads = { subscription: 'With a plan the person already pays for', local: 'Open models on the person’s own computer', key: 'With an API key' }
    const row = a => `| **${a.name}**<br>${a.company} | [${new URL(a.official).host}](${a.official}) | ${a.terms?.says ? `${cell(a.terms.says)} ${a.terms.clear ? '' : '**Not fully clear.** '}${a.terms.url ? `[${a.terms.read}](${a.terms.url})` : ''}` : '–'} |`
    return `# Supported AIs

AnyOwl uses only official ways: a company’s own program, a company’s own API, or a model on the person’s computer. This table is made from the adapters. We read the rules of each company on the date shown. This is not legal advice. For a public website, read the original rules, and ask the company if something is important for you.

| You use | Supported |
| --- | --- |
| Plans, through the company's own program | Claude Code, Codex, GitHub Copilot, Grok Build, OpenCode, Antigravity |
| Open models on the computer | Ollama, LM Studio, llama.cpp, vLLM and more |
| API keys | Claude, OpenAI, Gemini, Mistral, DeepSeek, Grok, OpenRouter and more, or any address that uses the OpenAI format |

If a company's rules forbid the use from other programs, AnyOwl has no adapter for it. Each AI is described in one JSON file, so you can [add an AI](${repo}/tree/main/adapters) without changing any code.

**Good to know.** OpenCode cannot be kept inside a folder, so it works in one only if you let the app run every command. On a Mac, GitHub Copilot's own program needs an Apple chip.

Something does not work? [Tell us](${repo}/issues).

**Read the rules before you open a public website.** You may run a company's own program with your own plan on your own computer. But Anthropic does not allow developers to route requests through their users' plans, and OpenAI recommends API keys for automation. If people other than you and your friends will use your app, ask the company first.
${['subscription', 'local', 'key'].map(w => `
## ${heads[w]}

| AI | Official documentation | What the rules say |
| --- | --- | --- |
${adapters.filter(a => a.way === w).sort((a, b) => a.name.localeCompare(b.name)).map(row).join('\n')}
`).join('')}
You can also add any other service that uses the OpenAI format: enter its address on the AnyOwl page. Is one missing? [Add an adapter](${repo}/tree/main/adapters).
`
  },
}

// Markdown, as much of it as these pages use.

const esc = s => s.replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
const slug = s => s.toLowerCase().replace(/[`'’]/g, '').replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-|-$/g, '')
let page, ids, wanted = []

function link(to) {
  if (/^(https?:|#|mailto:)/.test(to)) { if (to[0] === '#') wanted.push([page, page.name, to.slice(1)]); return to }
  const [file, id] = to.split('#')
  const name = /^(\.\.\/spec\/)?README\.md$/.test(file) ? 'reference' : file === '../spec/phone.md' ? 'afar' : file === '../spec/apps.md' ? 'apps' : file === '../INSTALL.md' ? 'install' : file.replace(/^(\.\.\/)?docs\/|\.md$/g, '')
  if (!nav.some(([, l]) => l.some(([n]) => n === name))) throw new Error(`${page.name}: ${to} leads nowhere`)
  if (id) wanted.push([page, name, id])
  return (name === 'index' ? './' : name + '.html') + (id ? '#' + id : '')
}
const line = s => {
  const kept = []
  const keep = h => `\u0000${kept.push(h) - 1}\u0000`
  s = s.replace(/`([^`]+)`/g, (_, c) => keep(`<code>${esc(c)}</code>`)).replaceAll('<br>', () => keep('<br>'))
  s = esc(s).replace(/!\[([^\]]*)\]\(([^)]+)\)/g, (_, alt, src) => keep(`<img src="${src.replace(/^docs\//, '')}" alt="${alt}">`)).replace(/\[((?:[^\][]|\u0000)+)\]\(([^)]+)\)/g, (_, t, to) => keep(`<a href="${esc(link(to.replaceAll('&amp;', '&')))}">${t}</a>`)).replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
  while (/\u0000\d+\u0000/.test(s)) s = s.replace(/\u0000(\d+)\u0000/g, (_, i) => kept[i])
  return s
}
const code = (body, kind) => `<div class="code"><button type="button" class="copy">Copy</button><pre tabindex="0"><code class="${kind || 'text'}">${colour(body, kind)}</code></pre></div>`

// Comments and texts stand back or out; that is all the colour code needs here.
function colour(s, kind) {
  const hash = ['python', 'sh', 'powershell', 'py'].includes(kind)
  if (!kind || kind === 'text') return esc(s)
  const parts = hash ? /("""[\s\S]*?"""|f?"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(?:^|(?<=\s))#[^\n]*)/g : /(`(?:\\.|[^`\\])*`|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(?:^|(?<=[\s;{(]))\/\/[^\n]*|\/\*[\s\S]*?\*\/)/g
  return s.split(parts).map((p, i) => i % 2 ? `<span class="${/^(#|\/\/|\/\*)/.test(p) ? 'c' : 's'}">${esc(p)}</span>` : esc(p)).join('')
}
const kindOf = f => ({ mjs: 'js', js: 'js', py: 'python', php: 'php', cs: 'cs', java: 'java', go: 'go', json: 'json' })[f.split('.').pop()] || 'text'

function markdown(text) {
  const lines = text.split('\n'), html = []
  let i = 0
  const fence = () => {
    const [, kind, title] = /^```(\S*)\s*(.*)$/.exec(lines[i++])
    const body = []
    while (lines[i] !== '```') { if (i >= lines.length) throw new Error(`${page.name}: a fence is open`); body.push(lines[i++]) }
    i++
    return { title, html: code(body.join('\n'), kind) }
  }
  while (i < lines.length) {
    const l = lines[i]
    if (!l.trim()) { i++; continue }
    let m
    if (l.startsWith('```')) { html.push(fence().html); continue }
    if (l === '<!-- tabs -->') {
      const tabs = []
      for (i++; lines[i] !== '<!-- /tabs -->';) {
        if (lines[i].startsWith('```')) tabs.push(fence())
        else if (m = /^- \[(.+)\]\(\.\.\/(.+)\)$/.exec(lines[i++])) tabs.push({ title: m[1], html: `<p class="from"><a href="${repo}/blob/main/${m[2]}">${m[2]}</a></p>` + code(read(m[2]).trimEnd(), kindOf(m[2])) })
      }
      i++
      const n = html.length
      html.push(`<div class="tabs"><div role="tablist">${tabs.map((t, k) => `<button type="button" role="tab" id="t${n}-${k}" aria-controls="p${n}-${k}" aria-selected="${!k}" tabindex="${k ? -1 : 0}">${esc(t.title)}</button>`).join('')}</div>${tabs.map((t, k) => `<div role="tabpanel" id="p${n}-${k}" aria-labelledby="t${n}-${k}"${k ? ' hidden' : ''}>${t.html}</div>`).join('')}</div>`)
      continue
    }
    if (l === '<!-- cards -->') {
      const cards = []
      for (i++; lines[i] !== '<!-- /cards -->'; i++) {
        if (m = /^\[(.+)\]\((.+)\)$/.exec(lines[i])) cards.push([m[1], m[2], []])
        else if (lines[i].trim()) cards.at(-1)[2].push(lines[i])
      }
      i++
      html.push(`<div class="cards">${cards.map(([t, to, w]) => `<a href="${link(to)}"><b>${esc(t)}</b><span>${esc(w.join(' '))}</span></a>`).join('')}</div>`)
      continue
    }
    if (m = /^(#{1,3}) (.+)$/.exec(l)) {
      const shown = m[2], id = slug(shown), n = m[1].length
      if (ids.has(id)) throw new Error(`${page.name}: ${id} is there twice`)
      ids.add(id)
      if (n === 1) page.title = shown
      if (n === 2) page.parts.push([id, shown])
      html.push(n === 1 ? `<h1>${line(shown)}</h1>` : `<h${n} id="${id}">${line(shown)}<a class="here" href="#${id}" aria-label="#">#</a></h${n}>`)
      i++
      continue
    }
    if (l.startsWith('|')) {
      const rows = []
      while (lines[i]?.startsWith('|')) rows.push(lines[i++].slice(1, -1).split(/(?<!\\)\|/).map(c => c.trim().replaceAll('\\|', '|')))
      const head = rows[0], body = rows.slice(2)
      html.push(`<div class="table" tabindex="0"><table class="c${head.length}">${head.some(Boolean) ? `<thead><tr>${head.map(c => `<th>${line(c)}</th>`).join('')}</tr></thead>` : ''}<tbody>${body.map(r => `<tr>${r.map((c, k) => `<td${head[k] ? ` data-of="${esc(head[k])}"` : ''}>${line(c)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`)
      continue
    }
    if (l.startsWith('- ')) {
      const items = []
      while (lines[i]?.startsWith('- ')) items.push(lines[i++].slice(2))
      html.push(`<ul>${items.map(t => `<li>${line(t)}</li>`).join('')}</ul>`)
      continue
    }
    if (/^\d+\. /.test(l)) {
      const items = []
      while (/^\d+\. /.test(lines[i] ?? '')) items.push(lines[i++].replace(/^\d+\. /, ''))
      html.push(`<ol>${items.map(t => `<li>${line(t)}</li>`).join('')}</ol>`)
      continue
    }
    if (l.startsWith('> ')) {
      const q = []
      while (lines[i]?.startsWith('> ')) q.push(lines[i++].slice(2))
      html.push(`<blockquote>${line(q.join(' '))}</blockquote>`)
      continue
    }
    const p = []
    while (lines[i]?.trim() && !/^(#{1,3} |```|<!-- |\||- |> )/.test(lines[i])) p.push(lines[i++])
    if (!p.length) throw new Error(`${page.name}: "${l}" is not understood`)
    html.push(`<p>${line(p.join(' '))}</p>`)
  }
  return html.join('\n')
}

// What is made is kept beside the other pages, so that it can be read on GitHub too. CI sees to it that it is not old.
rmSync(out, { recursive: true, force: true })
mkdirSync(out, { recursive: true })
const pages = {}
let reference
for (const [, list] of nav) for (const [name] of list) {
  const file = name === 'reference' ? 'spec/README.md' : name === 'afar' ? 'spec/phone.md' : name === 'apps' ? 'spec/apps.md' : name === 'install' ? 'INSTALL.md' : `docs/${name}.md`
  if (made[name]) writeFileSync(join(root, file), made[name]())
  const text = read(file)
  if (name === 'reference') reference = text
  page = { name, file: made[name] ? null : file, parts: [] }
  ids = new Set()
  page.html = markdown(text)
  page.ids = ids
  pages[name] = page
}
for (const [from, name, id] of wanted) if (!pages[name].ids.has(id)) throw new Error(`${from.name}: ${name}#${id} is not there`)

// What the protocol's machine-readable half knows, the page has to know too.
const fields = new Set()
const gather = v => { if (v && typeof v === 'object') { if (v.properties) Object.keys(v.properties).forEach(k => fields.add(k)); Object.values(v).forEach(gather) } }
gather(JSON.parse(read('spec/messages.schema.json')))
gather(JSON.parse(read('spec/http.openapi.json')))
const missing = [...fields].filter(f => !new RegExp('[\`"{ ]' + f + '[\`"?:, }=]').test(reference))
if (missing.length) throw new Error(`spec/README.md says nothing of: ${missing.join(', ')}`)

for (const p of Object.values(pages)) {
  const to = n => n === 'index' ? './' : n + '.html'
  const flat = nav.flatMap(([, l]) => l), k = flat.findIndex(([n]) => n === p.name), next = flat[k + 1]
  const html = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${esc(p.name === 'index' ? 'AnyOwl' : p.title + ' · AnyOwl')}</title>
<meta name="description" content="${esc(p.html.replace(/<h1.*?<\/h1>/s, '').replace(/<[^>]+>/g, '').trim().slice(0, 150).replace(/\s+/g, ' '))}">
<link rel="icon" href="icon.svg">
<link rel="stylesheet" href="docs.css">
<script src="docs.js" defer></script>
<header><a class="mark" href="./"><img src="icon.svg" alt="" width="24" height="24">AnyOwl</a><button type="button" class="menu" aria-expanded="false" aria-controls="nav">Pages</button><span class="end"><a href="${repo}">GitHub</a></span></header>
<div class="whole">
<nav id="nav">${nav.map(([t, l]) => `<b>${esc(t)}</b>${l.map(([n, w]) => `<a href="${to(n)}"${n === p.name ? ' aria-current="page"' : ''}>${esc(w)}</a>`).join('')}`).join('')}</nav>
<main>
${p.html}
<footer>${next ? `<a class="next" href="${to(next[0])}">${esc(next[1])} →</a>` : ''}${p.file ? `<a href="${repo}/edit/main/${p.file}">Edit this page</a>` : ''}</footer>
</main>
<aside>${p.parts.length > 2 ? p.parts.map(([id, t]) => `<a href="#${id}">${esc(t.replaceAll('`', ''))}</a>`).join('') : ''}</aside>
</div>
</html>
`
  const file = join(out, p.name + '.html')
  writeFileSync(file, html)
}
for (const f of ['docs.css', 'docs.js']) cpSync(join(root, 'docs', f), join(out, f))
cpSync(join(root, 'internal/web/page/icon.svg'), join(out, 'icon.svg'))
if (existsSync(join(root, 'docs/images'))) cpSync(join(root, 'docs/images'), join(out, 'images'), { recursive: true })
cpSync(join(root, 'llms.txt'), join(out, 'llms.txt'))
for (const f of readdirSync(join(root, 'spec')).filter(f => f.endsWith('.json'))) cpSync(join(root, 'spec', f), join(out, 'spec', f))
writeFileSync(join(out, '.nojekyll'), '')
console.log(`${Object.keys(pages).length} pages in ${out}`)
