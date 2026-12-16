<script setup>
import { useTimelineStore } from '../../stores/timelineStore'
import { useUiStore } from '../../stores/uiStore'
import {
  Plus,
  ZoomIn,
  ZoomOut,
  Maximize,
  Link,
  Scissors,
  Trash2,
} from 'lucide-vue-next'

const timelineStore = useTimelineStore()
const uiStore = useUiStore()
</script>

<template>
  <div class="h-9 bg-surface-panel border-b border-white/10 flex items-center gap-2 px-2">
    <div class="flex items-center gap-1 flex-shrink-0">
      <button class="ins-chip flex items-center gap-1" @click="timelineStore.initializeDefaultTracks()" title="Add Track">
        <Plus :size="12" />
        Track
      </button>
    </div>

    <div class="h-4 w-px flex-shrink-0 bg-white/10" />

    <div class="flex items-center gap-1 flex-shrink-0">
      <button class="ins-icon-btn" @click="timelineStore.setZoom(timelineStore.zoom - 10)" title="Zoom Out">
        <ZoomOut :size="13" />
      </button>
      <span class="w-12 text-center text-[10px] text-ink-faint font-jetbrains-mono tabular-nums">
        {{ timelineStore.zoom }}
      </span>
      <button class="ins-icon-btn" @click="timelineStore.setZoom(timelineStore.zoom + 10)" title="Zoom In">
        <ZoomIn :size="13" />
      </button>
      <button class="ins-icon-btn" @click="timelineStore.setZoom(50)" title="Zoom to Fit">
        <Maximize :size="13" />
      </button>
    </div>

    <div class="h-4 w-px flex-shrink-0 bg-white/10" />

    <div class="flex items-center gap-1 flex-shrink-0">
      <button
        class="ins-icon-btn"
        :class="timelineStore.snapEnabled ? 'is-active' : ''"
        :aria-pressed="timelineStore.snapEnabled"
        @click="timelineStore.snapEnabled = !timelineStore.snapEnabled"
        title="Snap (S)"
      >
        <Link :size="13" />
      </button>
      <button class="ins-icon-btn" title="Razor Tool">
        <Scissors :size="13" />
      </button>
      <button class="ins-icon-btn" title="Ripple Delete">
        <Trash2 :size="13" />
      </button>
    </div>
  </div>
</template>
