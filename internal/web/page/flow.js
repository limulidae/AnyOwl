'use strict'
// What goes over the lines at this moment. Each question is a drop with the letter of its app and a tail behind it: open on its way to
// the AI, filled when the answer comes back. It goes from the app through the owl to the AI in one movement, so that it can be followed.
// While nothing goes, nothing is drawn and nothing runs.

const speed = 120, apart = 150, tail = 58, still_ = matchMedia('(prefers-reduced-motion: reduce)')
const flows = new Map() // By question. One stays until its last drop has arrived.
let frame = 0, since = 0, shades = {}

// goingNow is what is asked: by apps, and by the person with the test button.
const goingNow = () => away || !S ? [] : [...S.going.filter(g => g.ai && S.apps.some(a => a.id === g.app)), ...Object.keys(began).filter(id => S.ai.some(a => a.id === id)).map(id => ({ id: 'test ' + id, ai: id, app: '', writing: false }))]
// arriving tells whether an answer is still on its way to an app, or from an AI, though the AI is done.
const arriving = (what, id) => [...flows.values()].some(f => f[what] === id)
const shadeOf = a => a ? 'shade' + ((a.shade - 1) % 10 + 1) : ''

// flow brings the drops in line with what is asked now. `drawn` tells where each line runs.
function flow() {
  const canvas = document.querySelector('.hub .drops'), now = performance.now(), first = !since
  if (!canvas) { flows.clear(); since = 0; return }
  since = since || now
  const going = goingNow(), ended = new Set(S && S.ended || [])
  going.forEach((g, i) => {
    let f = flows.get(g.id)
    // The first pictures show a line that is in use as it is: with drops all along it.
    if (!f) flows.set(g.id, f = { ...g, from: now - (first || still_.matches ? 60000 : 0) + i * 1000 * apart / speed / 3, was: null })
    if (f.writing !== !!g.writing) turn(f, now, !!g.writing)
    f.ai = g.ai
  })
  for (const [id, f] of flows) {
    if (going.some(g => g.id === id) || f.over) continue
    const well = ended.has(id) || !f.app && tried.get(f.ai) && !tried.get(f.ai).code
    if (still_.matches || !well && !f.writing) { flows.delete(id); setTimeout(draw); continue }
    // An answer that came in one piece is seen on its way too.
    if (!f.writing) { turn(f, now, true); f.over = f.from + 1 } else f.over = now
  }
  const style = getComputedStyle(document.documentElement)
  for (const n of ['paper', 'tag', 'tag-ink', ...Array.from({ length: 10 }, (_, i) => 'shade' + (i + 1))]) shades[n] = style.getPropertyValue('--' + n).trim()
  const box = canvas.parentElement.getBoundingClientRect(), dots = Math.min(3, devicePixelRatio || 1)
  const [w, t] = [Math.round(box.width * dots), Math.round(box.height * dots)]
  if (canvas.width !== w || canvas.height !== t) { canvas.width = w; canvas.height = t }
  canvas.dots = dots
  for (const f of flows.values()) f.way = wayOf(canvas.parentElement, f)
  lanes()
  if (still_.matches) paint(now)
  else if (!frame && flows.size) frame = requestAnimationFrame(step)
  else if (!flows.size) paint(now)
}
still_.addEventListener('change', () => draw())
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => draw())

function turn(f, now, writing) {
  f.was = { writing: f.writing, from: f.from, at: now }
  f.writing = writing
  f.from = now + 180
}

// wayOf measures the line from the app to the owl and on to the AI, as points three pixels apart.
function wayOf(hub, f) {
  const leg = id => {
    const p = hub.querySelector(`[data-wire="${CSS.escape(id)}"] .base`), out = []
    if (!p || !p.getAttribute('d')) return out
    const long = p.getTotalLength(), n = Math.max(2, Math.ceil(long / 3))
    for (let i = 0; i <= n; i++) { const { x, y } = p.getPointAtLength(long * i / n); out.push([x, y]) }
    return out
  }
  const there = f.app ? leg('app ' + f.app) : [], back = leg('ai ' + f.ai).reverse()
  if (!back.length) return null
  const a = there.at(-1), b = back[0], gap = a ? Math.ceil(Math.hypot(a[0] - b[0], a[1] - b[1]) / 3) : 0, points = [...there]
  for (let i = 1; i < gap; i++) points.push([a[0] + (b[0] - a[0]) * i / gap, a[1] + (b[1] - a[1]) * i / gap])
  const half = points.length
  points.push(...back)
  const long = [0]
  for (let i = 1; i < points.length; i++) long.push(long[i - 1] + Math.hypot(points[i][0] - points[i - 1][0], points[i][1] - points[i - 1][1]))
  return { points, long, there: there.length, half, whole: long.at(-1) }
}

// lanes puts questions that share a line beside each other.
function lanes() {
  const all = [...flows.values()].filter(f => f.way), narrow = innerWidth <= 760
  const lane = (list, f, wide) => (list.indexOf(f) - (list.length - 1) / 2) * Math.min(wide, (narrow ? 16 : 40) / Math.max(1, list.length - 1))
  for (const f of all) {
    const a = narrow ? lane(all, f, 6) : lane(all.filter(x => x.app === f.app), f, 9)
    const b = narrow ? a : lane(all.filter(x => x.ai === f.ai), f, 9)
    f.to = [a, b]
    f.off = f.off || [a, b]
  }
}

// spot is where something is after so many pixels of the way, and which way the line runs there.
function spot(f, s) {
  const { points, long, there, half, whole } = f.way
  s = Math.max(0, Math.min(whole, s))
  let lo = 0, hi = long.length - 1
  while (hi - lo > 1) { const m = (lo + hi) >> 1; if (long[m] <= s) lo = m; else hi = m }
  const part = (s - long[lo]) / (long[hi] - long[lo] || 1), [x, y] = points[lo], [u, v] = points[hi]
  const angle = Math.atan2(v - y, u - x)
  const mix = !there || lo >= half ? 1 : lo < there ? 0 : (lo - there) / (half - there), off = f.off[0] + (f.off[1] - f.off[0]) * mix
  return [x + (u - x) * part - Math.sin(angle) * off, y + (v - y) * part + Math.cos(angle) * off, angle]
}

function step(now) {
  frame = 0
  let less = false
  for (const [id, f] of flows) {
    f.off = f.off && f.to && f.off.map((o, i) => Math.abs(f.to[i] - o) < .2 ? f.to[i] : o + (f.to[i] - o) * .12)
    if (!f.way || f.over && now - Math.max(f.over, f.from) > (f.way.whole + tail) / speed * 1000 + 200) less = flows.delete(id)
  }
  if (less) return draw() // Its app goes back to grey.
  lanes()
  paint(now)
  if (flows.size) frame = requestAnimationFrame(step)
}

function paint(now) {
  const canvas = document.querySelector('.hub .drops'), c = canvas && canvas.getContext('2d')
  if (!c) return
  c.setTransform(canvas.dots || 1, 0, 0, canvas.dots || 1, 0, 0)
  c.clearRect(0, 0, canvas.width, canvas.height)
  c.lineCap = 'butt'
  const all = [...flows.values()].filter(f => f.way && f.off)
  for (const f of all) {
    c.strokeStyle = colour(f)
    c.globalAlpha = f.over ? .5 * Math.max(0, 1 - (now - f.over) / 2400) : .5
    c.lineWidth = 2
    c.beginPath()
    for (let s = 0; s < f.way.whole + 5; s += 5) c.lineTo(...spot(f, s).slice(0, 2))
    c.stroke()
  }
  for (const f of all) {
    if (f.was && now - f.was.at < 250) drops(c, f, f.was.writing, f.was.from, Infinity, now, 1 - (now - f.was.at) / 250)
    drops(c, f, f.writing, f.from, f.over || Infinity, now, 1)
  }
  c.globalAlpha = 1
}
const colour = f => f.app ? shades[shadeOf(S.apps.find(a => a.id === f.app))] || shades.tag : shades.tag

function drops(c, f, writing, from, over, now, seen) {
  const gone = (now - from) / 1000 * speed
  if (gone < 0) return
  const { whole } = f.way, name = f.app && (S.apps.find(a => a.id === f.app) || {}).name
  for (let k = Math.max(0, Math.floor((gone - whole - tail) / apart)); k * apart <= gone; k++) {
    if (from + k * apart / speed * 1000 > over) break
    const s = gone - k * apart
    if (s <= whole + tail) drop(c, f, writing ? whole - s : s, writing ? -1 : 1, writing, [...name || ''][0]?.toUpperCase(), seen)
  }
}

// drop draws one: a round head with a nose, and a tail that follows the line and thins out behind it.
function drop(c, f, s, to, answer, letter, seen) {
  const { whole } = f.way, own = colour(f), wide = answer ? 6 : 4, sides = [[], []]
  for (let u = 0; u <= tail; u += 4) {
    const at = s - to * u
    if (at < 0 || at > whole) continue
    const [x, y, angle] = spot(f, at), w = wide * (1 - u / tail)
    sides[0].push([x - Math.sin(angle) * w, y + Math.cos(angle) * w])
    sides[1].unshift([x + Math.sin(angle) * w, y - Math.cos(angle) * w])
  }
  if (sides[0].length > 1) {
    const [x, y] = spot(f, s), [u, v] = spot(f, s - to * tail), fade = c.createLinearGradient(x, y, u, v)
    fade.addColorStop(0, own)
    fade.addColorStop(1, own + '10')
    c.globalAlpha = seen
    c.fillStyle = fade
    c.beginPath()
    for (const [a, b] of sides.flat()) c.lineTo(a, b)
    c.fill()
  }
  if (s < 0 || s > whole) return
  const [x, y, angle] = spot(f, s), way = to > 0 ? angle : angle + Math.PI, r = innerWidth <= 760 ? 8.5 : 10, open = .8
  c.globalAlpha = seen
  c.beginPath()
  c.arc(x, y, r, way + open, way - open + 2 * Math.PI)
  c.lineTo(x + Math.cos(way) * (r + 7.5), y + Math.sin(way) * (r + 7.5))
  c.closePath()
  c.lineJoin = 'round'
  c.lineWidth = 2
  c.strokeStyle = own
  c.fillStyle = answer ? own : shades.paper
  c.fill(); c.stroke()
  c.fillStyle = answer ? letter ? shades.paper : shades['tag-ink'] : letter ? own : shades['tag-ink']
  if (letter) {
    c.font = `700 ${r * 1.2}px system-ui, sans-serif`
    c.textAlign = 'center'
    c.textBaseline = 'alphabetic'
    const m = c.measureText(letter)
    c.fillText(letter, x, y + (m.actualBoundingBoxAscent - m.actualBoundingBoxDescent) / 2)
  } else for (const e of [-3.6, 3.6]) { c.beginPath(); c.arc(x + e, y, 2.2, 0, 7); c.fill() } // The owl's own question looks at one.
}
