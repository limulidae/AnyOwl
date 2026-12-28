// Makes the documentation's pages out of docs/en, docs/zh-TW, spec and adapters: node docs/build.mjs [folder]
// Code in the pages that names a file is that file, which CI runs. A link that leads nowhere stops the build.
import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..'), out = process.argv[2] || join(root, 'site')
const read = f => readFileSync(join(root, f), 'utf8')
const repo = 'https://github.com/limulidae/AnyOwl'
const langs = { en: 'English', 'zh-TW': '中文' }
const say = { en: { copy: 'Copy', copied: 'Copied', menu: 'Pages', other: '中文', edit: 'Change this page' }, 'zh-TW': { copy: '複製', copied: '已複製', menu: '目錄', other: 'English', edit: '修改這一頁' } }
const nav = {
  en: [['Build', [['index', 'Start here'], ['website', 'A website'], ['program', 'A program'], ['agents', 'With a coding agent']]], ['Look up', [['reference', 'The protocol'], ['errors', 'Every error'], ['ways', 'Every way in']]], ['Use', [['use', 'Install and use'], ['safety', 'What it guards']]]],
  'zh-TW': [['串接', [['index', '從這裡開始'], ['website', '網站'], ['program', '程式'], ['agents', '用 AI 寫程式']]], ['查詢', [['reference', '協定'], ['errors', '所有錯誤'], ['ways', '各種管道']]], ['使用', [['use', '安裝和使用'], ['safety', '它擋住什麼']]]],
}

// Pages that are made out of what the program itself uses.

const errors = JSON.parse(read('spec/errors.json'))
const adapters = readdirSync(join(root, 'adapters'), { withFileTypes: true }).filter(d => d.isDirectory()).map(d => {
  const last = readdirSync(join(root, 'adapters', d.name)).filter(f => /^v\d+\.json$/.test(f)).sort((a, b) => parseInt(b.slice(1)) - parseInt(a.slice(1)))[0]
  return JSON.parse(read(`adapters/${d.name}/${last}`))
}).filter(a => a.ai !== 'own')

const cell = s => String(s).replaceAll('|', '\\|')
const made = {
  errors: {
    en: () => `# Every error\n\nAn error has a \`code\` for your program, a \`message\` that says what happened, and a \`fix\` that says what to do. Both are written for the person who uses your app: show them as they are, one after the other. With \`lang\` you choose the language. The number is the HTTP status at the local door, and what follows the arrow is for you.\n\n| Code | What people read |\n| --- | --- |\n${errors.map(e => `| \`${e.code}\`<br>${e.status} | ${cell(e.en)} ${cell(e.fixEn)}${e.devEn ? `<br>→ ${cell(e.devEn)}` : ''} |`).join('\n')}\n\nThe packages add three of their own: \`not_running\` (AnyOwl is not running on this computer), \`refused\` (the person said no) and \`computer_off\` (none of the person's computers is connected to the site).`,
    'zh-TW': () => `# 所有錯誤\n\n每個錯誤都有給程式看的 \`code\`、說發生什麼事的 \`message\`、說接下來怎麼辦的 \`fix\`。後兩個是寫給使用你 app 的人看的，照原樣接在一起顯示就好，語言用 \`lang\` 選。數字是本機的門回的 HTTP 狀態碼，箭頭後面的話是給你看的。\n\n| 代碼 | 使用者看到的話 |\n| --- | --- |\n${errors.map(e => `| \`${e.code}\`<br>${e.status} | ${cell(e.zh)}${cell(e.fixZh)}${e.devZh ? `<br>→ ${cell(e.devZh)}` : ''} |`).join('\n')}\n\n套件自己另外有三個：\`not_running\`（這台電腦的 AnyOwl 沒有在跑）、\`refused\`（使用者拒絕）、\`computer_off\`（使用者沒有任何一台電腦連著這個網站）。`,
  },
  ways: {
    en: () => ways('en'),
    'zh-TW': () => ways('zh-TW'),
  },
}

function ways(lang) {
  const zh = lang === 'zh-TW'
  const heads = zh ? { subscription: '用已經付費的方案，透過官方的程式', local: '自己電腦上的開源模型', key: '用 API key，走官方 API' } : { subscription: 'A plan the person pays for, through the company’s own program', local: 'Open models on the person’s own computer', key: 'An API key, through the company’s own API' }
  const tried = zh ? { '': '還沒有', 'stand-in': '真的程式加假的 AI', real: '真帳號' } : { '': 'not yet', 'stand-in': 'the real program, a stand-in for the AI', real: 'a real account' }
  const top = zh ? '| AI | 官方文件 | 規定怎麼說 | 試過嗎 |' : '| AI | Official documentation | What the rules say | Tried with |'
  const intro = zh ? '# 各種管道\n\nAnyOwl 只走正門：官方的程式、官方的 API，或在自己電腦上跑的模型。這張表從 adapter 直接產生，每一條規定都有人讀過原文，日期寫在後面。這不是法律意見；對外公開的網站請自己看原文，需要時問那家公司。' : '# Every way in\n\nAnyOwl goes by the front door alone: a company’s own program, its own API, or a model on the person’s computer. This table is made out of the adapters. Each rule was read where it stands, on the day given. It is no legal advice: for a public site read the original, and ask the company where it matters.'
  const row = a => `| **${a.name}**<br>${a.company} | [${new URL(a.official).host}](${a.official}) | ${a.terms?.says ? `${cell(zh && a.terms.saysZh || a.terms.says)} ${a.terms.clear ? '' : zh ? '**有不清楚的地方。** ' : '**Not clear in every point.** '}${a.terms.url ? `[${a.terms.read}](${a.terms.url})` : ''}` : '–'} | ${tried[a.tried || '']} |`
  return intro + '\n' + ['subscription', 'local', 'key'].map(w => `\n## ${heads[w]}\n\n${top}\n| --- | --- | --- | --- |\n${adapters.filter(a => a.way === w).sort((a, b) => a.name.localeCompare(b.name)).map(row).join('\n')}\n`).join('') + (zh ? '\n任何支援 OpenAI 格式的服務，也可以在頁面上自己填網址加進來。少了哪一個？[加一個 adapter](' : '\nAny other service that speaks OpenAI’s format can be added on the page by its address. One is missing? [Add an adapter](') + repo + '/tree/main/adapters).'
}

// Markdown, as much of it as these pages use.

const esc = s => s.replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
const slug = s => s.toLowerCase().replace(/[`'’]/g, '').replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-|-$/g, '')
let page, ids, wanted = []

function link(to) {
  if (/^(https?:|#|mailto:)/.test(to)) { if (to[0] === '#') wanted.push([page, page.name, to.slice(1)]); return to }
  const [file, id] = to.split('#')
  const name = file === '../../spec/README.md' ? 'reference' : file.replace(/\.md$/, '')
  if (!nav[page.lang].some(([, l]) => l.some(([n]) => n === name))) throw new Error(`${page.lang}/${page.name}: ${to} leads nowhere`)
  if (id) wanted.push([page, name, id])
  return (name === 'index' ? './' : name + '.html') + (id ? '#' + id : '')
}
const line = s => {
  const kept = []
  const keep = h => `\u0000${kept.push(h) - 1}\u0000`
  s = s.replace(/`([^`]+)`/g, (_, c) => keep(`<code>${esc(c)}</code>`)).replaceAll('<br>', () => keep('<br>'))
  s = esc(s).replace(/\[((?:[^\][]|\u0000)+)\]\(([^)]+)\)/g, (_, t, to) => keep(`<a href="${esc(link(to.replaceAll('&amp;', '&')))}">${t}</a>`)).replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
  while (/\u0000\d+\u0000/.test(s)) s = s.replace(/\u0000(\d+)\u0000/g, (_, i) => kept[i])
  return s
}
const code = (body, kind) => `<div class="code"><button type="button" class="copy">${say[page.lang].copy}</button><pre tabindex="0"><code class="${kind || 'text'}">${colour(body, kind)}</code></pre></div>`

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
        else if (m = /^- \[(.+)\]\(\.\.\/\.\.\/(.+)\)$/.exec(lines[i++])) tabs.push({ title: m[1], html: `<p class="from"><a href="${repo}/blob/main/${m[2]}">${m[2]}</a></p>` + code(read(m[2]).trimEnd(), kindOf(m[2])) })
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
      // "## 問 <!-- asking -->": the same address in every language.
      const [, shown, named] = /^(.*?)(?: <!-- (\S+) -->)?$/.exec(m[2])
      const id = named || slug(shown), n = m[1].length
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
const pages = {}, plain = {}
for (const lang of Object.keys(langs)) {
  for (const [, list] of nav[lang]) for (const [name] of list) {
    const file = name === 'reference' && lang === 'en' ? 'spec/README.md' : `docs/${lang}/${name}.md`
    if (made[name]) writeFileSync(join(root, file), made[name][lang]() + '\n')
    const text = read(file)
    page = { lang, name, file: made[name] ? null : file, parts: [] }
    ids = new Set()
    page.html = markdown(text)
    page.ids = ids
    pages[`${lang}/${name}`] = page
    plain[`${lang}/${name}`] = text
  }
}
for (const [from, name, id] of wanted) if (!pages[`${from.lang}/${name}`].ids.has(id)) throw new Error(`${from.lang}/${from.name}: ${name}#${id} is not there`)

// What the protocol's machine-readable half knows, the pages in both languages have to know too.
const fields = new Set()
const gather = v => { if (v && typeof v === 'object') { if (v.properties) Object.keys(v.properties).forEach(k => fields.add(k)); Object.values(v).forEach(gather) } }
gather(JSON.parse(read('spec/messages.schema.json')))
gather(JSON.parse(read('spec/http.openapi.json')))
for (const lang of Object.keys(langs)) {
  const missing = [...fields].filter(f => !new RegExp('[\`"{ ]' + f + '[\`"?:, }=]').test(plain[`${lang}/reference`]))
  if (missing.length) throw new Error(`${lang}/reference says nothing of: ${missing.join(', ')}`)
}

const at = (lang, name) => `${lang}/${name === 'index' ? 'index' : name}.html`
for (const p of Object.values(pages)) {
  const other = p.lang === 'en' ? 'zh-TW' : 'en', words = say[p.lang]
  const to = n => n === 'index' ? './' : n + '.html'
  const flat = nav[p.lang].flatMap(([, l]) => l), k = flat.findIndex(([n]) => n === p.name), next = flat[k + 1]
  const html = `<!doctype html>
<html lang="${p.lang}">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${esc(p.name === 'index' ? 'AnyOwl' : p.title + ' · AnyOwl')}</title>
<meta name="description" content="${esc(p.html.replace(/<h1.*?<\/h1>/s, '').replace(/<[^>]+>/g, '').trim().slice(0, 150).replace(/\s+/g, ' '))}">
<link rel="icon" href="../icon.svg">
<link rel="stylesheet" href="../docs.css">
<link rel="alternate" hreflang="${other}" href="../${at(other, p.name)}">
<script src="../docs.js" defer></script>
<header><a class="mark" href="./"><img src="../icon.svg" alt="" width="24" height="24">AnyOwl</a><button type="button" class="menu" aria-expanded="false" aria-controls="nav">${words.menu}</button><span class="end"><a href="${repo}">GitHub</a><a href="../${at(other, p.name)}" lang="${other}" hreflang="${other}">${words.other}</a></span></header>
<div class="whole">
<nav id="nav">${nav[p.lang].map(([t, l]) => `<b>${esc(t)}</b>${l.map(([n, w]) => `<a href="${to(n)}"${n === p.name ? ' aria-current="page"' : ''}>${esc(w)}</a>`).join('')}`).join('')}</nav>
<main>
${p.html}
<footer>${next ? `<a class="next" href="${to(next[0])}">${esc(next[1])} →</a>` : ''}${p.file ? `<a href="${repo}/edit/main/${p.file}">${words.edit}</a>` : ''}</footer>
</main>
<aside>${p.parts.length > 2 ? p.parts.map(([id, t]) => `<a href="#${id}">${esc(t.replaceAll('`', ''))}</a>`).join('') : ''}</aside>
</div>
</html>
`
  const file = join(out, at(p.lang, p.name))
  mkdirSync(dirname(file), { recursive: true })
  writeFileSync(file, html)
}
for (const f of ['docs.css', 'docs.js']) cpSync(join(root, 'docs', f), join(out, f))
cpSync(join(root, 'internal/web/page/icon.svg'), join(out, 'icon.svg'))
if (existsSync(join(root, 'docs/images'))) cpSync(join(root, 'docs/images'), join(out, 'images'), { recursive: true })
cpSync(join(root, 'llms.txt'), join(out, 'llms.txt'))
for (const f of readdirSync(join(root, 'spec')).filter(f => f.endsWith('.json'))) cpSync(join(root, 'spec', f), join(out, 'spec', f))
writeFileSync(join(out, 'index.html'), `<!doctype html><meta charset="utf-8"><title>AnyOwl</title><script>location.replace(/^zh/i.test(navigator.language) ? 'zh-TW/' : 'en/')</script><a href="en/">English</a> <a href="zh-TW/">中文</a>\n`)
writeFileSync(join(out, '.nojekyll'), '')
console.log(`${Object.keys(pages).length} pages in ${out}`)
