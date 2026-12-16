<script setup>
import { useTimelineStore } from '../../stores/timelineStore'
import { useUiStore } from '../../stores/uiStore'
import { ArrowRightLeft } from 'lucide-vue-next'

const timelineStore = useTimelineStore()
const uiStore = useUiStore()

const transitions = [
  { name: 'None',        type: 'none',        duration: 0,   preview: null },
  { name: 'Fade',        type: 'fade',        duration: 0.5, preview: 'fade' },
  { name: 'Dissolve',    type: 'dissolve',    duration: 0.5, preview: 'dissolve' },
  { name: 'Wipe L',      type: 'wipeleft',    duration: 0.5, preview: 'wipe-l' },
  { name: 'Wipe R',      type: 'wiperight',   duration: 0.5, preview: 'wipe-r' },
  { name: 'Slide L',     type: 'slideleft',   duration: 0.5, preview: 'slide-l' },
  { name: 'Slide R',     type: 'slideright',  duration: 0.5, preview: 'slide-r' },
  { name: 'Zoom In',     type: 'zoomin',      duration: 0.5, preview: 'zoom' },
  { name: 'Flip H',      type: 'hflip',       duration: 0.5, preview: 'flip' },
  { name: 'Circle',      type: 'circleopen',  duration: 0.5, preview: 'circle' },
  { name: 'Pixelize',    type: 'pixelize',    duration: 0.5, preview: 'pixel' },
  { name: 'Blur',        type: 'blur',        duration: 0.5, preview: 'blur' },
  { name: 'Cross Zoom',  type: 'crosszoom',   duration: 0.6, preview: 'cross' },
  { name: 'Soft Wipe',   type: 'softwipe',    duration: 0.6, preview: 'soft' },
  { name: 'Split',       type: 'split',       duration: 0.55, preview: 'split' },
  { name: 'Glow',        type: 'glow',        duration: 0.55, preview: 'glow' },
  { name: 'Wave',        type: 'wave',        duration: 0.6, preview: 'wave' },
  { name: 'Shatter',     type: 'shatter',     duration: 0.65, preview: 'shatter' },
]

function applyTransition(t) {
  if (timelineStore.selectedClips.length === 0) {
    uiStore.addToast('Select a clip first', 'warn')
    return
  }
  const clip = timelineStore.selectedClips[0]
  if (t.type === 'none') {
    timelineStore.updateClip(clip.id, { transition: null })
  } else {
    timelineStore.updateClip(clip.id, {
      transition: { type: t.type, duration: t.duration }
    })
  }
  uiStore.addToast(`Applied ${t.name}`, 'success', 1200)
}

function transitionStyle(t) {
  // Render a small CSS-based preview of the transition
  if (!t.preview) return {}
  const base = 'linear-gradient(135deg, #00D4FF 0%, #00D4FF 50%, #EC4899 50%, #EC4899 100%)'
  const map = {
    'fade':       { background: 'linear-gradient(90deg, #00D4FF, #EC4899)' },
    'dissolve':   { background: 'linear-gradient(90deg, #00D4FF, #EC4899)' },
    'wipe-l':     { background: 'linear-gradient(90deg, #EC4899 0%, #00D4FF 100%)' },
    'wipe-r':     { background: 'linear-gradient(90deg, #00D4FF 0%, #EC4899 100%)' },
    'slide-l':    { background: 'linear-gradient(90deg, #EC4899 0%, #00D4FF 100%)' },
    'slide-r':    { background: 'linear-gradient(90deg, #00D4FF 0%, #EC4899 100%)' },
    'zoom':       { background: 'radial-gradient(circle, #00D4FF, #EC4899)' },
    'flip':       { background: 'linear-gradient(90deg, #00D4FF 0%, #00D4FF 50%, #EC4899 50%, #EC4899 100%)' },
    'circle':     { background: 'radial-gradient(circle at center, #00D4FF 0%, #00D4FF 30%, #EC4899 30%)' },
    'pixel':      { backgroundImage: 'repeating-linear-gradient(45deg, #00D4FF 0 6px, #EC4899 6px 12px)' },
    'blur':       { background: 'linear-gradient(90deg, #00D4FF, #EC4899)', filter: 'blur(2px)' },
    'cross':      { background: 'radial-gradient(circle at 30% 30%, #22D3EE 0%, #8B5CF6 45%, #EC4899 100%)' },
    'soft':       { background: 'linear-gradient(135deg, #0EA5E9 0%, #A78BFA 50%, #F472B6 100%)', opacity: 0.92 },
    'split':      { background: 'linear-gradient(90deg, #111827 0%, #111827 50%, #00D4FF 50%, #00D4FF 100%)' },
    'glow':       { background: 'linear-gradient(135deg, #22D3EE 0%, #14B8A6 35%, #F472B6 100%)', boxShadow: '0 0 18px rgba(56, 189, 248, 0.45)' },
    'wave':       { background: 'repeating-linear-gradient(135deg, #00D4FF 0 8px, #EC4899 8px 16px, #111827 16px 24px)' },
    'shatter':    { background: 'linear-gradient(145deg, #0F172A 0%, #111827 40%, #F472B6 100%)' },
  }
  return map[t.preview] || { background: base }
}
</script>

<template>
  <div class="flex flex-col">
    <div class="flex items-center justify-between gap-2 h-9 px-3 border-b border-white/10 shrink-0">
      <span class="ins-eyebrow">Transitions</span>
      <span class="ins-eyebrow">{{ transitions.length }}</span>
    </div>

    <div class="p-3 flex flex-col gap-2">
      <div class="grid grid-cols-2 gap-2">
        <button
          v-for="(t, i) in transitions"
          :key="i"
          class="rounded-md bg-surface-app border border-white/10 hover:border-white/20 hover:bg-white/[0.03] transition-colors p-1.5"
          @click="applyTransition(t)"
        >
          <div
            class="aspect-video rounded mb-1 flex items-center justify-center"
            :style="transitionStyle(t)"
          >
            <ArrowRightLeft v-if="t.preview" :size="14" class="text-white" />
            <span v-else class="text-[10px] text-ink-faint">—</span>
          </div>
          <div class="text-[10px] text-ink text-center truncate">{{ t.name }}</div>
        </button>
      </div>
    </div>
  </div>
</template>
