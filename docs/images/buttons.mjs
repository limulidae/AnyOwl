// Draws the three download buttons of the front page and puts them into README.md: node docs/images/buttons.mjs
// pack/VERSION is the newest version that is out. As long as it is "none" there is nothing to download, and the buttons say so. A release
// runs this (pack/texts.sh).
import { readFileSync, writeFileSync } from 'node:fs'
import { light } from './colours.mjs'

const at = new URL('.', import.meta.url), root = new URL('../../', at)
const out = /^\d+\.\d+\.\d+\s*$/.test(readFileSync(new URL('pack/VERSION', root), 'utf8'))
const files = 'https://github.com/limulidae/AnyOwl/releases/latest/download/'
const buttons = [
  // A window, a laptop, a terminal: our own drawings, not the companies' signs.
  ['Windows', 'Download', files + 'AnyOwl-x64.msi', '<rect x="4" y="7" width="40" height="34" rx="5"/><path d="M4 17h40M11 12h.1M17 12h.1"/>'],
  ['Mac', 'Download', files + 'AnyOwl-Mac.zip', '<rect x="9" y="8" width="30" height="22" rx="4"/><path d="M3 38h42M20 38h8"/>'],
  ['Linux', 'How to install', 'INSTALL.md#linux', '<rect x="4" y="7" width="40" height="34" rx="5"/><path d="M13 18l7 6-7 6M25 31h9"/>'],
]
const shown = buttons.map(([name, does, to, icon]) => {
  const says = out ? does : 'Coming soon', file = name.toLowerCase() + '.svg'
  writeFileSync(new URL(file, at), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 260 84" role="img" aria-label="${name}: ${says}">
<style>text { font-family: system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif; fill: #fff }</style>
<rect width="260" height="84" rx="18" fill="${light.main}"/>
<g transform="translate(24 18)" fill="none" stroke="#fff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round">${icon}</g>
<text x="92" y="41" font-size="27" font-weight="700">${name}</text>
<text x="92" y="65" font-size="17">${says}</text>
</svg>
`)
  return `<a href="${out ? to : 'INSTALL.md#' + name.toLowerCase()}"><img src="docs/images/${file}" width="263" alt="${name}: ${says}"></a>`
})
const readme = new URL('README.md', root), text = readFileSync(readme, 'utf8')
const next = text.replace(/(<!-- downloads[^>]*-->\n)[^]*?(\n<!-- end of downloads -->)/, (_, a, b) =>
  a + shown.join('\n') + `\n\n${out ? '' : 'The first version is not out yet. '}[How to install, step by step](INSTALL.md)` + b)
if (!next.includes(shown[0])) throw new Error('README.md has no place for the buttons')
writeFileSync(readme, next)
