<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useDesignStore } from '../../stores/designStore'
import { useDesignHistoryStore } from '../../stores/designHistoryStore'
import { useUiStore } from '../../stores/uiStore'
import { RECIPES, applyRecipe } from '../../lib/designRecipes'
import { Play, Pause, RotateCcw, Grid2X2, PanelRight, Plus, Frame, Undo2, Redo2 } from 'lucide-vue-next'
import StudioLibrary from './StudioLibrary.vue'
import StudioStage from './StudioStage.vue'
import StudioInspector from './StudioInspector.vue'
import StudioMotionStrip from './StudioMotionStrip.vue'
import StudioOnboarding from './StudioOnboarding.vue'
import { useDesignHotkeys } from '../../composables/useDesignHotkeys'

useDesignHotkeys()

const designStore = useDesignStore()
const history = useDesignHistoryStore()
const uiStore = useUiStore()

const rootRef = ref(null)
const libraryWidth = ref(236)
const inspectorWidth = ref(300)
const stripHeight = ref(164)
const showInspector = ref(true)
const safeFrames = ref(false)
const libraryRef = ref(null)

const isPlaying = ref(false)
const playheadTime = ref(0)
let rafId = null
let lastTs = 0

const fps = computed(() => designStore.composition.fps || 30)
const duration = computed(() => designStore.composition.duration || 5)
const hasNodes = computed(() => designStore.nodes.length > 0)
const frame = computed(() => Math.round(playheadTime.value * fps.value))

function timecode(seconds) {
  const f = Math.max(0, Math.round(seconds * fps.value))
  const total = Math.floor(f / fps.value)
  const mm = String(Math.floor(total / 60)).padStart(2, '0')
  const ss = String(total % 60).padStart(2, '0')
  const ff = String(f % fps.value).padStart(2, '0')
  return `${mm}:${ss}:${ff}`
}
const nowCode = computed(() => timecode(playheadTime.value))
const endCode = computed(() => timecode(duration.value))

function stopPlayback() {
  isPlaying.value = false
  lastTs = 0
  if (rafId) cancelAnimationFrame(rafId)
  rafId = null
}

function tick(ts) {
  if (!isPlaying.value) return
  if (!lastTs) lastTs = ts
  playheadTime.value = Math.min(duration.value, playheadTime.value + Math.min(0.25, (ts - lastTs) / 1000))
  lastTs = ts
  if (playheadTime.value >= duration.value) return stopPlayback()
  rafId = requestAnimationFrame(tick)
}

function togglePlay() {
  if (isPlaying.value) return stopPlayback()
  if (playheadTime.value >= duration.value) playheadTime.value = 0
  isPlaying.value = true
  lastTs = 0
  rafId = requestAnimationFrame(tick)
}

function step(e) {
  stopPlayback()
  playheadTime.value = Math.max(0, Math.min(duration.value, playheadTime.value + (e.detail || 1) / fps.value))
}

let activeDrag = null
function startDrag(e, panel) {
  activeDrag = panel
  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', stopDrag)
  e.preventDefault()
}
function onDrag(e) {
  if (!activeDrag || !rootRef.value) return
  const box = rootRef.value.getBoundingClientRect()
  if (activeDrag === 'library') libraryWidth.value = Math.max(180, Math.min(e.clientX - box.left, 400))
  else if (activeDrag === 'inspector') inspectorWidth.value = Math.max(240, Math.min(box.right - e.clientX, 460))
  else if (activeDrag === 'strip') stripHeight.value = Math.max(96, Math.min(box.bottom - e.clientY, 320))
}
function stopDrag() {
  activeDrag = null
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
}

function addRecipe(id) {
  const recipe = RECIPES.find(r => r.id === id)
  if (!recipe) return
  applyRecipe(designStore, recipe)
  playheadTime.value = Math.min(1, duration.value)
  uiStore.addToast(`${recipe.name} added`, 'success', 1600)
}

function newComposition() {
  stopPlayback()
  designStore.clearComposition()
  playheadTime.value = 0
  uiStore.addToast('New composition', 'info', 1200)
}

function blankComposition() {
  const bg = designStore.addNode('background', { x: 80, y: 110, label: 'Backdrop' })
  const text = designStore.addNode('text', { x: 80, y: 230, label: 'Text', params: { text: 'Hello', fontSize: 96 } })
  const over = designStore.addNode('merge', { x: 400, y: 170, label: 'Over' })
  const out = designStore.addNode('output', { x: 660, y: 170, label: 'Output' })
  if (bg && text && over && out) {
    designStore.addConnection(bg.id, 'out', over.id, 'bg')
    designStore.addConnection(text.id, 'out', over.id, 'fg')
    designStore.addConnection(over.id, 'out', out.id, 'in')
  }
  designStore.toggleNodeSelection(text.id)
  playheadTime.value = Math.min(1, duration.value)
}

function openSearch() { libraryRef.value?.focusSearch?.() }

onMounted(() => {
  if (!history.undoStack.length) history.pushSnapshot()
  window.addEventListener('design:togglePlay', togglePlay)
  window.addEventListener('design:stepPlayhead', step)
  window.addEventListener('design:openSearch', openSearch)
})

onUnmounted(() => {
  stopPlayback()
  stopDrag()
  window.removeEventListener('design:togglePlay', togglePlay)
  window.removeEventListener('design:stepPlayhead', step)
  window.removeEventListener('design:openSearch', openSearch)
})
</script>

<template>
  <div ref="rootRef" class="h-full flex flex-col bg-surface-well overflow-hidden select-none">
    <!-- Composition header: identity, badges, transport, tools -->
    <div class="h-11 flex-shrink-0 flex items-center gap-3 px-3 bg-surface-panel border-b border-white/10">
      <div class="flex items-baseline gap-2">
        <span class="text-[12px] font-semibold text-ink">Design</span>
        <span class="ins-eyebrow">{{ designStore.composition.name }}</span>
      </div>
      <div class="flex items-center gap-1.5">
        <span class="ins-kbd">{{ designStore.composition.width }}×{{ designStore.composition.height }}</span>
        <span class="ins-kbd">{{ fps }}fps</span>
      </div>

      <div class="flex-1" />

      <div class="flex items-center gap-1" role="group" aria-label="Studio tools">
        <button type="button" class="ins-icon-btn" :disabled="!history.canUndo" title="Undo (Ctrl+Z)" aria-label="Undo" @click="history.undo()">
          <Undo2 :size="13" />
        </button>
        <button type="button" class="ins-icon-btn" :disabled="!history.canRedo" title="Redo (Ctrl+Shift+Z)" aria-label="Redo" @click="history.redo()">
          <Redo2 :size="13" />
        </button>
        <span class="w-px h-4 bg-white/10 mx-0.5" />
        <button type="button" class="ins-icon-btn" :class="safeFrames ? 'is-active' : ''" :aria-pressed="safeFrames"
          title="Safe frame guides" aria-label="Toggle safe frame guides" @click="safeFrames = !safeFrames">
          <Grid2X2 :size="13" />
        </button>
        <button type="button" class="ins-chip flex items-center gap-1" @click="newComposition">
          <Plus :size="11" /> New
        </button>
        <button v-if="hasNodes" type="button" class="ins-icon-btn" :class="showInspector ? 'is-active' : ''"
          :aria-pressed="showInspector" title="Toggle inspector" aria-label="Toggle inspector" @click="showInspector = !showInspector">
          <PanelRight :size="13" />
        </button>
      </div>

      <span class="w-px h-5 bg-white/10" />

      <div class="flex items-center gap-2" role="group" aria-label="Playback">
        <button type="button" class="ins-icon-btn" @click="playheadTime = 0; stopPlayback()" title="Back to start" aria-label="Back to start">
          <RotateCcw :size="12" />
        </button>
        <button type="button" class="w-7 h-7 rounded-full bg-accent text-surface-app hover:bg-accent-hover transition-colors flex items-center justify-center"
          :title="isPlaying ? 'Pause (Space)' : 'Play (Space)'" :aria-label="isPlaying ? 'Pause' : 'Play'" @click="togglePlay">
          <Pause v-if="isPlaying" :size="13" />
          <Play v-else :size="13" />
        </button>
        <span class="font-jetbrains-mono tabular-nums text-[11px] text-signal" aria-live="off">{{ nowCode }}</span>
        <span class="font-jetbrains-mono tabular-nums text-[10px] text-ink-faint">/ {{ endCode }}</span>
        <span class="ins-kbd">f{{ frame }}</span>
      </div>
    </div>

    <div class="flex-1 flex min-h-0">
      <div class="flex-shrink-0 overflow-hidden bg-surface-panel" :style="{ width: libraryWidth + 'px' }">
        <StudioLibrary ref="libraryRef" @recipe="addRecipe" @blank="blankComposition" />
      </div>
      <div class="w-1.5 cursor-col-resize hover:bg-accent/50 transition-colors flex-shrink-0 z-20" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'library')" />

      <div class="flex-1 flex flex-col min-w-0 min-h-0">
        <StudioOnboarding v-if="!hasNodes" @recipe="addRecipe" @blank="blankComposition" />
        <template v-else>
          <div class="flex-1 min-h-0 overflow-hidden flex items-center justify-center p-3">
            <StudioStage :playhead-time="playheadTime" :safe-frames="safeFrames" />
          </div>
          <div class="h-1.5 cursor-row-resize hover:bg-accent/50 transition-colors flex-shrink-0 z-20" role="separator" aria-orientation="horizontal" @mousedown="(e) => startDrag(e, 'strip')" />
          <div class="flex-shrink-0 bg-surface-panel border-t border-white/10" :style="{ height: stripHeight + 'px' }">
            <StudioMotionStrip :playhead-time="playheadTime" @seek="(t) => playheadTime = t" />
          </div>
        </template>
      </div>

      <template v-if="hasNodes && showInspector">
        <div class="w-1.5 cursor-col-resize hover:bg-accent/50 transition-colors flex-shrink-0 z-20" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'inspector')" />
        <div class="flex-shrink-0 overflow-hidden bg-surface-panel" :style="{ width: inspectorWidth + 'px' }">
          <StudioInspector :playhead-time="playheadTime" />
        </div>
      </template>
    </div>

    <div class="h-7 flex-shrink-0 flex items-center justify-between px-3 bg-surface-panel border-t border-white/10">
      <div class="flex items-center gap-1.5 text-[10px] text-ink-faint">
        <Frame :size="11" /> Composition
      </div>
      <span class="ins-eyebrow">{{ designStore.nodes.length }} layers · {{ designStore.connections.length }} links</span>
      <span class="ins-kbd">Space</span>
    </div>
  </div>
</template>
