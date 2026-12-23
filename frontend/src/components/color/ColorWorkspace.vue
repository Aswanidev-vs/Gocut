<script setup>
import { computed, ref } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { useHistoryStore } from '../../stores/historyStore'
import { Undo2, Redo2 } from 'lucide-vue-next'
import PreviewPlayer from '../preview/PreviewPlayer.vue'
import ColorScopes from './ColorScopes.vue'
import ColorNodeList from './ColorNodeList.vue'
import ColorGradePanel from './ColorGradePanel.vue'
import GradeStrip from './GradeStrip.vue'

const timeline = useTimelineStore()
const project = useProjectStore()
const history = useHistoryStore()
const rootRef = ref(null)
const leftWidth = ref(224)
const rightWidth = ref(320)
const stripHeight = ref(132)

const clip = computed(() => timeline.selectedVisualClip)
const asset = computed(() => clip.value ? project.getAsset(clip.value.assetId) : null)
const clipName = computed(() => asset.value?.path?.split(/[\\/]/).pop() || clip.value?.textProps?.text || 'No clip selected')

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
  if (activeDrag === 'left') leftWidth.value = Math.max(168, Math.min(e.clientX - box.left, 360))
  else if (activeDrag === 'right') rightWidth.value = Math.max(260, Math.min(box.right - e.clientX, 460))
  else if (activeDrag === 'strip') stripHeight.value = Math.max(88, Math.min(box.bottom - e.clientY, 260))
}
function stopDrag() {
  activeDrag = null
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
}
</script>

<template>
  <div ref="rootRef" class="h-full flex flex-col bg-surface-well overflow-hidden select-none">
    <header class="ws-header">
      <div class="flex items-baseline gap-2 min-w-0">
        <span class="ins-title flex-shrink-0">Color</span>
        <span class="ins-eyebrow truncate">{{ clipName }}</span>
      </div>
      <div class="flex items-center gap-1 flex-shrink-0">
        <span class="ins-kbd">{{ project.project?.resolution?.width }}×{{ project.project?.resolution?.height }}</span>
        <span class="ins-kbd">{{ project.project?.fps || 30 }}fps</span>
      </div>
      <div class="flex items-center gap-0.5 flex-shrink-0">
        <button type="button" class="ins-icon-btn" :disabled="!history.canUndo" title="Undo (Ctrl+Z)" aria-label="Undo" @click="history.undo()"><Undo2 :size="13" /></button>
        <button type="button" class="ins-icon-btn" :disabled="!history.canRedo" title="Redo (Ctrl+Shift+Z)" aria-label="Redo" @click="history.redo()"><Redo2 :size="13" /></button>
      </div>
      <span class="ins-eyebrow ml-auto min-w-0 truncate text-right">{{ clip ? 'clip selected' : 'no clip selected' }}</span>
    </header>

    <div class="flex-1 flex min-h-0">
      <aside class="flex-shrink-0 overflow-hidden bg-surface-panel border-r border-white/10" :style="{ width: leftWidth + 'px' }">
        <ColorNodeList />
      </aside>
      <div class="split-v" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'left')" />

      <main class="flex-1 flex flex-col min-w-0 min-h-0">
        <div class="flex-1 flex flex-col min-h-[280px] min-w-0">
          <PreviewPlayer class="flex-1 min-h-0" />
        </div>
        <div class="h-[148px] flex-shrink-0 px-3 py-2 bg-surface-panel border-t border-white/10">
          <ColorScopes />
        </div>
        <div class="split-h" role="separator" aria-orientation="horizontal" @mousedown="(e) => startDrag(e, 'strip')" />
        <div class="flex-shrink-0 bg-surface-panel" :style="{ height: stripHeight + 'px' }">
          <GradeStrip />
        </div>
      </main>

      <div class="split-v" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'right')" />
      <aside class="flex-shrink-0 overflow-hidden bg-surface-panel border-l border-white/10" :style="{ width: rightWidth + 'px' }">
        <ColorGradePanel />
      </aside>
    </div>

    <footer class="ws-footer">
      <span class="ins-eyebrow flex-shrink-0">Primary grade</span>
      <span class="ins-eyebrow flex-1 min-w-0 text-center truncate">Scopes sample the preview frame</span>
      <span class="ins-kbd flex-shrink-0">Ctrl+S</span>
    </footer>
  </div>
</template>
