// The owl is drawn once, in internal/web/page/icon.svg. This puts it everywhere else: node pack/icons/draw.mjs
// It needs rsvg-convert, from librsvg. With "check" it draws nothing and says whether a picture still shows another owl.
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'

process.chdir(new URL('../..', import.meta.url).pathname.replace(/^\/([A-Z]:)/, '$1'))
const read = f => readFileSync(f), text = f => readFileSync(f, 'utf8'), check = process.argv[2] === 'check'
const from = 'internal/web/page/icon.svg', owl = text(from).replace(/<style>.*?<\/style>/, ''), inner = owl.replace(/<\/?svg[^>]*>/g, '').replace(/ class="\w+"/g, '').trim()
// Where there are few dots, the light in the eyes only makes them dull.
const small = owl.replace(/<circle class="glint"[^>]*>/g, '').replace(/(<circle class="pupil"[^>]*) r="[\d.]+"/g, '$1 r="3.5"')
const sizes = [16, 24, 32, 44, 48, 50, 64, 128, 150, 256, 512, 1024], drawn = createHash('sha256').update(text(from).replace(/\r/g, '')).digest('hex')
const whole = text('docs/images/whole.svg').replace(/(<svg x="198"[^>]*>).*?(<\/svg>)/, (_, a, b) => a + inner + b)
const wrong = []

if (check) {
  if (text('pack/icons/drawn-from').trim() !== drawn) wrong.push('pack/icons')
  if (whole !== text('docs/images/whole.svg')) wrong.push('docs/images/whole.svg')
} else {
  for (const n of sizes) writeFileSync(`pack/icons/${n}.png`, execFileSync('rsvg-convert', ['-w', n, '-h', n], { input: n < 32 ? small : owl }))
  writeFileSync('internal/boot/owl.png', read('pack/icons/256.png'))
  execFileSync('go', ['run', './pack/looks', 'mac', 'internal/boot/owl.icns'])
  writeFileSync('docs/images/whole.svg', whole)
  execFileSync('node', ['docs/images/how.mjs'])
  writeFileSync('pack/icons/drawn-from', drawn + '\n')
}
if (!read('internal/boot/owl.png').equals(read('pack/icons/256.png'))) wrong.push('internal/boot/owl.png')
// The owl on the page moves its eyes, so it is drawn there in parts. At rest it is the same one.
const page = text('internal/web/page/home.js'), eye = { pupil: /class: 'pupil', cx: x, cy: ([\d.]+), r: ([\d.]+)/.exec(page), glint: /class: 'glint', cx: x \+ 1, cy: ([\d.]+), r: ([\d.]+)/.exec(page) }
for (const [what, m] of Object.entries(eye)) if (!m || !owl.includes(`<circle class="${what}" cx="${what === 'glint' ? 11 : 10}" cy="${m[1]}" r="${m[2]}"`)) wrong.push('the ' + what + ' in internal/web/page/home.js')
for (const [, d] of owl.matchAll(/<path d="([^"]+)"/g)) if (!page.includes(d)) wrong.push('internal/web/page/home.js')
// The owl beside the clock is drawn by the program itself. It has the same head and beak, and the eyes at the same place.
const beside = text('internal/tray/draw.go')
for (const [, d] of owl.matchAll(/<path d="([^"]+)"/g)) if (!beside.includes(`"${d}"`)) wrong.push('internal/tray/draw.go')
for (const [, x, y, r] of owl.matchAll(/<circle(?: class="pupil")? cx="(\d+)" cy="([\d.]+)" r="(6|2\.9)"/g)) if (!beside.includes(r === '6' ? `round(${x}, ${y}, ${r}, eye)` : `round(${x}, ${y}, pupil, dark)`)) wrong.push('an eye in internal/tray/draw.go')
if (wrong.length) { console.error('another owl: ' + wrong.join(', ')); process.exit(1) }
console.log('ok   one owl everywhere')
