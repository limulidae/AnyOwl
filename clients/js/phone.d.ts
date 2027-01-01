import type { About, AI, OwlError } from './index.js'
export { OwlError } from './index.js'

/** A computer that this app knows, with its keys. Store it as it is. */
export interface Home { id: string; at: string; computer: string; keys: object; relays?: object[] }
/** Where the keys are kept. The usual one is the browser's own store, from which no script can read them. */
export interface Keep { get(): Promise<Home[] | null | undefined>; set(homes: Home[] | null): Promise<void> }

export interface Phone extends AI {
  /** The name of the computer that answers. */
  readonly computer: string | undefined
  /** Whether the line to it is there at this moment. */
  readonly connected: boolean
  readonly computers: { id: string; name: string }[]
  /** Which AIs can answer, and how many questions are left today. */
  status(): Promise<{ ready: boolean; paused: boolean; left: number; ai?: About[] }>
  /** Goes to another computer. */
  use(id: string): Promise<void>
  /** One more computer, with the code that its AnyOwl shows. */
  add(code: string): Promise<void>
  /** Tries to connect now, and not only with the next question. */
  again(): Promise<void>
  /** Deletes a conversation. */
  forget(id: string): Promise<void>
  /** Ends the connection with the computer for good. */
  unlink(): Promise<void>
  /** Hangs up. The computer still knows this app. */
  close(): void
}

export interface PhoneError extends OwlError {
  /** With `no_way`: whose network lets no direct connection out. */
  where?: 'here' | 'there'
}

/** The first time with `code`: ten letters from the AnyOwl page, or what is in the picture there. After that without one. */
export function connect(how: {
  app: string
  about?: string
  needs?: { web?: boolean; daily?: number; choose?: boolean; ais?: string[] }
  code?: string
  /** The name of this phone for the AnyOwl page. Usually it is found out. */
  phone?: string
  keep?: Keep
  /** The computer was found, and the person has to press Allow there. */
  onAsk?: (v: { app: string; computer: string }) => void
  /** The line came or went, or the AIs changed. */
  onChange?: () => void
}): Promise<Phone>
export function kept(app: string): Keep
/** Null when this is no code. */
export function readCode(text: string): { at: string; code: string } | null

declare const _default: { connect: typeof connect; kept: typeof kept; readCode: typeof readCode; OwlError: typeof OwlError }
export default _default
