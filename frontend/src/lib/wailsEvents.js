import { Events } from '@wailsio/runtime'

export function onWailsEvent(event, callback) {
  try {
    Events.On(event, callback)
  } catch (_) { /* runtime unavailable (browser/dev) */ }
}

export function offWailsEvent(event, callback) {
  try {
    Events.Off(event, callback)
  } catch (_) { /* runtime unavailable (browser/dev) */ }
}

export function emitWailsEvent(event, data) {
  try {
    Events.Emit(event, data)
  } catch (_) { /* runtime unavailable (browser/dev) */ }
}
