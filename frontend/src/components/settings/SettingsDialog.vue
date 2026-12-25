<template>
  <div v-if="uiStore.isSettingsDialogOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-bg/70 backdrop-blur-sm" @click.self="close">
    <div ref="dialogRef" class="w-[600px] h-[400px] bg-panel border border-white/10 rounded-md shadow-2xl flex overflow-hidden">
      
      <!-- Sidebar -->
      <div class="w-48 border-r border-white/10 bg-bg/50 p-4">
        <h3 class="text-sm font-semibold text-text-primary mb-4">Settings</h3>
        <div class="flex flex-col gap-1">
          <button 
            class="px-3 py-2 text-sm text-left rounded transition-colors"
            :class="activeTab === 'shortcuts' ? 'bg-accent/10 text-accent font-medium' : 'text-text-secondary hover:bg-white/12'"
            @click="activeTab = 'shortcuts'"
          >
            Keyboard Shortcuts
          </button>
        </div>
      </div>

      <!-- Main Content -->
      <div class="flex-1 flex flex-col">
        <div class="flex items-center justify-between px-6 py-4 border-b border-white/10">
          <h2 class="text-lg font-medium text-text-primary">
            {{ activeTab === 'shortcuts' ? 'Keyboard Shortcuts' : 'Settings' }}
          </h2>
          <div class="flex items-center gap-2">
            <button type="button" class="px-2.5 py-1 rounded-[6px] bg-surface-well border border-white/10 text-[10px] text-text-secondary hover:text-text-primary hover:border-white/25 transition-colors disabled:opacity-50"
              :disabled="isCheckingUpdate" @click="checkForUpdates">
              {{ isCheckingUpdate ? 'Checking…' : 'Check for updates' }}
            </button>
            <button class="p-1 rounded hover:bg-white/10 text-text-secondary transition-colors" @click="close">
              <X :size="16" />
            </button>
          </div>
        </div>

        <div class="flex-1 overflow-y-auto p-6">
          <div v-if="activeTab === 'shortcuts'" class="space-y-4">
            
            <div class="flex justify-between items-center mb-6">
              <span class="text-sm text-text-secondary">Customize your editor hotkeys. Click a shortcut to change it.</span>
              <button class="text-xs text-accent hover:underline" @click="settings.resetToDefaults">Reset to Defaults</button>
            </div>

            <div v-for="(label, action) in actionLabels" :key="action" class="flex items-center justify-between py-2 border-b border-white/16">
              <span class="text-sm text-text-primary">{{ label }}</span>
              <button 
                class="px-3 py-1.5 min-w-[80px] rounded text-xs font-mono border transition-colors"
                :class="recordingAction === action ? 'bg-accent text-bg border-accent' : 'bg-bg border-white/10 text-text-secondary hover:border-text-secondary'"
                @click="startRecording(action)"
              >
                {{ recordingAction === action ? 'Press keys...' : formatCombo(settings.shortcuts[action]) }}
              </button>
            </div>

          </div>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { X } from 'lucide-vue-next'
import { useUiStore } from '../../stores/uiStore'
import { useSettingsStore } from '../../stores/settingsStore'
import { CheckForUpdates, GetAppVersion } from '../../lib/wails'
import { useFocusTrap } from '../../composables/useFocusTrap'

const uiStore = useUiStore()
const settings = useSettingsStore()

const activeTab = ref('shortcuts')
const recordingAction = ref(null)
const isCheckingUpdate = ref(false)
const appVersion = ref('dev')

async function checkForUpdates() {
  isCheckingUpdate.value = true
  try {
    const msg = await CheckForUpdates()
    uiStore.addToast(msg || 'Update check started', 'info', 2500)
  } catch (e) {
    uiStore.addToast('Update check failed: ' + (e?.message || e), 'error')
  } finally {
    isCheckingUpdate.value = false
  }
}

const actionLabels = {
  undo: 'Undo',
  redo: 'Redo',
  cut: 'Cut',
  copy: 'Copy',
  paste: 'Paste',
}

function close() {
  uiStore.isSettingsDialogOpen = false
  recordingAction.value = null
}

const dialogRef = ref(null)
const isOpenRef = computed(() => uiStore.isSettingsDialogOpen)
useFocusTrap(dialogRef, isOpenRef, { onEscape: () => { if (recordingAction.value) return; close() } })

function startRecording(action) {
  recordingAction.value = action
}

function handleKeyDown(e) {
  if (!uiStore.isSettingsDialogOpen) return

  // Escape closes the dialog unless a shortcut is being recorded.
  if (!recordingAction.value && e.key === 'Escape') {
    close()
    return
  }

  if (!recordingAction.value) return

  // Prevent default behavior while recording to avoid triggering actual shortcuts
  e.preventDefault()
  
  if (e.key === 'Escape') {
    recordingAction.value = null
    return
  }

  // Only record if a non-modifier key is pressed
  if (e.key !== 'Control' && e.key !== 'Shift' && e.key !== 'Alt' && e.key !== 'Meta') {
    let combo = []
    if (e.ctrlKey || e.metaKey) combo.push('ctrl')
    if (e.shiftKey) combo.push('shift')
    if (e.altKey) combo.push('alt')
    combo.push(e.key.toLowerCase())

    settings.updateShortcut(recordingAction.value, combo.join('+'))
    recordingAction.value = null
  }
}

function formatCombo(combo) {
  if (!combo) return ''
  return combo.split('+').map(k => {
    if (k === 'ctrl') return 'Ctrl'
    if (k === 'alt') return 'Alt'
    if (k === 'shift') return 'Shift'
    return k.toUpperCase()
  }).join(' + ')
}

onMounted(() => {
  GetAppVersion().then(v => { appVersion.value = v || 'dev' }).catch(() => { appVersion.value = 'dev' })
  window.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
})
</script>
