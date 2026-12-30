'use strict'
// A QR code (ISO/IEC 18004) for a short address: bytes, correction level M, up to version 9.

const qrShape = [null, [10, 1, 16], [16, 1, 28], [26, 1, 44], [18, 2, 32], [24, 2, 43], [16, 4, 27], [18, 4, 31], [22, 2, 38, 2], [22, 3, 36, 2]] // Correction bytes of a block, blocks, bytes in each, and blocks that have one more.
const qrMarks = [null, [], [6, 18], [6, 22], [6, 26], [6, 30], [6, 34], [6, 22, 38], [6, 24, 42], [6, 26, 46]]

// qr gives the rows of dots: true is dark.
function qr(text) {
  const data = [...new TextEncoder().encode(text)]
  const room = v => { const [, n, k, more = 0] = qrShape[v]; return n * k + more * (k + 1) }
  let v = 1
  while (v < 10 && data.length + 2 > room(v)) v++
  if (v > 9) throw new Error('too long for this')
  const [ec, n, k, more = 0] = qrShape[v], size = 17 + 4 * v

  // The bytes: that they are bytes, how many, they themselves, and filling.
  const bits = []
  const put = (x, len) => { for (let i = len - 1; i >= 0; i--) bits.push(x >> i & 1) }
  put(4, 4); put(data.length, 8); data.forEach(b => put(b, 8)); put(0, 4)
  while (bits.length % 8) bits.push(0)
  const all = []
  for (let i = 0; i < bits.length; i += 8) all.push(parseInt(bits.slice(i, i + 8).join(''), 2))
  all.length = Math.min(all.length, room(v))
  for (let i = 0; all.length < room(v); i++) all.push(i % 2 ? 17 : 236)

  // Correction: what is left of each block, divided by a polynomial over 256 numbers.
  const exp = [], log = []
  for (let i = 0, x = 1; i < 255; i++) { exp[i] = x; log[x] = i; x = x * 2 ^ (x > 127 ? 285 : 0) }
  const times = (a, b) => a && b ? exp[(log[a] + log[b]) % 255] : 0
  let by = [1]
  for (let i = 0; i < ec; i++) by = [...by, 0].map((x, j) => x ^ times(by[j - 1] || 0, exp[i]))
  const rest = block => {
    const r = [...block, ...Array(ec).fill(0)]
    for (let i = 0; i < block.length; i++) { const f = r[i]; if (f) by.forEach((x, j) => { r[i + j] ^= times(x, f) }) }
    return r.slice(block.length)
  }
  const blocks = []
  for (let i = 0, at = 0; i < n + more; i++) { const len = k + (i >= n ? 1 : 0); blocks.push(all.slice(at, at += len)) }
  const checks = blocks.map(rest), line = []
  for (let i = 0; i <= k; i++) for (const b of blocks) if (i < b.length) line.push(b[i])
  for (let i = 0; i < ec; i++) for (const c of checks) line.push(c[i])
  const flow = line.flatMap(b => [...b.toString(2).padStart(8, '0')].map(Number))

  // What is the same in all codes of this size.
  const dots = Array.from({ length: size }, () => Array(size).fill(null))
  const set = (y, x, on) => { if (y >= 0 && x >= 0 && y < size && x < size) dots[y][x] = !!on }
  for (const [cy, cx] of [[3, 3], [3, size - 4], [size - 4, 3]]) for (let y = -4; y <= 4; y++) for (let x = -4; x <= 4; x++) { const d = Math.max(Math.abs(x), Math.abs(y)); set(cy + y, cx + x, d !== 2 && d !== 4) }
  const marks = qrMarks[v], last = marks.length - 1
  marks.forEach((cy, i) => marks.forEach((cx, j) => {
    if (i === 0 && j === 0 || i === 0 && j === last || i === last && j === 0) return
    for (let y = -2; y <= 2; y++) for (let x = -2; x <= 2; x++) set(cy + y, cx + x, Math.max(Math.abs(x), Math.abs(y)) !== 1)
  }))
  for (let i = 8; i < size - 8; i++) { if (dots[6][i] === null) set(6, i, i % 2 === 0); if (dots[i][6] === null) set(i, 6, i % 2 === 0) }
  const code = (x, len, poly) => { let r = x << len; for (let i = 31; i >= len; i--) if (r >>> i & 1) r ^= poly << i - len; return x << len | r }
  const kind = mask => {
    const f = code(mask, 10, 0x537) ^ 0x5412 // Level M is 0.
    const bit = i => f >> i & 1
    for (let i = 0; i < 6; i++) { set(i, 8, bit(i)); set(8, 5 - i, bit(9 + i)) }
    set(7, 8, bit(6)); set(8, 8, bit(7)); set(8, 7, bit(8))
    for (let i = 0; i < 8; i++) { set(8, size - 1 - i, bit(i)); if (i < 7) set(size - 7 + i, 8, bit(8 + i)) }
    set(size - 8, 8, 1)
  }
  kind(0)
  if (v > 6) { const f = code(v, 12, 0x1f25); for (let i = 0; i < 18; i++) { const a = Math.floor(i / 3), b = size - 11 + i % 3; set(a, b, f >> i & 1); set(b, a, f >> i & 1) } }

  // The bytes run up and down in pairs of columns, where nothing stands yet.
  const free = []
  for (let x = size - 1, up = true; x > 0; x -= 2, up = !up) {
    if (x === 6) x--
    for (let i = 0; i < size; i++) for (const c of [x, x - 1]) { const y = up ? size - 1 - i : i; if (dots[y][c] === null) free.push([y, c]) }
  }
  const masks = [(y, x) => (y + x) % 2, y => y % 2, (y, x) => x % 3, (y, x) => (y + x) % 3, (y, x) => (Math.floor(y / 2) + Math.floor(x / 3)) % 2, (y, x) => y * x % 2 + y * x % 3, (y, x) => (y * x % 2 + y * x % 3) % 2, (y, x) => ((y + x) % 2 + y * x % 3) % 2]
  // The mask with the fewest patterns that confuse a camera.
  const cost = () => {
    let sum = 0, dark = 0
    for (const rows of [dots, dots[0].map((_, x) => dots.map(r => r[x]))]) for (const r of rows) {
      const s = r.map(Number).join('')
      for (const run of s.match(/0{5,}|1{5,}/g) || []) sum += run.length - 2
      for (let i = 0; i + 11 <= size; i++) if (['10111010000', '00001011101'].includes(s.slice(i, i + 11))) sum += 40
    }
    for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) {
      dark += dots[y][x]
      if (y && x && dots[y][x] === dots[y - 1][x] && dots[y][x] === dots[y][x - 1] && dots[y][x] === dots[y - 1][x - 1]) sum += 3
    }
    return sum + 10 * Math.floor(Math.abs(dark * 20 / size / size - 10))
  }
  const draw = m => { kind(m); free.forEach(([y, x], i) => { dots[y][x] = !!((flow[i] || 0) ^ (masks[m](y, x) === 0)) }) }
  let best = 0, least = Infinity
  for (let m = 0; m < 8; m++) { draw(m); const c = cost(); if (c < least) { least = c; best = m } }
  draw(best)
  return dots
}

// qrPicture is the code as a drawing, with the quiet edge that a camera needs. It stays dark on light on a dark page too.
function qrPicture(text, label) {
  const dots = qr(text), n = dots.length + 8
  let d = ''
  dots.forEach((r, y) => { for (let x = 0; x < r.length; x++) if (r[x]) { let w = 1; while (r[x + w]) w++; d += `M${x + 4} ${y + 4}h${w}v1h-${w}z`; x += w } })
  return h('svg', { class: 'qr', viewBox: `0 0 ${n} ${n}`, role: 'img', 'aria-label': label, 'shape-rendering': 'crispEdges' }, h('path', { d }))
}
