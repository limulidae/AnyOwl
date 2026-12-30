// An answer on its way: await it for the whole, or loop over it for the words as they are written.

export class OwlError extends Error {
  name = 'OwlError'
  constructor({ code = 'ai_failed', message = '', fix = '', said = '' }) {
    super(message)
    this.code = code
    this.fix = fix
    this.said = said
  }
}

export class Answer {
  #events = []
  #stop
  #wake
  #over
  /** Whole: everything the answer came with, once it is there. */
  whole

  constructor(from, stop) {
    this.#stop = stop
    this.#next()
    this.whole = this.#read(from)
    // Whoever only loops hears of a failure there. Nobody has to catch it twice.
    this.whole.catch(() => {})
  }

  #next() { this.#over = new Promise(r => { this.#wake = r }) }

  async #read(from) {
    const tell = () => { const wake = this.#wake; this.#next(); wake() }
    try {
      for await (const e of from) {
        this.#events.push(e)
        tell()
        if (e.type === 'done') return e
        if (e.type === 'error') throw new OwlError(e)
      }
      throw new OwlError({ code: 'broken_off', message: 'The answer broke off.', fix: 'Ask again.' })
    } catch (e) {
      this.#events.push(e instanceof Error ? e : new OwlError({}))
      tell()
      throw e
    }
  }

  /** Everything that happens on the way, one event after the other. */
  async *events() {
    for (let n = 0; ;) {
      const over = this.#over
      if (n === this.#events.length) { await over; continue }
      const e = this.#events[n++]
      if (e instanceof Error) throw e
      if (e.type === 'error') continue // Thrown next, as an error.
      yield e
      if (e.type === 'done') return
    }
  }

  async *[Symbol.asyncIterator]() {
    let some = false
    for await (const e of this.events()) {
      if (e.type === 'text') { some = true; yield e.text }
      // Some AIs give the whole answer at once.
      if (e.type === 'done' && !some && e.text) yield e.text
    }
  }

  then(yes, no) { return this.whole.then(e => 'json' in e ? e.json : e.text).then(yes, no) }
  catch(no) { return this.then(undefined, no) }
  finally(f) { return this.then(v => { f(); return v }, e => { f(); throw e }) }

  /** Stop it. Resolves when nothing of it runs any more. */
  stop() { return this.#stop() }
}

/** The part that is the same for a program and for a site. `send(question)` gives { events, stop }. */
export class AI {
  #send
  #soon
  #said = 0
  constructor(send, soon) { this.#send = send; this.#soon = soon }

  /** Say that the person began to write a question, with what you will ask it with, but for the text. The answer then begins sooner.
   *  Nothing is asked or counted. Call it on every key if you like. */
  soon(more = {}) {
    if (Date.now() - this.#said < 5000) return
    this.#said = Date.now()
    const { signal, text, images, ...question } = more
    // It is only a hint: an AnyOwl that does not know it, or does not run, is no reason to fail.
    Promise.resolve(this.#soon?.(question)).catch(() => {})
  }

  ask(text, more = {}) {
    this.#said = 0
    const q = typeof text === 'string' ? { ...more, text } : { ...text }
    const { signal, ...question } = q
    const { events, stop } = this.#send(question)
    const answer = new Answer(events, stop)
    if (signal) {
      if (signal.aborted) answer.stop()
      else signal.addEventListener('abort', () => answer.stop(), { once: true })
    }
    return answer
  }

  /** A conversation: each question knows what was said before. `talk.id` finds it again later. When AnyOwl has forgotten it, a
   *  question fails with `not_found`, and the next one begins a new conversation. */
  talk({ id, ...always } = {}) {
    const talk = {
      id,
      soon: (more = {}) => this.soon({ ...always, ...more, ...(talk.id ? { after: talk.id } : { remember: true }) }),
      ask: (text, more = {}) => {
        const answer = this.ask(text, { ...always, ...more, ...(talk.id ? { after: talk.id } : { remember: true }) })
        answer.whole.then(e => { talk.id = e.conversation || talk.id }, e => { if (e.code === 'not_found') talk.id = undefined })
        return answer
      },
    }
    return talk
  }
}
