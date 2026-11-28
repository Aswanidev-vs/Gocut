import { onMounted, onUnmounted } from 'vue'
import { getActivePinia } from 'pinia'
import { useSettingsStore } from '../stores/settingsStore'
import { useHistoryStore } from '../stores/historyStore'
import { useTimelineStore } from '../stores/timelineStore'
import { useUiStore } from '../stores/uiStore'

function getComboString(e) {
  let combo = []
  if (e.ctrlKey || e.metaKey) combo.push('ctrl')
  if (e.shiftKey) combo.push('shift')
  if (e.altKey) combo.push('alt')

  if (e.key !== 'Control' && e.key !== 'Shift' && e.key !== 'Alt' && e.key !== 'Meta') {
    combo.push(e.key.toLowerCase())
  }
  return combo.join('+')
}

let shuttleInterval = null

export function useHotkeys() {
  const handleKeyDown = (e) => {
    const tag = e.target.tagName.toLowerCase()
    if (tag === 'input' || tag === 'textarea' || e.target.isContentEditable) return

    const combo = getComboString(e)
    if (!combo) return

    const settings = useSettingsStore()
    const ui = useUiStore()
    // The Design workspace owns its own history, clipboard and transport.
    // Handling them here as well caused double undo and Space toggling both
    // the timeline player and the design viewer.
    const isDesign = ui.activeWorkspace === 'design'

    switch (combo) {
      case settings.shortcuts.undo:
        if (isDesign) return
        e.preventDefault()
        useHistoryStore().undo()
        break
      case settings.shortcuts.redo:
        if (isDesign) return
        e.preventDefault()
        useHistoryStore().redo()
        break
      case settings.shortcuts.cut:
        if (isDesign) return
        e.preventDefault()
        useTimelineStore().cutSelected()
        break
      case settings.shortcuts.copy:
        if (isDesign) return
        e.preventDefault()
        useTimelineStore().copySelected()
        break
      case settings.shortcuts.paste:
        if (isDesign) return
        e.preventDefault()
        useTimelineStore().pasteSelected()
        break
      case settings.shortcuts.duplicate:
        if (isDesign) return
        e.preventDefault()
        duplicateSelectedClips(useTimelineStore())
        break
      case settings.shortcuts.export:
        e.preventDefault()
        openExportDialog()
        break
      case settings.shortcuts.shuttleReverse:
        if (isDesign) return
        e.preventDefault()
        startShuttle(-1)
        break
      case settings.shortcuts.shuttleStop:
        if (isDesign) return
        e.preventDefault()
        stopShuttle()
        break
      case settings.shortcuts.shuttleForward:
        if (isDesign) return
        e.preventDefault()
        startShuttle(1)
        break
    }
  }

  onMounted(() => window.addEventListener('keydown', handleKeyDown))
  onUnmounted(() => {
    window.removeEventListener('keydown', handleKeyDown)
    stopShuttle()
  })
}

function duplicateSelectedClips(timeline) {
  const selected = timeline.selectedClips
  if (!selected.length) return
  selected.map(clip => ({
    ...clip,
    id: undefined,
    startTime: clip.startTime + clip.duration + 0.1,
  })).forEach(clip => timeline.addClip(clip))
}

function openExportDialog() {
  window.dispatchEvent(new CustomEvent('shortcut:export'))
}

function startShuttle(direction) {
  stopShuttle()
  const playerStore = getPlayerStore()
  if (!playerStore) return
  shuttleInterval = setInterval(() => {
    const step = direction * (1 / 30)
    playerStore.seek(Math.max(0, playerStore.currentTime + step))
  }, 100)
}

function stopShuttle() {
  if (shuttleInterval) clearInterval(shuttleInterval)
  shuttleInterval = null
}

function getPlayerStore() {
  try {
    const pinia = getActivePinia()
    return pinia?._s?.get('player') ?? null
  } catch (_) {
    return null
  }
}
