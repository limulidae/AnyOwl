'use strict'
// The page is written anew from what is known, and only what differs is changed: what somebody is typing stays as it is.

const h = (tag, props, ...kids) => ({ tag, props: props || {}, kids: kids.flat(9).filter(k => k !== null && k !== undefined && k !== false && k !== true).map(k => typeof k === 'object' ? k : { text: String(k) }) })
const SVG = 'http://www.w3.org/2000/svg'

function make(v, svg) {
  if (v.text !== undefined) return document.createTextNode(v.text)
  svg = svg || v.tag === 'svg'
  const el = svg ? document.createElementNS(SVG, v.tag) : document.createElement(v.tag)
  el.was = { props: {}, kids: [] }
  change(el, v, svg)
  if (v.props.ready) v.props.ready(el)
  return el
}

function change(el, v, svg) {
  svg = svg || v.tag === 'svg'
  const was = el.was.props
  for (const [k, x] of Object.entries({ ...Object.fromEntries(Object.keys(was).map(k => [k, undefined])), ...v.props })) {
    if (k === 'key' || k === 'ready' || k === 'value' || k === 'checked') continue
    if (k.startsWith('on')) el[k] = x || null
    else if (x === was[k]) continue
    else if (k === 'fill') el.style.setProperty('--fill', x)
    else if (x === undefined || x === false || x === null) el.removeAttribute(k)
    else el.setAttribute(k, x === true ? '' : x)
  }
  put(el, v.kids, svg)
  // After the children: a select has its options by now. What was typed is left alone until the value itself is another.
  for (const k of ['value', 'checked']) if (k in v.props && v.props[k] !== was[k]) el[k] = v.props[k]
  el.was = v
}

function put(el, kids, svg) {
  const old = [...el.childNodes], named = new Map(), used = new Set()
  for (const n of old) if (n.was && n.was.props.key !== undefined) named.set(n.was.props.key, n)
  let next = 0
  kids.forEach((v, i) => {
    let n = v.props && v.props.key !== undefined ? named.get(v.props.key) : undefined
    if (!n && !(v.props && v.props.key !== undefined)) {
      while (next < old.length && (used.has(old[next]) || old[next].was && old[next].was.props.key !== undefined)) next++
      const o = old[next]
      if (o && (v.text !== undefined ? o.nodeType === 3 : o.was && o.was.tag === v.tag)) n = o, next++
    }
    if (n && n.was && n.was.tag !== v.tag) n = undefined
    if (!n) n = make(v, svg)
    else if (v.text !== undefined) { if (n.data !== v.text) n.data = v.text } else change(n, v, svg)
    used.add(n)
    if (el.childNodes[i] !== n) el.insertBefore(n, el.childNodes[i] || null)
  })
  while (el.childNodes.length > kids.length) el.lastChild.remove()
}
