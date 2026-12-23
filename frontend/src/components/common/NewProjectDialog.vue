<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useProjectStore } from '../../stores/projectStore'
import { useUiStore } from '../../stores/uiStore'
import { useFocusTrap } from '../../composables/useFocusTrap'
import { X, FolderOpen, Sparkles } from 'lucide-vue-next'

const projectStore = useProjectStore()
const uiStore = useUiStore()

const projectName = ref('')
const aspectRatio = ref('16:9')
const resolution = ref('1080p')
const fps = ref(30)

const resolutionPresets = {
  '4K':    { width: 3840, height: 2160, label: '4K (3840×2160)' },
  '1080p': { width: 1920, height: 1080, label: '1080p (1920×1080)' },
  '720p':  { width: 1280, height: 720,  label: '720p (1280×720)' },
  '480p':  { width: 854,  height: 480,  label: '480p (854×480)' },
}

const aspectOptions = ['16:9', '9:16', '1:1', '4:3']
const fpsOptions = [24, 25, 30, 60]

const currentRes = computed(() => resolutionPresets[resolution.value] || resolutionPresets['1080p'])
const currentAspect = computed(() => aspectRatio.value)

function close() {
  uiStore.isNewProjectDialogOpen = false
}

function onKeydown(e) {
  if (e.key === 'Escape' && uiStore.isNewProjectDialogOpen) close()
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

const dialogRef = ref(null)
const isOpenRef = computed(() => uiStore.isNewProjectDialogOpen)
useFocusTrap(dialogRef, isOpenRef, { onEscape: close })

async function create() {
  try {
    const res = currentRes.value
    await projectStore.createProject({
      name: projectName.value.trim() || 'Untitled',
      aspectRatio: currentAspect.value,
      resolution: { width: res.width, height: res.height },
      fps: fps.value,
    })
    uiStore.isNewProjectDialogOpen = false
    uiStore.addToast('Project created', 'success', 1800)
  } catch (e) {
    uiStore.addToast('Could not create project: ' + (e?.message || e), 'error')
  }
}

function openExisting() {
  uiStore.isNewProjectDialogOpen = false
  window.dispatchEvent(new CustomEvent('shortcut:openProject'))
}
</script>

<template>
  <div
    v-if="uiStore.isNewProjectDialogOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-bg/70 backdrop-blur-sm"
    @click.self="close"
  >
    <div ref="dialogRef" role="dialog" aria-modal="true" aria-label="New Project" class="w-[480px] bg-panel border border-white/10 rounded-md shadow-2xl">
      <div class="flex items-center justify-between px-4 py-3 border-b border-white/10">
        <h3 class="text-[12px] font-semibold text-text-primary">New Project</h3>
        <button type="button" class="p-1 rounded-[6px] hover:bg-white/[0.06] text-text-secondary transition-colors" aria-label="Close" @click="close">
          <X :size="14" />
        </button>
      </div>

      <div class="px-4 py-4 flex flex-col gap-3">
        <div>
          <label class="text-[11px] text-text-secondary block mb-1 uppercase tracking-wider" for="new-project-name">Project Name</label>
          <input
            id="new-project-name"
            v-model="projectName"
            placeholder="My Awesome Edit"
            class="ins-input font-sans !h-7"
            @keyup.enter="create"
            autofocus
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <div class="text-[11px] text-text-secondary mb-1 uppercase tracking-wider">Aspect Ratio</div>
            <div class="grid grid-cols-4 gap-1">
              <button
                v-for="a in aspectOptions"
                :key="a"
                type="button"
                class="ins-chip text-center"
                :class="aspectRatio === a ? 'is-active' : ''"
                :aria-pressed="aspectRatio === a"
                @click="aspectRatio = a"
              >
                {{ a }}
              </button>
            </div>
          </div>

          <div>
            <div class="text-[11px] text-text-secondary mb-1 uppercase tracking-wider">FPS</div>
            <div class="grid grid-cols-4 gap-1">
              <button
                v-for="f in fpsOptions"
                :key="f"
                type="button"
                class="ins-chip text-center"
                :class="fps === f ? 'is-active' : ''"
                :aria-pressed="fps === f"
                @click="fps = f"
              >
                {{ f }}
              </button>
            </div>
          </div>
        </div>

        <div>
          <div class="text-[11px] text-text-secondary mb-1 uppercase tracking-wider">Resolution</div>
          <div class="grid grid-cols-2 gap-1.5">
            <button
              v-for="(r, key) in resolutionPresets"
              :key="key"
              type="button"
              class="px-2.5 py-1.5 rounded-[6px] border text-left transition-colors"
              :class="resolution === key
                ? 'border-accent/40 bg-accent/10 text-accent'
                : 'border-white/10 text-text-secondary hover:text-text-primary hover:border-white/25'"
              :aria-pressed="resolution === key"
              @click="resolution = key"
            >
              <div class="text-[11px] font-medium">{{ key }}</div>
              <div class="text-[9px] opacity-70">{{ r.width }} × {{ r.height }}</div>
            </button>
          </div>
        </div>
      </div>

      <div class="flex items-center justify-between gap-2 px-4 py-3 border-t border-white/10 bg-bg/30">
        <button type="button" class="ins-chip flex items-center gap-1.5" @click="openExisting">
          <FolderOpen :size="13" /> Open Existing
        </button>
        <div class="flex gap-2">
          <button type="button" class="ins-chip" @click="close">
            Cancel
          </button>
          <button
            type="button"
            class="flex items-center gap-1.5 h-6 px-3 rounded-[6px] bg-accent text-surface-app text-[11px] font-medium hover:bg-accent-hover transition-colors"
            @click="create"
          >
            <Sparkles :size="13" /> Create
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
