// Draws the buttons of the front page and of INSTALL.md, and puts the first ones into README.md: node docs/images/buttons.mjs
// A button of the front page opens its part of INSTALL.md. There the buttons are the ways to install, the easiest one first. A way stands
// there only when it works, or marked as not ready yet while it is on its way: to add one, draw it here and write it into INSTALL.md.
import { readFileSync, writeFileSync } from 'node:fs'
import { light } from './colours.mjs'

const at = new URL('.', import.meta.url), root = new URL('../../', at)
// Our own drawings, not the companies' signs.
const box = '<rect x="4" y="7" width="40" height="34" rx="5"/>'
const down = '<path d="M24 6v24M13 20l11 11 11-11M7 41h34"/>', prompt = box + '<path d="M13 18l7 6-7 6M25 31h9"/>'
const systems = [
  ['Windows', box + '<path d="M4 17h40M11 12h.1M17 12h.1"/>'],
  ['Mac', '<rect x="9" y="8" width="30" height="22" rx="4"/><path d="M3 38h42M20 38h8"/>'],
  ['Linux', prompt],
]
// The file, what stands on it, the drawing, and whether it is the easiest way.
const ways = [
  ['download', 'Download', 'The easiest way', down, true],
  ['store', 'Store', 'From Microsoft', '<path d="M8 15h32l-3 27H11zM17 21v-8a7 7 0 0 1 14 0v8"/>', true],
  ['windows-download', 'Download', 'A file to open', down],
  ['powershell', 'PowerShell', 'One line to copy', prompt],
  ['winget', 'WinGet', 'Not ready yet', box + '<path d="M24 14v14M17 22l7 7 7-7"/>'],
  ['homebrew', 'Homebrew', 'If you have it', '<path d="M24 5l18 9v20l-18 9-18-9V14zM6 14l18 9 18-9M24 23v20"/>'],
  ['terminal', 'Terminal', 'One line to copy', prompt],
  ['linux-download', 'Download', 'Ubuntu and Debian', down, true],
  ['linux-terminal', 'Terminal', 'Any Linux', prompt],
  ['linux-rpm', 'RPM', 'Fedora and kin', down],
  ['linux-homebrew', 'Homebrew', 'If you have it', '<path d="M24 5l18 9v20l-18 9-18-9V14zM6 14l18 9 18-9M24 23v20"/>'],
  ['linux-arch', 'Arch', 'Its own source', box + '<path d="M24 34V14M17 21l7-7 7 7"/>'],
]

function draw(file, name, says, icon, main) {
  const ink = main ? '#fff' : light.other
  writeFileSync(new URL(file + '.svg', at), `<svg xmlns="http://www.w3.org/2000/svg" width="263" height="85" viewBox="0 0 260 84" role="img" aria-label="${name}: ${says}">
<style>text { font-family: system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif; fill: ${ink} }</style>
${main ? `<rect width="260" height="84" rx="18" fill="${light.main}"/>` : `<rect x="1.5" y="1.5" width="257" height="81" rx="16.5" fill="none" stroke="${ink}" stroke-width="3"/>`}
<g transform="translate(20 18)" fill="none" stroke="${ink}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round">${icon}</g>
<text x="82" y="41" font-size="25" font-weight="700">${name}</text>
<text x="82" y="64" font-size="16.5">${says}</text>
</svg>
`)
}

const says = 'How to install'
const shown = systems.map(([name, icon]) => {
  const file = name.toLowerCase()
  draw(file, name, says, icon, true)
  return `<a href="INSTALL.md#${file}"><img src="docs/images/${file}.svg" width="263" alt="${name}: ${says}"></a>`
})
const readme = new URL('README.md', root), text = readFileSync(readme, 'utf8')
const next = text.replace(/(<!-- downloads[^>]*-->\n)[^]*?(\n<!-- end of downloads -->)/, (_, a, b) => a + shown.join('\n') + b)
if (!next.includes(shown[0])) throw new Error('README.md has no place for the buttons')
writeFileSync(readme, next)

const install = readFileSync(new URL('INSTALL.md', root), 'utf8')
for (const [file, name, says, icon, main] of ways) {
  draw(file, name, says, icon, main)
  if (!install.includes(`[![${name}: ${says}](docs/images/${file}.svg)](`)) throw new Error(`INSTALL.md has no button "${name}: ${says}"`)
}
