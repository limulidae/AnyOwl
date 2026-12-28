'use strict'
// Which language was picked is remembered, and all pages follow.
const kept = localStorage.getItem('language')
function pick(tab, focus) {
  const all = [...tab.parentElement.children]
  for (const t of all) {
    const on = t === tab
    t.setAttribute('aria-selected', on)
    t.tabIndex = on ? 0 : -1
    document.getElementById(t.getAttribute('aria-controls')).hidden = !on
  }
  if (focus) tab.focus()
}
const same = (a, b) => a === b || ['Node', 'JavaScript'].includes(a) && ['Node', 'JavaScript'].includes(b)
const everywhere = name => { for (const t of document.querySelectorAll('[role=tab]')) if (same(t.textContent, name)) pick(t) }
if (kept) everywhere(kept)
for (const tab of document.querySelectorAll('[role=tab]')) {
  tab.addEventListener('click', () => {
    const was = tab.getBoundingClientRect().top
    localStorage.setItem('language', tab.textContent)
    everywhere(tab.textContent)
    pick(tab)
    scrollBy(0, tab.getBoundingClientRect().top - was) // What was pressed stays where it is.
  })
  tab.addEventListener('keydown', e => {
    const to = { ArrowRight: 'nextElementSibling', ArrowLeft: 'previousElementSibling' }[e.key]
    if (to && tab[to]) pick(tab[to], true)
  })
}
for (const b of document.querySelectorAll('.copy')) {
  const words = b.textContent
  b.addEventListener('click', async () => {
    await navigator.clipboard.writeText(b.nextElementSibling.textContent)
    b.textContent = document.documentElement.lang === 'en' ? 'Copied' : '已複製'
    setTimeout(() => { b.textContent = words }, 1500)
  })
}
const menu = document.querySelector('.menu')
menu.addEventListener('click', () => menu.setAttribute('aria-expanded', document.getElementById('nav').classList.toggle('open')))
