// Draws the picture of the front page, for a light and a dark page: node docs/images/how.mjs
// Names stand in it only for AIs that were tested; the number is the number of adapters.
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'

const at = new URL('.', import.meta.url)
const all = readdirSync(new URL('../../adapters/', at), { withFileTypes: true }).filter(d => d.isDirectory() && d.name !== 'own').length
const shown = ['Claude', 'ChatGPT', 'Ollama']
const owl = readFileSync(new URL('../../internal/web/page/icon.svg', at), 'utf8').replace(/<\/?svg[^>]*>/g, '')
  .replace(/<path d="m8.6[^>]*>/, '<circle cx="10" cy="15.5" r="2.9" fill="#12332b"/><circle cx="22" cy="15.5" r="2.9" fill="#12332b"/><circle cx="11" cy="14.4" r="1" fill="#fff"/><circle cx="23" cy="14.4" r="1" fill="#fff"/>')

// The apps: a note, a chat, a letter, a day, a picture, and whatever comes next.
const icons = [
  '<path d="M14 40l3-10L36 11l7 7L24 37z"/><path d="M32 15l7 7"/>',
  '<path d="M10 14h34v22H25l-9 8v-8h-6z"/><path d="M19 25h.1M27 25h.1M35 25h.1"/>',
  '<path d="M9 14h36v26H9z"/><path d="M10 15l17 14 17-14"/>',
  '<path d="M11 14h32v29H11zM11 23h32M19 10v7M35 10v7"/>',
  '<path d="M10 12h34v30H10z"/><path d="M10 37l11-11 8 8 5-5 10 9"/><circle cx="34" cy="21" r="3"/>',
  '<path d="M27 15v24M15 27h24"/>',
]
const draw = c => {
  const chips = [...shown, `+ ${all - shown.length} more`].map((name, i) => {
    const y = 176 + i * 68, more = i === shown.length
    return `<path d="M242 ${y + 27}C300 ${y + 27} 300 306 338 306" class="wire"/>` +
      `<rect x="36" y="${y}" width="206" height="54" rx="27" class="${more ? 'more' : 'box'}"/><text x="139" y="${y + 36}" class="${more ? 'chip on' : 'chip'}">${name}</text>`
  }).join('\n')
  const apps = icons.map((d, i) => {
    const x = 568 + (i % 2) * 104, y = 172 + Math.floor(i / 2) * 92, more = i === 5
    return (i % 2 ? '' : `<path d="M462 306C510 306 510 ${y + 40} 568 ${y + 40}" class="wire"/>`) + (i % 2 ? `<path d="M648 ${y + 40}h24" class="wire"/>` : '') +
      `<rect x="${x}" y="${y}" width="80" height="80" rx="20" class="${more ? 'more' : 'box'}"/><g transform="translate(${x + 13} ${y + 13})" class="icon${more ? ' on' : ''}">${d}</g>`
  }).join('\n')
  const steps = ['Install AnyOwl', 'Press Allow', 'Use your AI'].map((t, i) => {
    const x = [36, 312, 556][i]
    return `<circle cx="${x + 21}" cy="511" r="21" class="dot"/><text x="${x + 21}" y="520" class="n">${i + 1}</text><text x="${x + 54}" y="520" class="step">${t}</text>`
  }).join('\n')
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 564" role="img" aria-label="Install AnyOwl once, and any app can use the AI you have: Claude, ChatGPT, Ollama and ${all - shown.length} more on one side, all kinds of apps on the other, and AnyOwl on your computer between them. 1. Install AnyOwl. 2. Press Allow. 3. Use your AI.">
<style>
text { font-family: system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif; fill: ${c.text}; text-anchor: middle }
.title { font-size: 36px; font-weight: 700 } .head { font-size: 26px; font-weight: 600; fill: ${c.soft} } .chip { font-size: 27px; font-weight: 600 } .name { font-size: 34px; font-weight: 700 }
.small { font-size: 24px; fill: ${c.soft} } .step { font-size: 27px; font-weight: 600; text-anchor: start } .n { font-size: 25px; font-weight: 700; fill: ${c.onmain} } .chip.on { fill: ${c.main} }
.page { fill: ${c.page} } .box { fill: ${c.box}; stroke: ${c.line}; stroke-width: 2 } .more { fill: none; stroke: ${c.main}; stroke-width: 2.5; stroke-dasharray: 7 6 }
.wire { fill: none; stroke: ${c.wire}; stroke-width: 5; stroke-linecap: round } .icon { fill: none; stroke: ${c.text}; stroke-width: 3.6; stroke-linecap: round; stroke-linejoin: round } .icon.on { stroke: ${c.main} }
.ring { fill: ${c.box}; stroke: ${c.main}; stroke-width: 6 } .dot { fill: ${c.main} } .rule { stroke: ${c.line}; stroke-width: 2 }
</style>
<rect class="page" width="800" height="564" rx="28"/>
<text x="400" y="66" class="title">Install it once. Any app can use your AI.</text>
<text x="139" y="146" class="head">The AI you have</text>
<text x="660" y="146" class="head">Any app</text>
${chips}
${apps}
<circle cx="400" cy="306" r="78" class="ring"/>
<svg x="342" y="246" width="116" height="116" viewBox="0 0 32 32">${owl}</svg>
<text x="400" y="424" class="name">AnyOwl</text>
<path d="M36 468h728" class="rule"/>
${steps}
</svg>
`
}
writeFileSync(new URL('how.svg', at), draw({ page: '#eef4ef', box: '#fff', line: '#cfdad3', text: '#14211c', soft: '#4c5b54', main: '#0f6b50', onmain: '#fff', wire: '#7dbfa6' }))
writeFileSync(new URL('how-dark.svg', at), draw({ page: '#17211c', box: '#0e1512', line: '#3a4b43', text: '#eef5f1', soft: '#aebcb5', main: '#6fd3ad', onmain: '#0e1512', wire: '#3f8a70' }))
