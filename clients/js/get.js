// For the page of a website: where a person who does not have AnyOwl yet gets the file for their computer.
//
//   import { getAnyOwl } from 'anyowl/get'
//   const file = getAnyOwl()
//   file ? link.href = file : say('AnyOwl runs on a computer. Open this page there.')

const from = 'https://github.com/limulidae/AnyOwl'

export function getAnyOwl({ userAgent = '', maxTouchPoints = 0 } = globalThis.navigator ?? {}) {
  // An iPad says that it is a Mac. No Mac has a screen for more than one finger.
  if (/Android|iPhone|iPad|Mobile/i.test(userAgent) || /Macintosh/.test(userAgent) && maxTouchPoints > 1) return ''
  if (/Windows/.test(userAgent)) return from + '/releases/latest/download/AnyOwl-Setup.exe'
  if (/Macintosh/.test(userAgent)) return from + '/releases/latest/download/AnyOwl-Mac.zip'
  return from + '/blob/main/INSTALL.md#linux'
}
