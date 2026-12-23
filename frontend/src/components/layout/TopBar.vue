<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { useProjectStore } from '../../stores/projectStore'
import { useUiStore } from '../../stores/uiStore'
import { useHistoryStore } from '../../stores/historyStore'
import { Undo2, Redo2, Download, Save, FolderOpen, FilePlus, Settings as SettingsIcon, Loader2, CheckCircle2, AlertCircle, FolderSymlink } from 'lucide-vue-next'
import SettingsDialog from '../settings/SettingsDialog.vue'
import { OpenFilePicker } from '../../lib/wails'

const projectStore = useProjectStore()
const uiStore = useUiStore()
const history = useHistoryStore()

const isEditingName = ref(false)
const nameInput = ref(projectStore.projectName)
const renameInput = ref(null)

async function startRename() {
  nameInput.value = projectStore.projectName
  isEditingName.value = true
  await nextTick()
  renameInput.value?.focus()
  renameInput.value?.select()
}
async function commitRename() {
  const trimmed = nameInput.value.trim()
  if (!trimmed) {
    nameInput.value = projectStore.projectName
    isEditingName.value = false
    return
  }

  const changed = trimmed !== projectStore.projectName
  try {
    await projectStore.updateProjectName(trimmed)
    if (changed) {
      await projectStore.flushAutosave()
      uiStore.addToast('Project name updated', 'success', 1500)
    }
  } catch (e) {
    uiStore.addToast('Failed to rename: ' + (e?.message || e), 'error')
    nameInput.value = projectStore.projectName
  } finally {
    isEditingName.value = false
  }
}
function cancelRename() {
  nameInput.value = projectStore.projectName
  isEditingName.value = false
}

const ffmpegLabel = computed(() => {
  if (projectStore.ffmpegStatus === 'ready') {
    return 'ffmpeg ready'
  }
  if (projectStore.ffmpegError) {
    if (projectStore.ffmpegError.includes('ffprobe not found')) return 'ffprobe missing'
    if (projectStore.ffmpegError.includes('ffmpeg not found')) return 'ffmpeg missing'
    return 'ffmpeg unavailable'
  }
  return 'checking ffmpeg'
})

const ffmpegTitle = computed(() => {
  if (projectStore.ffmpegStatus === 'ready') {
    return projectStore.ffmpegVersion || 'ffmpeg available'
  }
  if (projectStore.ffmpegError.includes('ffprobe not found')) {
    return 'ffprobe was not found in PATH. Install the full FFmpeg package or add its bin folder to PATH.'
  }
  if (projectStore.ffmpegError.includes('ffmpeg not found')) {
    return 'ffmpeg was not found in PATH. Install FFmpeg and add its bin folder to PATH.'
  }
  return projectStore.ffmpegError || 'Checking FFmpeg availability'
})

onMounted(() => {
  projectStore.checkFFmpeg().catch(() => {})
})

async function onSave() {
  try {
    await projectStore.saveProject()
    uiStore.addToast('Project saved', 'success', 2000)
  } catch (e) {
    if (e?.message !== 'Save cancelled') {
      uiStore.addToast('Failed to save: ' + (e?.message || e), 'error')
    }
  }
}

async function onSelectSaveFolder() {
  try {
    await projectStore.selectSaveDirectory()
    uiStore.addToast('Save directory updated', 'success', 2000)
  } catch (e) {
    uiStore.addToast('Failed to select folder: ' + (e?.message || e), 'error')
  }
}

function onNewProject() {
  if (projectStore.hasProject && projectStore.isDirty && !confirm('You have unsaved changes. Create a new project anyway?')) return
  uiStore.isNewProjectDialogOpen = true
}

async function onOpenProject() {
  if (projectStore.hasProject && projectStore.isDirty && !confirm('You have unsaved changes. Open another project anyway?')) return
  try {
    const paths = await OpenFilePicker([{ name: 'Gocut Project', extensions: ['gocut', 'json'] }])
    if (!Array.isArray(paths) || paths.length === 0) return
    await projectStore.loadProject(paths[0])
    uiStore.addToast('Project loaded', 'success', 1500)
  } catch (e) {
    uiStore.addToast('Failed to open: ' + (e?.message || e), 'error')
  }
}

function openExport() {
  uiStore.isExportDialogOpen = true
}

function openSettings() {
  uiStore.isSettingsDialogOpen = true
}
</script>

<template>
  <div class="ws-header gap-2 select-none">
    <!-- Logo / Home -->
    <button class="ins-icon-btn" @click="projectStore.closeProject()" title="Back to home">
      <img src="../../assets/images/logo-universal.png" alt="Gocut Logo" class="w-5 h-5 rounded" />
    </button>

    <div class="h-5 w-px flex-shrink-0 bg-white/10" />

    <!-- File operations -->
    <div class="flex items-center gap-1">
      <button class="ins-icon-btn" @click="onNewProject" title="New Project">
        <FilePlus :size="14" />
      </button>
      <button class="ins-icon-btn" @click="onOpenProject" title="Open Project">
        <FolderOpen :size="14" />
      </button>
      <button
        v-if="projectStore.hasProject"
        class="ins-icon-btn"
        @click="onSelectSaveFolder"
        :title="projectStore.project?.customSaveDirectory ? 'Save folder: ' + projectStore.project.customSaveDirectory : 'Select Save Folder'"
      >
        <FolderSymlink :size="14" />
      </button>
      <button class="ins-icon-btn" @click="onSave" title="Save Project (Ctrl+S)">
        <Save :size="14" />
      </button>
    </div>

    <div class="h-5 w-px flex-shrink-0 bg-white/10" />

    <!-- Undo / Redo -->
    <div class="flex items-center gap-1">
      <button class="ins-icon-btn" :disabled="!history.canUndo" title="Undo (Ctrl+Z)" aria-label="Undo" @click="history.undo()">
        <Undo2 :size="14" />
      </button>
      <button class="ins-icon-btn" :disabled="!history.canRedo" title="Redo (Ctrl+Y)" aria-label="Redo" @click="history.redo()">
        <Redo2 :size="14" />
      </button>
    </div>

    <div class="h-5 w-px flex-shrink-0 bg-white/10" />

    <!-- Project name -->
    <div class="flex min-w-0 max-w-[280px] items-center">
      <template v-if="isEditingName">
        <input
          ref="renameInput"
          v-model="nameInput"
          class="h-6 w-full min-w-0 rounded-[6px] border border-accent bg-surface-well px-2 text-[11px] text-ink outline-none"
          @keydown.enter.prevent.stop="commitRename"
          @keyup.esc="cancelRename"
          @blur="commitRename"
        />
      </template>
      <button
        v-else
        class="block min-w-0 max-w-[260px] truncate rounded-[6px] px-2 py-1 text-[11px] font-medium text-ink transition-colors hover:bg-white/[0.06]"
        @dblclick="startRename"
        @click="startRename"
        :title="projectStore.projectName"
      >
        {{ projectStore.projectName }}<span
          v-if="projectStore.isDirty"
          class="ml-1 inline-block h-1.5 w-1.5 rounded-full bg-accent align-middle"
          aria-hidden="true"
        />
      </button>
    </div>

    <div class="flex-1" />

    <!-- FFmpeg status: quiet while it is fine, red only when it is not -->
    <div
      class="flex items-center gap-1.5 text-[10px]"
      :class="projectStore.ffmpegStatus === 'missing' ? 'text-danger' : 'text-ink-faint'"
      :title="ffmpegTitle"
    >
      <AlertCircle v-if="projectStore.ffmpegStatus === 'missing'" :size="12" />
      <CheckCircle2 v-else :size="12" />
      <span class="font-jetbrains-mono">{{ ffmpegLabel }}</span>
    </div>

    <div class="h-5 w-px flex-shrink-0 bg-white/10" />

    <button
      class="flex h-7 flex-shrink-0 items-center gap-1.5 rounded-[6px] bg-accent px-2.5 text-[11px] font-medium text-surface-app transition-colors hover:bg-accent-hover"
      @click="openExport"
      title="Export"
    >
      <Download :size="13" />
      Export
    </button>

    <button class="ins-icon-btn" @click="openSettings" title="Settings">
      <SettingsIcon :size="14" />
    </button>
    <SettingsDialog />
  </div>
</template>
