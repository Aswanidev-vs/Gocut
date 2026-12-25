import { Events } from '@wailsio/runtime'

// Wails v3 delivers events as `WailsEvent` objects (`{ name, data }`), while
// v2 callbacks received the payload directly. Keep the app-facing contract
// payload-first so existing handlers don't have to know about the envelope.
const subscriptions = new WeakMap()

export function onWailsEvent(event, callback) {
  try {
    const off = Events.On(event, (ev) => {
      callback(ev && typeof ev === 'object' && 'data' in ev ? ev.data : ev)
    })
    let list = subscriptions.get(callback)
    if (!list) {
      list = []
      subscriptions.set(callback, list)
    }
    list.push({ event, off })
    return off
  } catch (_) {
    /* runtime unavailable (browser/dev preview) */
    return () => {}
  }
}

export function offWailsEvent(event, callback) {
  try {
    const list = subscriptions.get(callback)
    if (list) {
      const remaining = []
      for (const entry of list) {
        if (entry.event === event) {
          try { entry.off?.() } catch (_) {}
        } else {
          remaining.push(entry)
        }
      }
      if (remaining.length) subscriptions.set(callback, remaining)
      else subscriptions.delete(callback)
    } else {
      // Fallback for callers that didn't keep the original callback reference.
      Events.Off(event)
    }
  } catch (_) { /* runtime unavailable */ }
}

export function emitWailsEvent(event, data) {
  try {
    Events.Emit(event, data)
  } catch (_) { /* runtime unavailable */ }
}
