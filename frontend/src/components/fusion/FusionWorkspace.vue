<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useDesignStore } from '../../stores/designStore'
import { useDesignHistoryStore } from '../../stores/designHistoryStore'
import { useUiStore } from '../../stores/uiStore'
import { RECIPES, applyRecipe } from '../../lib/designRecipes'
import { Play, Pause, RotateCcw, Undo2, Redo2, Magnet, Maximize2, Plus, PanelRight, Activity } from 'lucide-vue-next'
import FusionLibrary from './FusionLibrary.vue'
import FusionViewer from './FusionViewer.vue'
import FusionGraph from './FusionGraph.vue'
import FusionCurves from './FusionCurves.vue'
import FusionInspector from './FusionInspector.vue'
import { useDesignHotkeys } from '../../composables/useDesignHotkeys'

useDesignHotkeys()

const designStore = useDesignStore()
const history = useDesignHistoryStore()
const uiStore = useUiStore()

const rootRef = ref(null)
const libraryWidth = ref(232)
const inspectorWidth = ref(304)
const viewerHeight = ref(336)
const curvesHeight = ref(170)
const showCurves = ref(false)
const showInspector = ref(true)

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
  if (activeDrag === 'library') libraryWidth.value = Math.max(200, Math.min(e.clientX - box.left, 320))
  else if (activeDrag === 'inspector') inspectorWidth.value = Math.max(280, Math.min(box.right - e.clientX, 400))
  else if (activeDrag === 'viewer') viewerHeight.value = Math.max(180, Math.min(e.clientY - box.top - 44, box.height - 332 - (showCurves.value ? curvesHeight.value + 6 : 0)))
  else if (activeDrag === 'curves') curvesHeight.value = Math.max(96, Math.min(box.bottom - e.clientY, 320))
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
  uiStore.addToast(`${recipe.name} added`, 'success', 1500)
}
function newComposition() {
  stopPlayback()
  designStore.clearComposition()
  playheadTime.value = 0
  uiStore.addToast('New composition', 'info', 1200)
}
function blankComposition() {
  const bg = designStore.addNode('background', { x: 80, y: 120, label: 'Backdrop' })
  const text = designStore.addNode('text', { x: 80, y: 260, label: 'Text', params: { text: 'Hello', fontSize: 96 } })
  const over = designStore.addNode('merge', { x: 400, y: 190, label: 'Over' })
  const out = designStore.addNode('output', { x: 680, y: 190, label: 'Output' })
  if (bg && text && over && out) {
    designStore.addConnection(bg.id, 'out', over.id, 'bg')
    designStore.addConnection(text.id, 'out', over.id, 'fg')
    designStore.addConnection(over.id, 'out', out.id, 'in')
  }
  designStore.toggleNodeSelection(text.id)
  playheadTime.value = Math.min(1, duration.value)
}

function onKeydown(e) {
  if (['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target?.tagName)) return
  if (e.ctrlKey || e.metaKey || e.altKey) return
  if (e.key === 'Delete' || e.key === 'Backspace') {
    if (designStore.selectedNodeId) {
      e.preventDefault()
      designStore.removeSelectedNode()
      uiStore.addToast('Removed node', 'info', 1000)
    }
    return
  }
  if (e.key === 'Escape') {
    if (designStore.selectedNodeId || designStore.selectedConnectionId) {
      e.preventDefault()
      designStore.clearSelection()
    }
  }
}

onMounted(() => {
  if (!history.undoStack.length) history.pushSnapshot()
  window.addEventListener('design:togglePlay', togglePlay)
  window.addEventListener('design:stepPlayhead', step)
  window.addEventListener('keydown', onKeydown)
})
onUnmounted(() => {
  stopPlayback()
  stopDrag()
  window.removeEventListener('design:togglePlay', togglePlay)
  window.removeEventListener('design:stepPlayhead', step)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div ref="rootRef" class="h-full flex flex-col bg-surface-well overflow-hidden select-none">
    <div class="ws-header">
      <div class="flex items-center gap-2 min-w-0">
        <span class="text-[12px] font-semibold text-ink">Design</span>
        <span class="ins-eyebrow truncate max-w-[180px]" :title="designStore.composition.name">{{ designStore.composition.name }}</span>
        <span class="ins-kbd">{{ designStore.composition.width }}×{{ designStore.composition.height }}</span>
        <span class="ins-kbd">{{ fps }}fps</span>
      </div>

      <div class="flex items-center gap-1.5">
        <div class="flex items-center gap-0.5">
          <button type="button" class="ins-icon-btn" :disabled="!history.canUndo" title="Undo (Ctrl+Z)" aria-label="Undo" @click="history.undo()"><Undo2 :size="13" /></button>
          <button type="button" class="ins-icon-btn" :disabled="!history.canRedo" title="Redo (Ctrl+Shift+Z)" aria-label="Redo" @click="history.redo()"><Redo2 :size="13" /></button>
        </div>
        <button type="button" class="ins-chip flex items-center gap-1" @click="newComposition"><Plus :size="11" /> New</button>
      </div>

      <div class="flex-1" />

      <div class="flex items-center gap-0.5">
        <button type="button" class="ins-icon-btn" :class="designStore.snapEnabled ? 'is-active' : ''" :aria-pressed="designStore.snapEnabled"
          title="Snap to grid (S)" aria-label="Snap to grid" @click="designStore.snapEnabled = !designStore.snapEnabled"><Magnet :size="13" /></button>
        <button type="button" class="ins-icon-btn" title="Zoom to fit" aria-label="Zoom to fit" @click="designStore.zoomFit()"><Maximize2 :size="13" /></button>
        <button type="button" class="ins-icon-btn" :class="showCurves ? 'is-active' : ''" :aria-pressed="showCurves"
          title="Spline editor" aria-label="Toggle spline editor" @click="showCurves = !showCurves"><Activity :size="13" /></button>
        <button v-if="hasNodes" type="button" class="ins-icon-btn" :class="showInspector ? 'is-active' : ''" :aria-pressed="showInspector"
          title="Toggle inspector" aria-label="Toggle inspector" @click="showInspector = !showInspector"><PanelRight :size="13" /></button>
      </div>

      <div class="flex items-center gap-2">
        <button type="button" class="ins-icon-btn" title="Back to start" aria-label="Back to start" @click="playheadTime = 0; stopPlayback()"><RotateCcw :size="13" /></button>
        <button type="button" class="w-7 h-7 rounded-full bg-accent text-surface-app hover:bg-accent-hover transition-colors flex items-center justify-center"
          :title="isPlaying ? 'Pause (Space)' : 'Play (Space)'" :aria-label="isPlaying ? 'Pause' : 'Play'" @click="togglePlay">
          <Pause v-if="isPlaying" :size="13" /><Play v-else :size="13" />
        </button>
        <span class="font-jetbrains-mono tabular-nums text-[11px] text-signal" aria-live="off">{{ nowCode }}</span>
        <span class="font-jetbrains-mono tabular-nums text-[10px] text-ink-faint">/ {{ endCode }}</span>
        <span class="ins-kbd">f{{ frame }}</span>
      </div>
    </div>

    <div class="flex-1 flex min-h-0">
      <div class="flex-shrink-0 overflow-hidden bg-surface-panel" :style="{ width: libraryWidth + 'px' }">
        <FusionLibrary @recipe="addRecipe" @blank="blankComposition" />
      </div>
      <div class="split-v" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'library')" />

      <div class="flex-1 flex flex-col min-w-0 min-h-0">
        <template v-if="hasNodes">
          <div class="flex-shrink-0 bg-surface-well border-b border-white/10" :style="{ height: viewerHeight + 'px' }">
            <FusionViewer :playhead-time="playheadTime" />
          </div>
          <div class="split-h" role="separator" aria-orientation="horizontal" @mousedown="(e) => startDrag(e, 'viewer')" />
          <div class="flex-1 min-h-0 overflow-hidden">
            <FusionGraph :playhead-time="playheadTime" />
          </div>
          <template v-if="showCurves">
            <div class="split-h" role="separator" aria-orientation="horizontal" @mousedown="(e) => startDrag(e, 'curves')" />
            <div class="flex-shrink-0 bg-surface-panel border-t border-white/10" :style="{ height: curvesHeight + 'px' }">
              <FusionCurves :playhead-time="playheadTime" @seek="(t) => playheadTime = t" />
            </div>
          </template>
        </template>
        <div v-else class="flex-1 grid place-items-center px-6">
          <div class="max-w-[320px] text-center">
            <div class="ins-eyebrow mb-1.5">Empty composition</div>
            <h2 class="ins-title mb-1.5">Wire your first frame.</h2>
            <p class="ins-hint mb-3">Build from a move on the left, or start with a source, an Over and an Output.</p>
            <button type="button" class="ins-chip" @click="blankComposition">Blank composition</button>
          </div>
        </div>
      </div>

      <template v-if="hasNodes && showInspector">
        <div class="split-v" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'inspector')" />
        <div class="flex-shrink-0 overflow-hidden bg-surface-panel" :style="{ width: inspectorWidth + 'px' }">
          <FusionInspector :playhead-time="playheadTime" />
        </div>
      </template>
    </div>

    <div class="ws-footer">
      <span class="ins-eyebrow uppercase flex-shrink-0">Signal flow</span>
      <span class="ins-eyebrow truncate min-w-0">{{ designStore.nodes.length }} nodes · {{ designStore.connections.length }} connections</span>
      <span class="ins-kbd flex-shrink-0">Space</span>
    </div>
  </div>
</template>
