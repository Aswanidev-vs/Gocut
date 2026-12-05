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

const clip = computed(() => timeline.selectedClips[0])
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
    <div class="h-11 flex-shrink-0 flex items-center gap-3 px-3 bg-surface-panel border-b border-white/10">
      <div class="flex items-baseline gap-2">
        <span class="text-[12px] font-semibold text-ink">Color</span>
        <span class="ins-eyebrow uppercase truncate max-w-52">{{ clipName }}</span>
      </div>
      <span class="ins-kbd">{{ project.project?.resolution?.width }}×{{ project.project?.resolution?.height }}</span>
      <span class="ins-kbd">{{ project.project?.fps || 30 }}fps</span>
      <div class="flex items-center gap-0.5 ml-1">
        <button type="button" class="ins-icon-btn" :disabled="!history.canUndo" title="Undo (Ctrl+Z)" aria-label="Undo" @click="history.undo()"><Undo2 :size="13" /></button>
        <button type="button" class="ins-icon-btn" :disabled="!history.canRedo" title="Redo (Ctrl+Shift+Z)" aria-label="Redo" @click="history.redo()"><Redo2 :size="13" /></button>
      </div>
      <div class="flex-1" />
      <span class="ins-eyebrow">{{ clip ? 'clip selected' : 'no clip selected' }}</span>
    </div>

    <div class="flex-1 flex min-h-0">
      <div class="flex-shrink-0 overflow-hidden bg-surface-panel" :style="{ width: leftWidth + 'px' }">
        <ColorNodeList />
      </div>
      <div class="w-1.5 cursor-col-resize hover:bg-accent/50 transition-colors flex-shrink-0 z-20" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'left')" />

      <div class="flex-1 flex flex-col min-w-0 min-h-0">
        <PreviewPlayer class="flex-1 min-h-0" />
        <div class="px-2 pt-2 pb-1 bg-surface-panel border-t border-white/10">
          <ColorScopes />
        </div>
        <div class="h-1.5 cursor-row-resize hover:bg-accent/50 transition-colors flex-shrink-0 z-20" role="separator" aria-orientation="horizontal" @mousedown="(e) => startDrag(e, 'strip')" />
        <div class="flex-shrink-0 bg-surface-panel" :style="{ height: stripHeight + 'px' }">
          <GradeStrip />
        </div>
      </div>

      <div class="w-1.5 cursor-col-resize hover:bg-accent/50 transition-colors flex-shrink-0 z-20" role="separator" aria-orientation="vertical" @mousedown="(e) => startDrag(e, 'right')" />
      <div class="flex-shrink-0 overflow-hidden bg-surface-panel" :style="{ width: rightWidth + 'px' }">
        <ColorGradePanel />
      </div>
    </div>

    <div class="h-7 flex-shrink-0 flex items-center justify-between px-3 bg-surface-panel border-t border-white/10">
      <span class="ins-eyebrow uppercase">Primary grade</span>
      <span class="ins-eyebrow">Scopes read the live preview frame</span>
      <span class="ins-kbd">Ctrl+S</span>
    </div>
  </div>
</template>
