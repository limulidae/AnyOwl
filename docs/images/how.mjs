// Draws the moving picture of the front page, for a light and a dark page: node docs/images/how.mjs
// Any app asks, the owl on this computer passes it on, and the AI the person already has answers.
// First one whole trip with its words, then many at once. Where nothing may move, the picture stands still in the middle of it.
// Names stand in it only for AIs that were tested; the number comes from the adapters.
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const repo = new URL(process.env.REPO || '../../', import.meta.url), out = new URL(process.env.OUT || './', import.meta.url)
const all = readdirSync(new URL('adapters/', repo), { withFileTypes: true }).filter(d => d.isDirectory() && d.name !== 'own').length
const [head, white1, white2, pupil1, pupil2, glint1, glint2, beak] = readFileSync(new URL('internal/web/page/icon.svg', repo), 'utf8').replace(/<style>.*?<\/style>| class="\w+"/g, '').match(/<(path|circle)[^>]*>/g)
const AIS = ['Claude', 'ChatGPT', 'Grok', 'Ollama']
const MORE = Math.floor((all - AIS.length - 3) / 10) * 10 // 3: companies that are in the list twice, as a plan and as an API
const APPS = [
  ['Recipes', '<path d="M5 13h22v9a5 5 0 0 1-5 5H10a5 5 0 0 1-5-5zM2 16h3M27 16h3M4 13c0-9 24-9 24 0M16 6V4"/>'],
  ['Notes', '<path d="M5 27l2-7L21 6l5 5L12 25zM18 9l5 5"/>'],
  ['Email', '<path d="M4 7h24v18H4zM5 8l11 10L27 8"/>'],
  ['Travel', '<path d="M16 29C9 21 7 17 7 13a9 9 0 0 1 18 0c0 4-2 8-9 16z"/><circle cx="16" cy="13" r="3"/>'],
]

// ---- time: every moving thing is a list of [second, state, how it gets to the next one]
const LONG = 10
const EASE = { go: [.45, .05, .35, 1], out: [.2, .8, .3, 1], pop: [.3, 1.6, .5, 1], in: [.6, 0, .9, .5], line: null, hold: 'hold' }
const FULL = { x: 0, y: 0, sx: 1, sy: 1, o: 1 }
const fill = list => { let last = FULL; return list.map(([t, s, e = 'go']) => { last = { ...last, ...(s.s === undefined ? s : { ...s, sx: s.s, sy: s.s }) }; delete last.s; return [t, last, e] }) }
const bez = ([a, b, c, d], p) => { let lo = 0, hi = 1, u = p; const f = (m, n, q) => 3 * m * q * (1 - q) ** 2 + 3 * n * q * q * (1 - q) + q ** 3
  for (let i = 0; i < 40; i++) { if (f(a, c, u) < p) lo = u; else hi = u; u = (lo + hi) / 2 } return f(b, d, u) }
const at = (list, t) => { let i = list.findLastIndex(k => k[0] <= t); if (i < 0) return list[0][1]; if (i === list.length - 1) return list[i][1]
  const [t0, a, e] = list[i], [t1, b] = list[i + 1]; let p = (t - t0) / (t1 - t0); if (e === 'hold') return a; if (EASE[e]) p = bez(EASE[e], p)
  return Object.fromEntries(Object.keys(a).map(k => [k, a[k] + (b[k] - a[k]) * p])) }
const n = v => String(+v.toFixed(2)).replace(/^(-?)0\./, '$1.')

const X = { app: 36, ai: 584, w: 180, h: 48, top: 166, step: 60, left: 312, right: 488, mid: 288 }
const rowY = i => X.top + i * X.step + X.h / 2
const bend = (x0, y0, x1, y1) => { const m = (x0 + x1) / 2; return [[x0, y0], [m, y0], [m, y1], [x1, y1]] }
const appWire = i => bend(X.app + X.w, rowY(i), X.left, X.mid), aiWire = i => bend(X.right, X.mid, X.ai, rowY(i))
const d = ([a, b, c, e]) => `M${a}C${b} ${c} ${e}`.replace(/,/g, ' ')
const on = ([a, b, c, e], u) => [0, 1].map(k => a[k] * (1 - u) ** 3 + 3 * b[k] * u * (1 - u) ** 2 + 3 * c[k] * u * u * (1 - u) + e[k] * u ** 3)

// One trip along a wire, from under the thing it leaves to under the thing it reaches.
const STEPS = 7
// It passes behind the owl; where it has to wait for a yes, it waits beside it.
const half = (wire, back, from, to) => u => { const e = back ? 1 - u : u, [x, y] = on(wire, e); return [x + from[0] * (1 - u) + to[0] * u, y + from[1] * (1 - u) + to[1] * u] }
const WAIT = 330 // where a question stands while the person decides
const smooth = p => p < .5 ? 2 * p * p : 1 - 2 * (1 - p) ** 2, slow = p => 1 - (1 - p) ** 2, fast = p => p * p
const leg = (f, t, long, ease, steps = 6) => Array.from({ length: steps + 1 }, (_, i) => { const [x, y] = f(ease(i / steps)); return [t + long * i / steps, { x, y }, 'line'] })
const cross = (x0, x1) => u => [x0 + (x1 - x0) * u, X.mid]
const size = x => Math.max(.12, Math.min(1, (Math.min(Math.abs(x - X.app - X.w), Math.abs(x - X.ai)) + 3) / 25, (Math.abs(x - 400) + 8) / 62))
const show = (pts, s0, s1, open) => { const last = pts.length - 1; return pts.map(([t, s, e], j) => [t, { ...s, s: j === 0 ? s0 : j === last ? s1 : open && s.x < X.app + X.w + 40 ? 1 : size(s.x), o: j === 0 || j === last ? 0 : open && s.x < X.app + X.w + 40 ? 1 : Math.max(0, Math.min(1, size(s.x) * 3 - 1)) }, j === last ? 'hold' : e]) }
const join = (...legs) => legs.flatMap((l, i) => i ? l.slice(1) : l)
const tracks = {}, highs = {}, looks = [], hops = []
const FIRST = 1.45, PRESS = 2.72
const trips = [ // app, AI, leaves at, one leg, across the computer, the AI thinks for
  [0, 0, FIRST, .55, .3, .42], [1, 1, 6.4, .44, .24, .12], [3, 4, 6.65, .44, .24, .1], [2, 0, 6.9, .44, .24, .1],
  [4, 2, 7.15, .44, .24, .1], [0, 3, 7.36, .44, .24, .06],
]
let home = 0
trips.forEach(([app, ai, t, l, over, think], i) => {
  const first = !i, u = [0, 0], v = [0, 0]
  let go, arrive, mid
  if (first) {
    const wait = PRESS + .12
    go = join(leg(half(appWire(app), false, [-4, 62], [0, 0]), t, l * .85, x => x, 6), leg(cross(X.left, WAIT), t + l * .85, .16, slow, 2))
    go.at(-1)[2] = 'hold'
    go = [...go, ...leg(cross(WAIT, X.right), wait, over, x => x, 4), ...leg(half(aiWire(ai), false, [0, 0], v), wait + over, l, slow).slice(1)]
    mid = wait + .1; arrive = wait + over + l
  } else { go = join(leg(half(appWire(app), false, u, [0, 0]), t, l, fast), leg(cross(X.left, X.right), t + l, over, x => x, 4), leg(half(aiWire(ai), false, [0, 0], v), t + l + over, l, slow)); mid = t + l + over / 2 - .08; arrive = t + 2 * l + over }
  const c = arrive + think, back = join(leg(half(aiWire(ai), true, v, [0, 0]), c, l, fast), leg(cross(X.right, X.left), c + l, over, x => x, 4), leg(half(appWire(app), true, [0, 0], first ? [-40, 154] : u), c + l + over, l, slow))
  const end = c + 2 * l + over
  if (first) home = end
  tracks[`q${i}`] = fill([[0, { ...go[0][1], s: .4, o: 0 }, 'hold'], ...show(go, first ? .4 : .12, .12, first), [LONG, { o: 0 }]])
  tracks[`a${i}`] = fill([[0, { ...back[0][1], s: .6, o: 0 }, 'hold'], ...show(back, .12, first ? 1 : .12, first), [LONG, { o: 0 }]])
  ;(highs[`ai${ai}`] ||= []).push([arrive - .1, c + .1]); if (!first) (highs[`app${app}`] ||= []).push([end - .12, end + .1])
  hops.push(mid, c + l + over / 2 - .08)
  looks.push([t + .1, [-1, app]], [mid + .12, [1, ai]], [c + .05, [1, ai]], [c + l + over / 2 + .05, [-1, app]])
})
for (const [k, list] of Object.entries(highs)) tracks[k] = fill([[0, { o: 0 }, 'hold'], ...list.sort((p, q) => p[0] - q[0]).flatMap(([p, q]) => [[p, { o: 0 }, 'out'], [p + .14, { o: 1 }, 'hold'], [q, { o: 1 }], [q + .2, { o: 0 }, 'hold']]), [LONG, { o: 0 }]])

// The app that asks first opens, and shows the question and the answer.
const OPEN = .3, SHUT = 6.45
tracks.sheet = fill([[0, { sx: .85, sy: .17, o: 0 }, 'hold'], [OPEN, { o: 0 }, 'out'], [OPEN + .06, { o: 1 }, 'out'], [OPEN + .42, { s: 1 }, 'hold'], [SHUT, { s: 1 }, 'go'], [SHUT + .24, { sx: .9, sy: .45, o: 0 }, 'hold'], [LONG, { o: 0 }]])
tracks.ask = fill([[0, { s: .6, o: 0 }, 'hold'], [OPEN + .3, { s: .6, o: 0 }, 'pop'], [OPEN + .55, { s: 1, o: 1 }, 'hold'], [SHUT - .1, { o: 1 }], [SHUT + .08, { o: 0 }, 'hold'], [LONG, { o: 0 }]])
const LAND = home
tracks.reply = fill([[0, { s: .4, o: 0 }, 'hold'], [LAND, { s: .4, o: 0 }, 'pop'], [LAND + .32, { s: 1, o: 1 }, 'hold'], [SHUT - .1, { o: 1 }], [SHUT + .08, { o: 0 }, 'hold'], [LONG, { o: 0 }]])
tracks.wait = fill([[0, { o: 0 }, 'hold'], [FIRST + .3, { o: 0 }], [FIRST + .6, { o: 1 }], [FIRST + 1.2, { o: .35 }], [FIRST + 1.8, { o: 1 }], [FIRST + 2.4, { o: .35 }], [FIRST + 3, { o: 1 }], [LAND - .3, { o: .5 }], [LAND - .05, { o: 0 }, 'hold'], [LONG, { o: 0 }]])
tracks.away = fill([[0, { o: 1 }, 'hold'], [OPEN, { o: 1 }], [OPEN + .3, { o: 0 }, 'hold'], [SHUT, { o: 0 }], [SHUT + .25, { o: 1 }, 'hold'], [LONG, { o: 1 }]])
tracks.quiet = fill([[0, { o: 1 }, 'hold'], [OPEN, { o: 1 }], [OPEN + .4, { o: .45 }, 'hold'], [SHUT - .1, { o: .45 }], [SHUT + .25, { o: 1 }, 'hold'], [LONG, { o: 1 }]])

// The owl looks at what comes, hops when it passes something on, and is glad when the first answer is home.
looks.splice(0, looks.length, ...looks.filter(l => l[0] < PRESS - .7 || l[0] > PRESS), [PRESS - .62, [0, 5]])
looks.sort((p, q) => p[0] - q[0])
const eye = ([side, row]) => ({ x: side * 2.1, y: (row - 2) * .7 })
tracks.eyes = fill([[0, { x: 0, y: 0 }, 'hold'], [OPEN, { x: 0 }], [OPEN + .3, { x: -2.1, y: -.6 }, 'hold'],
  ...looks.flatMap(([t, w], i) => { const until = looks[i + 1] ? looks[i + 1][0] : LONG - .35; return until - t < .16 ? [] : [[t, i ? {} : {}], [t + .14, eye(w), 'hold']] }), [LONG - .3, {}], [LONG - .1, { x: 0, y: 0 }, 'hold'], [LONG, { x: 0, y: 0 }]])
hops.sort((p, q) => p - q)
let free = 0
tracks.owl = fill([[0, { y: 0 }, 'hold'], ...hops.flatMap(t => { if (t < free) return []; free = t + .4; return [[t - .02, { y: 0, sx: 1, sy: 1 }, 'out'], [t + .13, { y: -7, sx: .97, sy: 1.04 }, 'in'], [t + .27, { y: 0, sx: 1.04, sy: .95 }, 'out'], [t + .38, { y: 0, s: 1 }, 'hold']] }), [LONG, { y: 0, s: 1 }]])
const GLAD = [LAND + .05, SHUT - .35]
// The person says yes: the owl looks over the button, and the question goes on.
const ASKS = FIRST + .58
tracks.desk = fill([[0, { y: 0 }, 'hold'], [ASKS, { y: 0 }, 'pop'], [ASKS + .25, { y: -21 }, 'hold'], [PRESS + .1, { y: -21 }, 'go'], [PRESS + .32, { y: 0 }, 'hold'], [LONG, { y: 0 }]])
tracks.allow = fill([[0, { s: .5, o: 0 }, 'hold'], [ASKS, { s: .5, o: 0 }, 'pop'], [ASKS + .25, { s: 1, o: 1 }, 'hold'], [PRESS - .06, { s: 1 }, 'out'], [PRESS, { s: .9 }, 'pop'], [PRESS + .12, { s: 1.04, o: 1 }, 'in'], [PRESS + .3, { s: .7, o: 0 }, 'hold'], [LONG, { o: 0 }]])
tracks.hand = fill([[0, { x: 70, y: 96, s: 1, o: 0 }, 'hold'], [ASKS + .1, { o: 0 }, 'out'], [ASKS + .22, { o: 1 }, 'go'], [PRESS - .1, { x: 0, y: 0 }, 'out'], [PRESS, { s: .86 }, 'out'], [PRESS + .12, { s: 1, o: 1 }, 'go'], [PRESS + .4, { x: 14, y: 26, o: 0 }, 'hold'], [LONG, { o: 0 }]])
const beat = (...times) => fill([[0, { s: 1 }, 'hold'], ...times.flatMap(t => [[t, { s: 1 }, 'out'], [t + .16, { s: 1.22 }, 'go'], [t + .5, { s: 1 }, 'hold']]), [LONG, { s: 1 }]])
tracks.two = beat(ASKS + .1, PRESS); tracks.three = beat(LAND)
const glow = (from, to) => fill([[0, { o: 0 }, 'hold'], [from, { o: 0 }, 'out'], [from + .2, { o: 1 }, 'hold'], [to, { o: 1 }], [to + .3, { o: 0 }, 'hold'], [LONG, { o: 0 }]])
tracks.glow2 = glow(ASKS, PRESS + .5); tracks.glow3 = glow(LAND, SHUT)
tracks.open = fill([[0, { o: 1 }, 'hold'], [GLAD[0], { o: 0 }, 'hold'], [GLAD[1], { o: 1 }, 'hold'], [LONG, { o: 1 }]])
tracks.glad = fill([[0, { o: 0 }, 'hold'], [GLAD[0], { o: 1 }, 'hold'], [GLAD[1], { o: 0 }, 'hold'], [LONG, { o: 0 }]])

for (const [k, l] of Object.entries(tracks)) if (l.some(f => f[0] > LONG)) throw Error(`${k} goes on after the end of the loop`)

// Where nothing may move, one question and one answer stand on their way.
const onWire = (w, u) => { const [x, y] = on(w, u); return { x, y, sx: 1, sy: 1, o: 1 } }
const STAND = { q0: onWire(appWire(0), .52), a0: onWire(aiWire(0), .48) }

// ---- the drawing
const draw = (c, still) => {
  const used = {}
  const g = (id, x, y, inner) => { const list = tracks[id], s = still === undefined && STAND[id] || at(list, still ?? 0); used[id] = 1
    return `<g transform="translate(${x} ${y})"><g ${still === undefined ? `class="m ${id}" ` : ''}transform="translate(${n(s.x)} ${n(s.y)}) scale(${n(s.sx)} ${n(s.sy)})" opacity="${n(Math.max(0, Math.min(1, s.o)))}">${inner}</g></g>` }
  const pill = (x, i, cls) => `<rect x="${x}" y="${X.top + i * X.step}" width="${X.w}" height="${X.h}" rx="24" class="${cls}"/>`
  const lit = (id, x, i) => tracks[id] ? g(id, 0, 0, `<rect x="${x}" y="${X.top + i * X.step}" width="${X.w}" height="${X.h}" rx="24" class="${id.startsWith('ai') ? 'think' : 'got'}"/>`) : ''
  const label = i => `<g transform="translate(${X.app + 15} ${rowY(i) - 16})" class="icon">${APPS[i][1]}</g><text x="${X.app + 57}" y="${rowY(i) + 9}">${APPS[i][0]}</text>`
  const app = i => { const last = i === APPS.length, y = X.top + i * X.step
    return pill(X.app, i, last ? 'more' : 'box') + lit(`app${i}`, X.app, i) + (last ? `<text x="126" y="${y + 33}" class="mid on">+ any other</text>` : i ? label(i) : '') }
  const ai = i => { const last = i === AIS.length, y = X.top + i * X.step
    return pill(X.ai, i, last ? 'more' : 'box') + lit(`ai${i}`, X.ai, i) + (last ? `<text x="674" y="${y + 33}" class="mid on">${MORE}+ more</text>`
      : `<circle cx="${X.ai + 26}" cy="${y + 24}" r="7" class="ready"/><text x="${X.ai + 46}" y="${y + 33}">${AIS[i]}</text>`) }
  const wire = p => `<path d="${d(p)}" class="wire"/>`
  const rows = [0, 1, 2, 3, 4]
  const q = i => g(`q${i}`, 0, 0, '<path d="M0-21a21 21 0 1 1-9 40l-13 5 4-12A21 21 0 0 1 0-21z" class="q"/><path d="M-6-5.5a6.2 6.2 0 1 1 9 5.5q-3 1.7-3 4.5M0 10.5v.1" class="qm"/>')
  const a = i => g(`a${i}`, 0, 0, '<path d="M0-21a21 21 0 1 0 9 40l13 5-4-12A21 21 0 0 0 0-21z" class="a"/><path d="M-9.5-7h19M-9.5 1h19M-9.5 9h9" class="am"/>')
  const owl = g('owl', 400, 341, `<g transform="translate(-54 -108) scale(3.4)">${head}${white1}${white2}` +
    g('open', 0, 0, g('eyes', 0, 0, pupil1 + pupil2 + glint1 + glint2)) + g('glad', 0, 0, '<path d="M6.5 17q3.5-4.5 7 0M18.5 17q3.5-4.5 7 0" fill="none" stroke="#12332b" stroke-width="2.2" stroke-linecap="round"/>') + beak + '</g>')
  const steps = ['Install AnyOwl', 'Allow an app', 'Use your AI'].map((t, i) => { const x = [36, 312, 556][i]
    const dot = `<circle r="20" class="dot"/><text y="9" class="n">${i + 1}</text>`
    return (i ? g(`glow${i + 1}`, 0, 0, `<rect x="${x - 8}" y="501" width="${[0, 238, 224][i]}" height="56" rx="28" class="got"/>`) : '') + (i ? g(['two', 'three'][i - 1], x + 20, 529, dot) : `<g transform="translate(${x + 20} 529)">${dot}</g>`) + `<text x="${x + 52}" y="538" class="step">${t}</text>` }).join('')
  const body = `<rect class="page" width="800" height="572" rx="28"/>
<text x="400" y="62" class="title">Any app asks. Your own AI answers.</text>
<text x="126" y="116" class="head">Any app</text><text x="126" y="147" class="head">or website</text>
<text x="674" y="116" class="head">The AI you</text><text x="674" y="147" class="head">already have</text>
${g('away', 0, 0, rows.slice(1).map(i => wire(appWire(i))).join(''))}${g('quiet', 0, 0, rows.slice(1).map(i => wire(aiWire(i))).join(''))}${wire(appWire(0))}${wire(aiWire(0))}
<path d="M290 356h220l-7 13a8 8 0 0 1-7 4H304a8 8 0 0 1-7-4z" class="foot"/><rect x="309" y="219" width="182" height="137" rx="15" class="lid"/>
${trips.map((_, i) => i ? a(i) + q(i) : '').join('')}
<text x="400" y="415" class="name">AnyOwl</text><text x="400" y="447" class="small">on your computer</text>
${rows.map(app).join('')}
${ai(0)}${g('quiet', 0, 0, rows.slice(1).map(ai).join(''))}
${g('sheet', X.app, X.top, `<rect width="212" height="292" rx="24" class="sheet"/>`)}${label(0)}
${g('ask', 236, 262, '<rect x="-188" y="-40" width="178" height="78" rx="18" class="q"/><text x="-172" y="-9">Dinner with</text><text x="-172" y="23">3 eggs?</text>')}
${g('wait', 0, 0, '<path d="M70 372h.1M94 372h.1M118 372h.1" class="dots"/>')}
${g('reply', 60, 372, '<rect x="-12" y="-44" width="188" height="84" rx="18" class="a"/><text x="5" y="-11" class="dark">An omelette</text><text x="5" y="22" class="dark">in 5 minutes</text>')}
${a(0)}${q(0)}
${g('desk', 0, 0, owl)}
${g('allow', 400, 337, '<rect x="-100" y="-24" width="200" height="48" rx="14" class="press"/><text y="9" class="yes">Allow Recipes</text>')}
${g('hand', 486, 350, '<path d="M0 0v31l7.5-7 5 11.5 6-2.6-5-11.300H24z" class="hand"/>')}
<path d="M36 484h728" class="rule"/>
${steps}`
  const moves = still !== undefined ? '' : Object.keys(used).map(id => { const list = tracks[id].filter((k, i, l) => !i || k[0] > l[i - 1][0] || i === l.length - 1)
    const frames = []
    const same = k => list.every(f => f[1][k] === list[0][1][k]), still = ['x', 'y', 'sx', 'sy'].every(same), solid = same('o')
    const one = v => String(+v.toFixed(1)).replace(/^(-?)0\./, '$1.')
    list.forEach(([t, s, e]) => { const size = s.sx === 1 && s.sy === 1 ? '' : s.sx === s.sy ? ` scale(${n(s.sx)})` : ` scale(${n(s.sx)},${n(s.sy)})`
      const css = [still ? '' : `transform:translate(${one(s.x)}px,${one(s.y)}px)${size}`, solid ? '' : `opacity:${n(s.o)}`, e === 'hold' ? 'animation-timing-function:step-end' : EASE[e] ? `animation-timing-function:cubic-bezier(${EASE[e].map(n).join()})` : '']
      frames.push(`${one(t / LONG * 100)}%{${css.filter(Boolean).join(';')}}`) })
    return `@keyframes ${id}{${frames.join('')}}.${id}{animation-name:${id}}` }).join('\n')
  // Safari can leave parts of what moved behind: it clears too small a place when the page shows the picture at two sizes.
  // So a cover nobody can see changes all the time, and the whole picture is drawn anew.
  const cover = still === undefined ? '\n<rect x="-40" y="-40" width="880" height="652" class="m page cover" opacity="0"/>' : ''
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 572" role="img" aria-label="Any app or website asks a question. AnyOwl, on your computer, passes it to the AI you already have, such as ${AIS.join(', ')} or one of ${MORE}+ more, and brings the answer back. 1. Install AnyOwl. 2. Allow an app. 3. Use your AI.">
<style>
text{font-family:system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif;font-size:26px;font-weight:600;fill:${c.text}}
.title,.head,.mid,.name,.small,.n{text-anchor:middle}
.title{font-size:38px;font-weight:700}.head{fill:${c.soft}}.on{fill:${c.main}}.name{font-size:34px;font-weight:700}.small{font-size:25px;font-weight:500;fill:${c.soft}}.step{font-size:27px}.n{font-size:25px;font-weight:700;fill:${c.onmain}}.dark{fill:#2b2005}.press{fill:${c.main};stroke:${c.box};stroke-width:3}.yes{font-size:26px;font-weight:700;fill:${c.onmain};text-anchor:middle}.dots{fill:none;stroke:${c.soft};stroke-width:11;stroke-linecap:round}.hand{fill:#14211c;stroke:#fff;stroke-width:3;stroke-linejoin:round}
.page{fill:${c.page}}.box{fill:${c.box};stroke:${c.line};stroke-width:2}.more{fill:${c.page};stroke:${c.main};stroke-width:2.5;stroke-dasharray:7 6}.sheet{fill:${c.box};stroke:${c.main};stroke-width:3}
.wire{fill:none;stroke:${c.wire};stroke-width:4.5;stroke-linecap:round}.icon{fill:none;stroke:${c.text};stroke-width:2.8;stroke-linecap:round;stroke-linejoin:round}.ready{fill:${c.good}}
.think{fill:${c.tint};stroke:${c.main};stroke-width:4}.got{fill:${c.gold};stroke:#ffc83d;stroke-width:4}
.lid{fill:${c.box};stroke:${c.main};stroke-width:6}.foot,.dot{fill:${c.main}}.rule{stroke:${c.line};stroke-width:2}
.q{fill:${c.box};stroke:${c.main};stroke-width:3.5;stroke-linejoin:round}.qm{fill:none;stroke:${c.main};stroke-width:4;stroke-linecap:round}.a{fill:#ffc83d;stroke:${c.box};stroke-width:3}.am{fill:none;stroke:#2b2005;stroke-width:4;stroke-linecap:round;stroke-linejoin:round}
${still !== undefined ? '' : `.m{animation:${LONG}s linear infinite}
@keyframes cover{50%{opacity:.01}}.m.cover{animation:cover 1s linear infinite}
${moves}
@media (prefers-reduced-motion:reduce){.m{animation:none}}`}
</style>
${body}${cover}
</svg>
`
}
export const LIGHT = { page: '#eef4ef', box: '#fff', line: '#cfdad3', text: '#14211c', soft: '#4c5b54', main: '#0f6b50', onmain: '#fff', wire: '#8fc9b2', good: '#1d8a5b', tint: '#dcece6', gold: '#fff3cf' }
export const DARK = { page: '#17211c', box: '#0e1512', line: '#3a4b43', text: '#eef5f1', soft: '#aebcb5', main: '#6fd3ad', onmain: '#0e1512', wire: '#397a63', good: '#4fc48c', tint: '#1c3a32', gold: '#3d3310' }
export { draw, LONG, LAND }
if (process.argv[1] === fileURLToPath(import.meta.url)) { writeFileSync(new URL('how.svg', out), draw(LIGHT)); writeFileSync(new URL('how-dark.svg', out), draw(DARK)) }
