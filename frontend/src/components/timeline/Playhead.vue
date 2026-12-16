<script setup>
import { computed, ref } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'

const props = defineProps({
  duration: { type: Number, default: 60 },
})

const timelineStore = useTimelineStore()

const leftPx = computed(() => timelineStore.currentTime * timelineStore.zoom)

let dragging = false

function onMouseDown(e) {
  e.preventDefault()
  dragging = true
  seekFromEvent(e)
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onUp)
}

function onMove(e) {
  if (dragging) seekFromEvent(e)
}

function onUp() {
  dragging = false
  document.removeEventListener('mousemove', onMove)
  document.removeEventListener('mouseup', onUp)
}

function seekFromEvent(e) {
  const target = e.currentTarget?.parentElement || e.target
  // We measure relative to the timeline content area
  const container = document.querySelector('.timeline-content')
  const rect = container?.getBoundingClientRect()
  if (!rect) return
  const scrollLeft = container?.scrollLeft ?? 0
  const x = e.clientX - rect.left + scrollLeft
  const t = Math.max(0, x / timelineStore.zoom)
  timelineStore.setCurrentTime(t)
}
</script>

<template>
  <div
    class="absolute top-0 bottom-0 z-30 pointer-events-none"
    :style="{ left: leftPx + 'px', width: '1px' }"
  >
    <!-- Small diamond head, no glow: amber, crisp at 1x -->
    <div class="absolute -top-[3px] -left-[3.5px] h-2 w-2 bg-signal" style="transform: rotate(45deg);" />
    <div class="absolute top-0 bottom-0 left-0 w-px bg-signal" />
    <!-- Wider hit area for click-to-seek at the top -->
    <div
      class="absolute -top-1 -left-3 w-7 h-7 cursor-ew-resize pointer-events-auto"
      @mousedown="onMouseDown"
    />
  </div>
</template>
