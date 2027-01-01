// Draws the picture of the four ways to add an app, for a light and a dark page: node docs/images/add.mjs
// Each way is a card: what it is, then the few steps in order, so the choice can be made from the picture alone.
import { writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { light, dark } from './colours.mjs'

const out = new URL(process.env.OUT || './', import.meta.url)
const W = 800, H = 448
const n = (v, k = 2) => String(+v.toFixed(k)).replace(/^(-?)0\./, '$1.')

// title, one short line under it, the two colours of its tile, the picture on the tile, and the steps with the width of each
const WAYS = [
  ['A website or program', 'It asks you', '#5b9bff', '#2a62e0',
    '<rect x="-17" y="-14" width="34" height="28" rx="4"/><path d="M-17-7h34"/><path d="M-12.5-10.5h.1M-7.5-10.5h.1" stroke-width="3.4"/><rect x="-9" y="-1" width="18" height="9" rx="4.5"/><circle cx="-3.2" cy="3.5" r="1.7" fill="#fff" stroke="none"/><circle cx="3.2" cy="3.5" r="1.7" fill="#fff" stroke="none"/>',
    [['Owl button', 92], ['K7M2 = K7M2', 116], ['Allow ✓', 84]]],
  ['Your phone', 'Ask from anywhere', '#4fd98a', '#1fa860',
    '<rect x="-10" y="-17" width="20" height="34" rx="4"/><path d="M-3.5 12.5h7"/><rect x="-6" y="-12" width="5" height="5"/><rect x="1" y="-12" width="5" height="5"/><rect x="-6" y="-5" width="5" height="5"/><path d="M2.5-2.5h.1M5.5.5h.1M2.5 3.5h.1" stroke-width="3"/>',
    [['Add an app', 96], ['Scan the QR', 108], ['Allow ✓', 88]]],
  ['An app that asks\nfor an OpenAI key', 'It thinks it asks OpenAI', '#ffa95c', '#ee7422',
    '<circle cx="-7" cy="7" r="8"/><path d="M-1.5 1.5L13-13M8.5-8.5l4.5 4.5M4-4l3.5 3.5"/><circle cx="-7" cy="7" r="2.6"/>',
    [['Add an app', 96], ['Other ways', 96], ['Copy + paste', 100]]],
  ['An app on GitHub', 'From its maker', '#8f7bff', '#5a3fe0',
    '<circle cx="-9" cy="-12" r="4.5"/><circle cx="-9" cy="13" r="4.5"/><circle cx="10" cy="-5" r="4.5"/><path d="M-9-7.5v16M10-.5c0 7-8 6.5-13.5 8"/>',
    [['Add an app', 96], ['Repo address', 112], ['Install', 84]]],
]

const draw = c => {
  const night = c.night
  const card = night ? '#16224d' : '#ffffff', edge = night ? '#33498c' : '#c9d8f8'
  const pill = night ? '#1d3370' : '#eaf1ff', soft = night ? '#a9bdf0' : '#4a5a80'
  const stop = (o, k) => `<stop offset="${o}" stop-color="${k}"/>`
  const ways = WAYS.map(([title, under, top, bottom, picture, steps], i) => {
    const x = 16 + (i % 2) * 388, y = 16 + Math.floor(i / 2) * 216
    let at = x + 24
    const flow = steps.map(([words, w], j) => {
      const s = `<g><rect x="${at}" y="${y + 128}" width="${w}" height="44" rx="22" fill="${pill}"/><text x="${at + w / 2}" y="${y + 156}" font-size="15" font-weight="600" text-anchor="middle">${words}</text></g>`
      at += w
      const arrow = j < steps.length - 1 ? `<path d="M${at + 4} ${y + 150}h12m-5-5 5 5-5 5" fill="none" stroke="${soft}" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>` : ''
      at += 20
      return s + arrow
    }).join('')
    return `<g><rect x="${x}" y="${y + 5}" width="380" height="200" rx="24" fill="#0a1330" opacity="${night ? .35 : .12}"/>
<rect x="${x}" y="${y}" width="380" height="200" rx="24" fill="${card}" stroke="${edge}" stroke-width="1.5"/>
<g transform="translate(${x + 56} ${y + 60})"><rect x="-32" y="-32" width="64" height="64" rx="18" fill="url(#way${i})"/><g fill="none" stroke="#fff" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round">${picture}</g></g>
${title.split('\n').map((line, j, lines) => `<text x="${x + 108}" y="${y + (lines.length > 1 ? 44 + j * 27 : 58)}" font-size="23" font-weight="700">${line}</text>`).join('\n')}
<text x="${x + 108}" y="${y + (title.includes('\n') ? 98 : 86)}" font-size="16.5" fill="${soft}">${under}</text>
${flow}</g>`
  }).join('\n')
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="Four ways to add an app. A website or program: press its owl button, check the four characters match, press Allow. Your phone: Add an app, scan the QR code, press Allow on the computer. An app that asks for an OpenAI key: Add an app, Other ways, copy and paste. AnyOwl answers instead. An app on GitHub: Add an app, enter the repo address, press Install.">
<style>text{font-family:system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif;fill:${c.text}}</style>
<defs><linearGradient id="sky" x2="0" y2="1">${c.sky.map((k, i) => stop(i / 2, k)).join('')}</linearGradient>
${WAYS.map((w, i) => `<linearGradient id="way${i}" x2="0" y2="1">${stop(0, w[2])}${stop(1, w[3])}</linearGradient>`).join('')}</defs>
<rect width="${W}" height="${H}" rx="24" fill="url(#sky)"/>
${ways}
</svg>
`
}
if (process.argv[1] === fileURLToPath(import.meta.url)) { writeFileSync(new URL('add.svg', out), draw(light)); writeFileSync(new URL('add-dark.svg', out), draw(dark)) }
