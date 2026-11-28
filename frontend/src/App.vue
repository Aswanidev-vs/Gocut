<script setup>
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useProjectStore } from './stores/projectStore'
import { useUiStore } from './stores/uiStore'
import { useTimelineStore } from './stores/timelineStore'
import { useHistoryStore } from './stores/historyStore'
import { usePlayerStore } from './stores/playerStore'
import { OpenFilePicker } from './lib/wails'
import { Film, FolderOpen, FilePlus, Sparkles, Scissors, Palette, Headphones, X, Command } from 'lucide-vue-next'
import { useHotkeys } from './composables/useHotkeys'
import { useDesignHistoryStore } from './stores/designHistoryStore'
import { useDesignStore } from './stores/designStore'

import TopBar from './components/layout/TopBar.vue'
import LeftPanel from './components/layout/LeftPanel.vue'
import RightPanel from './components/layout/RightPanel.vue'
import TimelinePanel from './components/timeline/TimelinePanel.vue'
import PreviewPlayer from './components/preview/PreviewPlayer.vue'
import NewProjectDialog from './components/common/NewProjectDialog.vue'
import ExportDialog from './components/export/ExportDialog.vue'
import CommandPalette from './components/common/CommandPalette.vue'
import ToastContainer from './components/common/ToastContainer.vue'
import StudioWorkspace from './components/studio/StudioWorkspace.vue'

const projectStore = useProjectStore()
const uiStore = useUiStore()
const timelineStore = useTimelineStore()
const historyStore = useHistoryStore()
const designHistoryStore = useDesignHistoryStore()
const designStore = useDesignStore()

useHotkeys()

const isLoaded = ref(false)
const isCommandPaletteOpen = ref(false)

const WORKSPACES = [
  { id: 'edit', label: 'Edit', icon: Scissors, hint: 'Timeline editing' },
  { id: 'design', label: 'Design', icon: Sparkles, hint: 'Node compositing' },
  { id: 'color', label: 'Color', icon: Palette, hint: 'Color grading' },
  { id: 'audio', label: 'Audio', icon: Headphones, hint: 'Audio mixer' },
]

onMounted(() => {
  projectStore.fetchRecentProjects().catch(() => {})
  setTimeout(() => { isLoaded.value = true }, 80)

  // Global keyboard shortcuts.
  window.addEventListener('keydown', onKeyDown)
  window.addEventListener('beforeunload', onBeforeUnload)
  window.addEventListener('shortcut:export', onShortcutExport)
  window.addEventListener('shortcut:openProject', onShortcutOpenProject)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeyDown)
  window.removeEventListener('beforeunload', onBeforeUnload)
  window.removeEventListener('shortcut:export', onShortcutExport)
  window.removeEventListener('shortcut:openProject', onShortcutOpenProject)
})

watch(() => projectStore.project?.id, () => {
  // Design state is global; don't carry one project's composition into another.
  designStore.clearComposition()
  historyStore.clearHistory()
  designHistoryStore.clearHistory()
  if (projectStore.hasProject) {
    historyStore.pushSnapshot()
    // Baseline for the design workspace so the first edit is undoable.
    designHistoryStore.pushSnapshot()
  }
}, { immediate: true })

function onBeforeUnload(e) {
  if (projectStore.hasProject && projectStore.isDirty) {
    projectStore.flushAutosave().catch(() => {})
    e.preventDefault()
    e.returnValue = ''
  }
}

function onKeyDown(e) {
  if (!projectStore.hasProject) return
  if (['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target.tagName)) return
  const isDesign = uiStore.activeWorkspace === 'design'
  // Design has its own transport, tools and clipboard. Without this guard a
  // single keypress also drove the timeline player / timeline history.
  if (isDesign && !((e.ctrlKey || e.metaKey) && ['s', 'e', 'k', 'n', 'o'].includes(e.key.toLowerCase()))) return
  // Space — toggle playback
  if (e.code === 'Space') {
    e.preventDefault()
    usePlayerStore().togglePlay()
  }
  // Delete / Backspace — delete selected
  if (e.code === 'Delete' || e.code === 'Backspace') {
    e.preventDefault()
    timelineStore.removeSelected()
  }
  // S — toggle snap
  if ((e.key === 's' || e.key === 'S') && !e.ctrlKey && !e.metaKey) {
    timelineStore.snapEnabled = !timelineStore.snapEnabled
    uiStore.addToast(`Snap ${timelineStore.snapEnabled ? 'on' : 'off'}`, 'info', 1200)
  }
  // C — razor tool, V / Escape — back to select tool
  if ((e.key === 'c' || e.key === 'C') && !e.ctrlKey && !e.metaKey) {
    e.preventDefault()
    timelineStore.setActiveTool('razor')
    uiStore.addToast('Razor tool', 'info', 1200)
  }
  if ((e.key === 'v' || e.key === 'V' || e.key === 'Escape') && !e.ctrlKey && !e.metaKey) {
    if (timelineStore.activeTool !== 'select') {
      timelineStore.setActiveTool('select')
      uiStore.addToast('Select tool', 'info', 1200)
    }
  }
  // Ctrl+S — save
  if ((e.ctrlKey || e.metaKey) && e.key === 's') {
    e.preventDefault()
    projectStore.saveProject().then(() => {
      uiStore.addToast('Saved', 'success', 1200)
    }).catch(err => uiStore.addToast('Save failed: ' + err, 'error'))
  }
  // Ctrl+E — export dialog
  if ((e.ctrlKey || e.metaKey) && e.key === 'e') {
    e.preventDefault()
    uiStore.isExportDialogOpen = true
  }
  // Ctrl+K — command palette
  if ((e.ctrlKey || e.metaKey) && (e.key === 'k' || e.key === 'K')) {
    e.preventDefault()
    isCommandPaletteOpen.value = true
  }
  // Ctrl+N / Ctrl+O — project shortcuts advertised in the command palette
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'n') {
    e.preventDefault()
    uiStore.isNewProjectDialogOpen = true
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'o') {
    e.preventDefault()
    onShortcutOpenProject()
  }
}

// Listen for shortcut:export event from useHotkeys
function onShortcutExport() {
  uiStore.isExportDialogOpen = true
}

function onShortcutOpenProject() {
  openProject()
}

function openNewProjectDialog() {
  uiStore.isNewProjectDialogOpen = true
}

async function openProject(selectedPath) {
  try {
    let projectPath = selectedPath
    if (!projectPath) {
      const paths = await OpenFilePicker([{ name: 'Gocut Project', extensions: ['gocut', 'json'] }])
      if (!Array.isArray(paths) || paths.length === 0) return
      projectPath = paths[0]
    }
    await projectStore.loadProject(projectPath)
    uiStore.addToast('Project loaded', 'success', 1500)
  } catch (error) {
    uiStore.addToast('Failed to open: ' + (error?.message || error), 'error')
  }
}

async function deleteRecent(id) {
  try {
    await projectStore.deleteRecentProject(id)
    uiStore.addToast('Removed from recents', 'success', 1500)
  } catch (err) {
    uiStore.addToast('Failed to remove: ' + (err?.message || err), 'error')
  }
}

async function clearRecent() {
  try {
    await projectStore.clearRecentProjects()
    uiStore.addToast('Recent projects cleared', 'success', 1500)
  } catch (err) {
    uiStore.addToast('Failed to clear: ' + (err?.message || err), 'error')
  }
}

const stats = computed(() => ({
  assets: projectStore.project?.assets?.length || 0,
  clips: timelineStore.clips.length,
  tracks: timelineStore.tracks.length,
}))

const leftWidth = ref(260)
const rightWidth = ref(300)
const bottomHeight = ref(256)

let activeDrag = null
function startDrag(e, panel) {
  activeDrag = panel
  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', stopDrag)
  // Prevent text selection during drag
  e.preventDefault()
}

function onDrag(e) {
  if (!activeDrag) return
  if (activeDrag === 'left') {
    const isDesign = uiStore.activeWorkspace === 'design'
    const maxX = isDesign ? window.innerWidth - 400 : window.innerWidth - rightWidth.value - 200
    leftWidth.value = Math.max(150, Math.min(e.clientX, maxX))
  } else if (activeDrag === 'right') {
    rightWidth.value = Math.max(150, Math.min(window.innerWidth - e.clientX, window.innerWidth - leftWidth.value - 200))
  } else if (activeDrag === 'bottom') {
    // topBar is usually 48px, but we can just use bounding rects if needed.
    // e.clientY is absolute. The timeline is at the bottom.
    // bottom height = window.innerHeight - e.clientY
    bottomHeight.value = Math.max(100, Math.min(window.innerHeight - e.clientY, window.innerHeight - 150))
  }
}

function stopDrag() {
  activeDrag = null
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
}
</script>

<template>
  <div class="flex flex-col h-screen w-screen bg-bg text-text-primary font-dm-sans overflow-hidden select-none">
    <!-- Loading -->
    <div v-if="!isLoaded" class="flex-1 flex items-center justify-center">
      <div class="flex items-center gap-2 text-text-secondary text-sm">
        <div class="w-4 h-4 border-2 border-accent border-t-transparent rounded-full animate-spin" />
        Loading…
      </div>
    </div>

    <!-- Home screen -->
    <div v-else-if="!projectStore.hasProject" class="flex-1 overflow-y-auto bg-surface-app">
      <div class="h-12 px-6 flex items-center border-b border-white/10 bg-surface-panel">
        <div class="flex items-center gap-2.5">
          <img src="./assets/images/logo-universal.png" alt="" class="w-6 h-6 rounded-sm object-contain bg-surface-raised border border-white/10" />
          <span class="text-sm font-semibold tracking-tight">Gocut</span>
          <span class="text-[9px] font-jetbrains-mono text-ink-faint px-1.5 py-0.5 rounded-sm border border-white/10">v0.1.0</span>
        </div>
      </div>

      <div class="mx-auto w-full max-w-3xl px-6 py-12">
        <div class="relative overflow-hidden rounded-lg border border-white/10 bg-surface-panel">
          <div
            class="absolute inset-0 pointer-events-none opacity-40"
            style="background-image: linear-gradient(rgba(255,255,255,0.03) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,0.03) 1px, transparent 1px); background-size: 28px 28px;"
          />
          <div class="relative px-8 py-10">
            <div class="text-[10px] uppercase tracking-[0.18em] text-accent mb-4">Local studio</div>
            <h1 class="text-3xl font-semibold text-text-primary tracking-tight mb-2">Edit on your machine.</h1>
            <p class="text-sm text-text-secondary max-w-lg leading-relaxed">
              An open-source, offline video editor for Windows, macOS and Linux. Your media never leaves this computer.
            </p>
            <div class="flex flex-wrap items-center gap-2 mt-8">
              <button
                type="button"
                class="flex items-center gap-2 px-5 py-2.5 rounded-md bg-accent text-surface-app text-sm font-semibold hover:bg-accent-hover transition-colors shadow-lg shadow-accent/20"
                @click="openNewProjectDialog"
              ><FilePlus :size="16" /> New project</button>
              <button
                type="button"
                class="flex items-center gap-2 px-5 py-2.5 rounded-md border border-white/10 text-sm text-text-primary hover:bg-white/10 transition-colors"
                @click="openProject()"
              ><FolderOpen :size="16" /> Open project</button>
              <button
                type="button"
                class="flex items-center gap-1.5 px-3 py-2.5 text-xs text-text-secondary hover:text-text-primary transition-colors"
                @click="isCommandPaletteOpen = true"
              ><Command :size="13" /> Commands <span class="font-jetbrains-mono text-ink-faint">Ctrl+K</span></button>
            </div>
          </div>
          <div class="relative grid grid-cols-3 border-t border-white/10">
            <div v-for="s in [
              { value: 'Offline', label: 'No uploads, no account' },
              { value: 'FFmpeg', label: 'Local media engine' },
              { value: 'Open', label: 'Apache 2.0 source' },
            ]" :key="s.value" class="px-5 py-3 border-r border-white/10 last:border-r-0">
              <div class="text-[11px] font-medium text-ink">{{ s.value }}</div>
              <div class="text-[9px] text-ink-faint mt-0.5">{{ s.label }}</div>
            </div>
          </div>
        </div>

        <div v-if="projectStore.recentProjects.length" class="mt-8">
          <div class="flex items-center justify-between mb-3">
            <div class="flex items-center gap-2 text-[10px] uppercase tracking-[0.14em] text-ink-faint">
              <Film :size="12" /> Recent projects
            </div>
            <button
              type="button"
              class="text-[10px] text-ink-faint hover:text-danger uppercase tracking-wider transition-colors"
              @click="clearRecent"
            >Clear all</button>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
            <div
              v-for="rp in projectStore.recentProjects.slice(0, 6)"
              :key="rp.id || rp.path"
              tabindex="0"
              role="button"
              class="group relative flex items-center gap-3 px-4 py-3 rounded-md bg-surface-panel border border-white/10 hover:border-accent/30 hover:bg-surface-raised transition-colors text-left cursor-pointer"
              @click="openProject(rp.path)"
              @keydown.enter="openProject(rp.path)"
            >
              <div class="w-9 h-9 rounded-sm bg-surface-raised border border-white/10 flex items-center justify-center flex-shrink-0">
                <Film :size="15" class="text-accent" />
              </div>
              <div class="flex-1 min-w-0 pr-5">
                <div class="text-sm text-text-primary truncate">{{ rp.name }}</div>
                <div class="text-[10px] font-jetbrains-mono text-ink-faint truncate" :title="rp.path">{{ rp.path }}</div>
              </div>
              <button
                type="button"
                class="absolute right-2 top-1/2 -translate-y-1/2 p-1 rounded-sm hover:bg-danger/20 text-ink-faint hover:text-danger opacity-0 group-hover:opacity-100 focus-visible:opacity-100 transition-all z-10"
                @click.stop="deleteRecent(rp.id || rp.path)"
                title="Remove from recents" aria-label="Remove from recents"
              ><X :size="12" /></button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Editor view -->
    <div v-else class="flex-1 flex flex-col overflow-hidden">
      <TopBar />
      <div class="flex-1 flex overflow-hidden">
        <!-- Design owns its own library rail; showing the media panel here as
             well gave new users two competing left-hand tool lists. -->
        <template v-if="uiStore.activeWorkspace !== 'design'">
          <LeftPanel :style="{ width: leftWidth + 'px' }" />
          <div class="w-1.5 cursor-col-resize hover:bg-accent/50 active:bg-accent/80 z-20 transition-colors" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'left')" />
        </template>

        <div class="flex-1 flex flex-col overflow-hidden bg-bg">
          <template v-if="uiStore.activeWorkspace === 'design'">
            <StudioWorkspace class="flex-1" />
          </template>
          <template v-else>
            <PreviewPlayer class="flex-1" />
            <div class="h-1.5 cursor-row-resize hover:bg-accent/50 active:bg-accent/80 z-20 transition-colors" role="separator" aria-orientation="horizontal" @mousedown="(e) => startDrag(e, 'bottom')" />
            <TimelinePanel :style="{ height: bottomHeight + 'px' }" />
          </template>
        </div>

        <template v-if="uiStore.activeWorkspace !== 'design'">
          <div class="w-1.5 cursor-col-resize hover:bg-accent/50 active:bg-accent/80 z-20 transition-colors" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'right')" />
          <RightPanel :style="{ width: rightWidth + 'px' }" />
        </template>
      </div>

      <!-- Workspace switcher -->
      <div class="h-9 bg-surface-panel border-t border-white/10 flex items-center px-3 flex-shrink-0" role="tablist" aria-label="Workspace">
        <div class="flex items-center gap-1">
          <button
            v-for="ws in WORKSPACES" :key="ws.id" type="button" role="tab"
            :title="ws.hint" :aria-selected="uiStore.activeWorkspace === ws.id"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-sm text-[11px] font-medium transition-colors"
            :class="uiStore.activeWorkspace === ws.id
              ? 'bg-accent/10 text-accent border border-accent/30'
              : 'text-ink-dim hover:text-ink hover:bg-white/10 border border-transparent'"
            @click="uiStore.setActiveWorkspace(ws.id)"
          >
            <component :is="ws.icon" :size="12" />
            {{ ws.label }}
          </button>
        </div>
        <div class="flex-1" />
        <span class="text-[9px] font-jetbrains-mono text-ink-faint hidden md:inline">
          {{ uiStore.activeWorkspace === 'design' ? 'Fusion-style compositing' : 'Editing suite' }}
        </span>
      </div>
    </div>

    <NewProjectDialog />
    <ExportDialog :is-open="uiStore.isExportDialogOpen" @close="uiStore.isExportDialogOpen = false" />
    <ToastContainer />
    <CommandPalette :open="isCommandPaletteOpen" @close="isCommandPaletteOpen = false" />
  </div>
</template>
