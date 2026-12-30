// A list of programs for WinGet on this computer, as Microsoft's is one: node test/winget-source.mjs <port> <a file with a certificate> <folder>...
// Every folder holds the three texts of one version, as pack/windows/winget/make.sh writes them. A real list is what WinGet looks things up
// in when it is asked to update or to remove, and no text that lies on a disk can stand in for that.
import { readFileSync, readdirSync } from 'node:fs'
import { createServer } from 'node:https'
import { join } from 'node:path'

const [port, pfx, ...folders] = process.argv.slice(2)

// The part of YAML that these texts use: words, and lists and groups by their distance from the edge.
function read(text) {
  const lines = text.split(/\r?\n/).filter(l => l.trim() && !l.startsWith('#'))
  const word = s => s.replace(/^'(.*)'$/, '$1')
  const far = l => l.search(/\S/)
  function block(at) {
    if (lines[0].trimStart().startsWith('- ')) {
      const out = []
      while (lines.length && far(lines[0]) === at && lines[0].trimStart().startsWith('- ')) {
        const l = lines[0].replace('- ', '  ')
        if (/^\s*\w+:( |$)/.test(l)) { lines[0] = l; out.push(block(at + 2)) } else { out.push(word(l.trim())); lines.shift() }
      }
      return out
    }
    const out = {}
    while (lines.length && far(lines[0]) === at && !lines[0].trimStart().startsWith('- ')) {
      const [, name, value] = /^\s*(\w+):\s*(.*)$/.exec(lines.shift())
      out[name] = value ? word(value) : block(far(lines[0]))
    }
    return out
  }
  return block(0)
}
const versions = folders.map(f => {
  const all = Object.fromEntries(readdirSync(f).map(n => [/\.(installer|locale)\./.exec(n)?.[1] ?? 'version', read(readFileSync(join(f, n), 'utf8'))]))
  const { Installers, PackageIdentifier, PackageVersion, ManifestType, ManifestVersion, ...every } = all.installer
  for (const o of [all.locale]) { delete o.ManifestType; delete o.ManifestVersion; delete o.PackageIdentifier; delete o.PackageVersion }
  return { PackageIdentifier, PackageVersion, DefaultLocale: all.locale, Installers: Installers.map(i => ({ ...every, ...i })) }
})
const one = versions[0], same = (a, b) => String(a).toLowerCase() === String(b).toLowerCase()
const fits = ({ PackageMatchField: field, RequestMatch: { KeyWord: k, SecondaryKeyWord: s, MatchType: how } }) => {
  const has = v => how === 'Exact' || how === 'CaseInsensitive' ? same(v, k) : String(v).toLowerCase().includes(String(k).toLowerCase())
  const entries = versions.flatMap(v => v.Installers.flatMap(i => i.AppsAndFeaturesEntries ?? []))
  if (field === 'PackageIdentifier') return has(one.PackageIdentifier)
  if (field === 'PackageName') return has(one.DefaultLocale.PackageName)
  if (field === 'UpgradeCode') return entries.some(e => same(e.UpgradeCode, k))
  if (field === 'ProductCode') return versions.some(v => v.Installers.some(i => same(i.ProductCode, k)))
  if (field === 'NormalizedPackageNameAndPublisher') return same(one.DefaultLocale.PackageName, k) && same(one.DefaultLocale.Publisher, s)
  return false
}
createServer({ pfx: readFileSync(pfx), passphrase: 'test' }, async (q, r) => {
  let body = ''
  for await (const c of q) body += c
  const say = (Data, code = 200) => { console.log(q.method, q.url, body, '->', code); r.writeHead(code, { 'Content-Type': 'application/json' }).end(Data && JSON.stringify({ Data })) }
  const path = q.url.split('?')[0]
  if (path === '/api/information') return say({ SourceIdentifier: 'AnyOwl.Test', ServerSupportedVersions: ['1.1.0', '1.4.0', '1.5.0', '1.6.0', '1.7.0', '1.9.0', '1.10.0'] })
  if (path === '/api/manifestSearch') {
    const { Query, Inclusions = [], Filters = [] } = JSON.parse(body)
    const any = [...Query ? [{ PackageMatchField: 'PackageIdentifier', RequestMatch: Query }, { PackageMatchField: 'PackageName', RequestMatch: Query }] : [], ...Inclusions]
    if (any.length && !any.some(fits) || !Filters.every(fits)) return say(null, 204)
    return say([{ PackageIdentifier: one.PackageIdentifier, PackageName: one.DefaultLocale.PackageName, Publisher: one.DefaultLocale.Publisher, Versions: versions.map(v => ({ PackageVersion: v.PackageVersion, UpgradeCodes: [...new Set(v.Installers.flatMap(i => (i.AppsAndFeaturesEntries ?? []).map(e => e.UpgradeCode)))] })) }])
  }
  if (path === `/api/packageManifests/${one.PackageIdentifier}`) return say({ PackageIdentifier: one.PackageIdentifier, Versions: versions.map(({ PackageIdentifier, ...v }) => v) })
  say(null, 404)
}).listen(+port, '127.0.0.1')
