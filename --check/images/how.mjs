// Draws the moving picture of the front page, for a light and a dark page: node docs/images/how.mjs
// Any app can use any AI, and everything goes through the owl. First the mail asks one AI and gets its answer, then the same mail
// asks another one, then all the apps ask at once. Where nothing may move, the picture stands still in the middle of that.
// Every name in it is an AI that has an adapter.
import { readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { light, dark } from './colours.mjs'

const repo = new URL(process.env.REPO || '../../', import.meta.url), out = new URL(process.env.OUT || './', import.meta.url)
const [head, white1, white2, pupil1, pupil2, glint1, glint2, beak] = readFileSync(new URL('internal/web/page/icon.svg', repo), 'utf8').replace(/<style>.*?<\/style>| class="\w+"/g, '').match(/<(path|circle)[^>]*>/g)
const W = 800, H = 480, OWL = { x: 372, y: 250, s: 7.8 }
const n = (v, k = 2) => String(+v.toFixed(k)).replace(/^(-?)0\./, '$1.')
const clamp = p => Math.max(0, Math.min(1, p)), mix = (a, b, p) => a + (b - a) * p
const soft = p => p * p * (3 - 2 * p), out3 = p => 1 - (1 - p) ** 3
const part = (t, a, b, ease = soft) => ease(b > a ? clamp((t - a) / (b - a)) : +(t >= b))
const during = (t, a, b, up = .3, down = .4) => part(t, a, a + up) * (1 - part(t, b, b + down))

// ---- who is there: x, y, size and how near it is (1: near, less: far away and pale)
const APPS = {
  mail: [98, 136, 76, 1, '#5b9bff', '#2a62e0', '<rect x="-13" y="-9.5" width="26" height="19" rx="3.5"/><path d="M-12-7L0 3 12-7"/>'],
  photo: [200, 62, 48, .95, '#38cfe0', '#128fb4', '<rect x="-13" y="-10" width="26" height="20" rx="4"/><path d="M-12 6l7-7 6 6 4-4 7 6"/><circle cx="5.5" cy="-4" r="2.2"/>'],
  calendar: [194, 224, 46, .95, '#ff8378', '#e5483f', '<rect x="-12" y="-10" width="24" height="22" rx="4"/><path d="M-12-3h24M-5.500-13v5M5.500-13v5"/><path d="M-5 4h.1M0 4h.1M5 4h.1" stroke-width="3.2"/>'],
  chat: [68, 270, 64, 1, '#4fd98a', '#1fa860', '<path d="M-8-10H8a5 5 0 0 1 5 5v5a5 5 0 0 1-5 5H-1l-6 6V5h-1a5 5 0 0 1-5-5v-5a5 5 0 0 1 5-5z"/><path d="M-6-2.500h.1M0-2.500h.1M6-2.500h.1" stroke-width="3.4"/>'],
  code: [156, 330, 60, 1, '#8f7bff', '#5a3fe0', '<path d="M-6-8l-8 8 8 8M6-8l8 8-8 8M2.500-11l-5 22"/>'],
  shop: [82, 412, 48, .95, '#ff8fc0', '#e0488e', '<path d="M-10-5h20l1.500 16h-23zM-5-5v-2a5 5 0 0 1 10 0v2"/>'],
  map: [222, 426, 40, .85, '#7ed957', '#3e9f2f', '<path d="M0 13C-7 5-9.500 1-9.500-3.500a9.500 9.500 0 0 1 19 0C9.500 1 7 5 0 13z"/><circle cy="-3.500" r="3"/>'],
  note: [42, 48, 34, .6, '#ffa95c', '#ee7422', '<path d="M-9-12h12l6 6v18H-9zM-4-1h8M-4 5h8"/>'],
}
const AIS = {
  Claude: [592, 138, 31, 1], ChatGPT: [614, 202, 30, 1], Gemini: [622, 268, 28, .95], DeepSeek: [606, 333, 26, .9], Grok: [566, 56, 25, .85], Mistral: [584, 392, 23, .8], Ollama: [548, 446, 21, .72],
  Copilot: [676, 92, 19, .55], Kimi: [716, 236, 17, .5], OpenRouter: [676, 364, 17, .5], Cohere: [672, 424, 16, .48],
}
// ---- the lines: from an app into the owl, and out of it to an AI
const side = 84, lines = {}
for (const [k, [x, y, z]] of Object.entries(APPS)) { const e = OWL.y + (y - OWL.y) * .3, x0 = x + z * .42, x1 = OWL.x - side; lines[k] = [[x0, y], [mix(x0, x1, .5), y], [mix(x0, x1, .5), e], [x1 + 24, e]] }
for (const [k, [x, y, z]] of Object.entries(AIS)) { const y1 = y - z * .34, e = OWL.y + (y1 - OWL.y) * .32, x0 = OWL.x + side, x1 = x - 9, m = Math.min(x1, 590); lines[k] = [[x0 - 24, e], [mix(x0, m, .45), e], [mix(x0, m, .5), y1], [x1, y1]] }
const path = p => `M${p[0].map(v => n(v, 1)).join(' ')}C${p.slice(1).flat().map(v => n(v, 1)).join(' ')}`
const walk = points => { const at = (i, u) => [0, 1].map(k => { const [a, b, c, d] = points.slice(i * 3, i * 3 + 4).map(p => p[k]); return a * (1 - u) ** 3 + 3 * b * u * (1 - u) ** 2 + 3 * c * u * u * (1 - u) + d * u ** 3 })
  const dots = [], K = 60, parts = (points.length - 1) / 3; let far = 0
  for (let i = 0; i <= parts * K; i++) { const p = i === parts * K ? points.at(-1) : at(Math.floor(i / K), i % K / K); if (i) far += Math.hypot(p[0] - dots.at(-1)[1], p[1] - dots.at(-1)[2]); dots.push([far, ...p]) }
  return u => { const want = clamp(u) * far; let i = dots.findIndex(q => q[0] >= want); if (i < 1) i = 1; const [a, x, y] = dots[i - 1], [b, z, w] = dots[i], p = (want - a) / (b - a || 1); return [mix(x, z, p), mix(y, w, p)] } }
const route = (app, ai) => { const a = lines[app], b = lines[ai], m = (a[3][0] + b[0][0]) / 2; return walk([...a, [m, a[3][1]], [m, b[0][1]], ...b]) }

// ---- what happens: app, AI, when its question leaves, how long a way takes, how long the AI thinks
const LONG = 12, STILL = 8.8
const TRIPS = [['mail', 'Claude', .7, 1.75, .35], ['mail', 'DeepSeek', 4.75, 1.4, .25],
  ...[['chat', 'ChatGPT'], ['photo', 'Mistral'], ['shop', 'Grok'], ['calendar', 'Gemini'], ['code', 'Claude'], ['map', 'Copilot'], ['mail', 'Ollama'], ['note', 'Kimi']].map(([a, b], i) => [a, b, 7.75 + [0, .1, .4, .2, .54, .46, .66, .74][i], 1.3, .15])]
  .map(([app, ai, from, way, think]) => ({ app, ai, from, there: from + way, back: from + way + think, home: from + 2 * way + think, go: route(app, ai) }))
const pace = p => mix(soft(p), p, .35)
const T = {}, FULL = { x: 0, y: 0, r: 0, sx: 1, sy: 1, o: 1 }
const fly = (list, home) => t => { const f = list.findLast(f => t >= (home ? f.back : f.from)) || list[0], [a, b] = home ? [f.back, f.home] : [f.from, f.there], p = clamp((t - a) / (b - a)), u = home ? 1 - pace(p) : pace(p)
  const [x, y] = f.go(u), [x0, y0] = f.go(u - .03), [x1, y1] = f.go(u + .03), near = clamp((Math.abs(x - OWL.x) - 88) / 40), s = mix(.35, 1, Math.min(part(p, 0, .16), 1 - part(p, .86, 1))) * mix(.3, 1, soft(near))
  return { x, y, r: clamp(p * 5) * clamp((1 - p) * 5) * Math.atan2(y1 - y0, Math.max(20, x1 - x0)) * 180 / Math.PI * .28, sx: s, sy: s, o: t < a || t > b ? 0 : Math.min(part(p, 0, .07), 1 - part(p, .94, 1), clamp(near * 4)) } }
for (const app of Object.keys(APPS)) { const mine = TRIPS.filter(f => f.app === app)
  T['q-' + app] = fly(mine, 0); T['a-' + app] = fly(mine, 1)
  T['l-' + app] = t => ({ o: Math.max(...mine.map(f => { const w = f.there - f.from; return Math.max(during(t, f.from, f.from + w * .4, .2, .35), during(t, f.back + w * .5, f.home, .2, .4)) })) })
  // the small sign that an answer has come
  T['ok-' + app] = t => { const p = Math.max(...mine.map((f, i) => { const until = mine[i + 1] ? mine[i + 1].from - .25 : LONG - .35; return part(t, f.home - .06, f.home + .28, out3) * (1 - part(t, until, until + .25)) })); return { sx: mix(.4, 1, p), sy: mix(.4, 1, p), o: clamp(p * 1.4) } } }
for (const ai of Object.keys(AIS)) { const mine = TRIPS.filter(f => f.ai === ai); if (!mine.length) continue
  T['l-' + ai] = t => ({ o: Math.max(...mine.map(f => { const w = f.there - f.from; return Math.max(during(t, f.from + w * .5, f.there, .2, .35), during(t, f.back, f.back + w * .4, .2, .35)) })) })
  T['n-' + ai] = t => ({ o: Math.max(...mine.map(f => during(t, f.there - .15, f.back + .1, .2, .5))) }) }
// the owl looks at the first two, and at nothing in particular when all fly at once
const LOOK = [[0, [0, 0]], [.75, [-2.1, -.8]], [1.3, [-1.4, -.6]], [1.85, [2, -.7]], [2.6, [2.1, -1]], [3.3, [2, -1]], [3.8, [-.8, -.6]], [4.4, [-2.1, -.8]], [5, [-2.1, -.7]], [5.6, [1.6, .5]], [6.3, [2.1, 1]], [6.8, [.4, 0]], [7.5, [-2, -.7]], [8.1, [0, -.2]], [LONG, [0, 0]]]
T.eyes = t => { let i = Math.max(0, LOOK.findLastIndex(k => k[0] <= t)); const [a, p] = LOOK[i], [b, q] = LOOK[i + 1] || LOOK[i], e = part(t, Math.max(a, b - .4), b); return { x: mix(p[0], q[0], e), y: mix(p[1], q[1], e) } }
T.lids = t => ({ sy: 1 - .94 * during(t, 4.42, 4.52, .08, .12) })

// ---- the drawing
const curve = (p, ...q) => { while (q.length > 1) q = q.slice(1).map((e, i) => [mix(q[i][0], e[0], p), mix(q[i][1], e[1], p)]); return q[0] }
const bone = p => curve(p, [-15, -47], [-8, -40], [8, -26], [3, 0]), tip = p => curve(p, [-58, -80], [-92, -62], [-84, -14], [-42, 14], [-16, 8])
const feathers = (from, to, many, long, w) => Array.from({ length: many }, (_, i) => { const p = mix(from, to, (many - 1 - i) / (many - 1)), [x, y] = bone(p), [u, v] = tip(p), dx = (u - x) * long, dy = (v - y) * long, l = Math.hypot(dx, dy)
  return `<path transform="translate(${n(x, 1)} ${n(y, 1)}) rotate(${n(Math.atan2(dy, dx) * 180 / Math.PI, 1)})" d="M0 0C${n(l * .22, 1)} ${n(-w * .62, 1)} ${n(l * .8, 1)} ${n(-w * .72, 1)} ${n(l, 1)} ${n(-w * .05, 1)}C${n(l * .94, 1)} ${n(w * .62, 1)} ${n(l * .4, 1)} ${n(w * .78, 1)} 0 0z"/>` }).join('')
const WING = feathers(0, .96, 7, 1, 17) + feathers(.05, .95, 5, .55, 16), BEAT = .56, UP = 2, DOWN = -44
const draw = (c, still) => {
  const night = c.night, used = new Set(), t0 = still ?? STILL, gold = night ? '#ffd15c' : '#f0a51e'
  const g = (id, x, y, inner) => { const s = { ...FULL, ...T[id](t0) }; used.add(id)
    return `<g transform="translate(${n(x)} ${n(y)})"><g ${still === undefined ? `class="m ${id}" ` : ''}transform="translate(${n(s.x)} ${n(s.y)}) rotate(${n(s.r)}) scale(${n(s.sx, 3)} ${n(s.sy, 3)})" opacity="${n(clamp(s.o))}">${inner}</g></g>` }
  const stop = (o, k, a = 1) => `<stop offset="${o}" stop-color="${k}"${a === 1 ? '' : ` stop-opacity="${a}"`}/>`
  const icon = (k, w) => `<g fill="none" stroke="#fff" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round">${APPS[k][6]}</g>`
  const tile = k => { const [x, y, z, near] = APPS[k]; return `<g transform="translate(${x} ${y}) scale(${n(z / 56, 3)})" opacity="${near}"><rect x="-28" y="-23" width="56" height="54" rx="16" fill="#0a1330" opacity="${night ? .35 : .14}"/><rect x="-28" y="-28" width="56" height="56" rx="16" fill="url(#${k})"/>${icon(k, 2.2)}</g>` }
  const sign = k => { const [x, y, z] = APPS[k]; return g('ok-' + k, x + z * .43, y - z * .43, `<circle r="${n(Math.max(8, z * .17), 1)}" fill="${gold}" stroke="${c.sky[1]}" stroke-width="2.5"/><path transform="scale(${n(Math.max(8, z * .17) / 10, 2)})" d="M-4 .3l2.900 3L4.300-3.300" fill="none" stroke="#3a2600" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`) }
  const a0 = still === undefined ? -20 : mix(UP, DOWN, .5 - .5 * Math.cos(t0 / BEAT * 2 * Math.PI))
  const flap = `<g ${still === undefined ? 'class="f" ' : ''}transform="rotate(${n(a0)})"><use href="#wing"/></g>`
  const wings = `<g transform="translate(-10 -3) scale(.3)">${flap}</g><g transform="translate(10 -3) scale(-.3 .3)">${flap}</g>`
  const question = k => g('q-' + k, 0, 0, `${wings}<g transform="scale(.46)"><rect x="-28" y="-28" width="56" height="56" rx="17" fill="url(#${k})" stroke="#fff" stroke-width="4"/>${icon(k, 3.2)}</g>`)
  const answer = k => g('a-' + k, 0, 0, `${wings}<rect x="-13" y="-10.500" width="26" height="21" rx="6" fill="url(#gold)" stroke="#fff" stroke-width="1.800"/><path d="M-7-3H7M-7 3h9" stroke="#5a3a00" stroke-width="2.400" stroke-linecap="round"/>`)
  const line = (k, tone, near) => `<path d="${path(lines[k])}" stroke="${tone}" stroke-width="${n(mix(1, 1.8, near))}" opacity="${n((night ? .42 : .5) * near)}"/>`
  const lit = (k, tone) => T['l-' + k] ? g('l-' + k, 0, 0, `<path d="${path(lines[k])}" stroke="${tone}" stroke-width="2.600"/>`) : ''
  const name = k => { const [x, y, z, near] = AIS[k], text = o => `<text x="${x}" y="${y}" font-size="${z}" letter-spacing="${n(-z * .015)}"${o < 1 ? ` opacity="${n(o)}"` : ''}>${k}</text>`; return text(near * .86) + (T['n-' + k] ? g('n-' + k, 0, 0, text(1) + `<circle cx="${x - 9}" cy="${n(y - z * .34)}" r="3.600" fill="${gold}"/>`) : '') }
  const apps = Object.keys(APPS), ais = Object.keys(AIS)
  const dust = (() => { let z = 11, s = ''; const r = () => (z = z * 16807 % 2147483647) / 2147483647; r(); r(); for (let i = 0; i < 34; i++) { const k = r(); s += `<circle cx="${n(r() * W, 0)}" cy="${n(r() * H, 0)}" r="${n(.5 + k * k, 1)}" opacity="${n(.1 + r() * .35)}"/>` } return s })()
  const body = `<g clip-path="url(#frame)"><rect width="${W}" height="${H}" fill="url(#sky)"/>${night ? `<g fill="#fff">${dust}</g>` : ''}<circle cx="${OWL.x}" cy="${OWL.y}" r="330" fill="url(#moon)"/>
<g fill="none" stroke-linecap="round">${apps.map(k => line(k, night ? APPS[k][4] : APPS[k][5], APPS[k][3])).join('')}${ais.map(k => line(k, gold, AIS[k][3])).join('')}
${apps.map(k => lit(k, night ? APPS[k][4] : APPS[k][5])).join('')}${ais.map(k => lit(k, gold)).join('')}</g>
${ais.map(name).join('')}
${apps.map(answer).join('')}${apps.map(question).join('')}
${apps.map(tile).join('')}${apps.map(sign).join('')}
<g transform="translate(${OWL.x} ${OWL.y}) scale(${OWL.s}) translate(-16 -17)">${head.replace('#ffc83d', 'url(#owl)')}${white1}${white2}${g('lids', 0, 15.5, `<g transform="translate(0 -15.500)">${g('eyes', 0, 0, pupil1 + pupil2 + glint1 + glint2)}</g>`)}${beak}</g></g>`
  // ---- key frames: as few as follow each movement closely
  const TOL = { x: .3, y: .3, r: .8, sx: .012, sy: .012, o: .02 }, moves = []
  if (still === undefined) for (const id of used) { const N = LONG * 60, all = Array.from({ length: N + 1 }, (_, i) => ({ ...FULL, ...T[id](i / 60) })), keep = new Set([0, N]), keys = Object.keys(FULL)
    all.forEach((s, i) => { if (!s.o && i && all[i - 1].o === 0) Object.assign(s, all[i - 1]) }) // what nobody sees need not move
    for (let i = N - 1; i >= 0; i--) if (!all[i].o && all[i + 1].o) for (let j = i; j >= 0 && !all[j].o; j--) all[j] = { ...all[i + 1], o: 0 }
    const split = (a, b) => { let worst = 1, at = -1; for (let i = a + 1; i < b; i++) for (const k of keys) { const off = Math.abs(all[i][k] - mix(all[a][k], all[b][k], (i - a) / (b - a))) / TOL[k]; if (off > worst) { worst = off; at = i } } if (at > 0) { keep.add(at); split(a, at); split(at, b) } }
    split(0, N)
    const same = k => all.every(s => s[k] === all[0][k]), frames = [...keep].sort((a, b) => a - b).map(i => { const s = all[i], css = [], f = []
      if (!same('x') || !same('y')) f.push(`translate(${n(s.x, 1)}px,${n(s.y, 1)}px)`); if (!same('r')) f.push(`rotate(${n(s.r, 1)}deg)`); if (!same('sx') || !same('sy')) f.push(s.sx === s.sy ? `scale(${n(s.sx)})` : `scale(${n(s.sx)},${n(s.sy)})`)
      if (f.length) css.push('transform:' + f.join(' ')); if (!same('o')) css.push(`opacity:${n(clamp(s.o))}`)
      return `${n(i / N * 100)}%{${css.join(';')}}` })
    moves.push(`@keyframes ${id}{${frames.join('')}}.${id}{animation-name:${id}}`) }
  // Safari can leave parts of what moved behind: it clears too small a place when the page shows the picture at two sizes.
  // So a cover nobody can see changes all the time, and the whole picture is drawn anew.
  const cover = still === undefined ? `\n<rect width="${W}" height="${H}" rx="24" fill="${c.sky[1]}" class="m cover" opacity="0"/>` : ''
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="Many apps on the left, many AIs on the right, and an owl in the middle. The mail asks Claude through the owl and gets an answer, then it asks DeepSeek, then all the apps ask different AIs at once.">
<style>
text{font-family:system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif;font-weight:500;fill:${c.text}}
${still !== undefined ? '' : `.m{animation:${LONG}s linear infinite}
@keyframes cover{50%{opacity:.01}}.m.cover{animation:cover 1s linear infinite}
@keyframes flap{0%,to{transform:rotate(${UP}deg)}50%{transform:rotate(${DOWN}deg)}}.f{animation:flap ${BEAT}s cubic-bezier(.42,0,.58,1) infinite}
${moves.join('\n')}
@media (prefers-reduced-motion:reduce){.m,.f{animation:none}}`}
</style>
<defs><clipPath id="frame"><rect width="${W}" height="${H}" rx="24"/></clipPath><linearGradient id="sky" x2="0" y2="1">${c.sky.map((k, i) => stop(i / 2, k)).join('')}</linearGradient>
<radialGradient id="moon">${night ? stop(0, '#7fa2ff', .42) + stop(.5, '#7fa2ff', .17) + stop(1, '#7fa2ff', 0) : stop(0, '#fff', .95) + stop(.5, '#fff', .4) + stop(1, '#fff', 0)}</radialGradient>
<linearGradient id="owl" x2="0" y2="1">${stop(0, '#ffd769')}${stop(.55, '#ffc83d')}${stop(1, '#f2a42c')}</linearGradient><linearGradient id="gold" x2="0" y2="1">${stop(0, '#ffe08a')}${stop(1, '#ffc23a')}</linearGradient><linearGradient id="down">${stop(0, '#fff')}${stop(1, night ? '#c4d2f7' : '#a9bdf0')}</linearGradient>
${apps.map(k => `<linearGradient id="${k}" x2="0" y2="1">${stop(0, APPS[k][4])}${stop(1, APPS[k][5])}</linearGradient>`).join('')}
<g id="wing" fill="url(#down)" stroke="#5d78bd" stroke-opacity=".5" stroke-width="1.500">${WING}</g></defs>
${body}${cover}
</svg>
`
  if (svg.includes('NaN')) throw Error('something has no place')
  return svg
}
if (TRIPS.some(f => f.home > LONG - .4)) throw Error('a trip goes on after the end of the loop')
export { draw, LONG }
if (process.argv[1] === fileURLToPath(import.meta.url)) { writeFileSync(new URL('how.svg', out), draw(light)); writeFileSync(new URL('how-dark.svg', out), draw(dark)) }
