<script setup>
import { computed } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { useUiStore } from '../../stores/uiStore'
import { RotateCcw, SlidersHorizontal } from 'lucide-vue-next'
import ColorInspector from '../inspector/ColorInspector.vue'

const timeline = useTimelineStore()
const ui = useUiStore()
const clip = computed(() => timeline.selectedVisualClip)
const color = computed(() => clip.value?.color || {})

const primaries = [
  ['brightness', -100, 100], ['contrast', -100, 100], ['saturation', -100, 100], ['hue', -180, 180],
  ['temp', -100, 100], ['tint', -100, 100], ['highlights', -100, 100], ['shadows', -100, 100],
  ['sharpness', 0, 100], ['vignette', 0, 100], ['grain', 0, 100], ['blur', 0, 20],
]
const presets = [
  { name: 'Natural', values: { contrast: 5 } },
  { name: 'Cinema', values: { contrast: 15, saturation: -10 } },
  { name: 'Warm', values: { brightness: 5, saturation: 10, temp: 10 } },
  { name: 'Cool', values: { contrast: 5, saturation: -5, temp: -10 } },
  { name: 'Vintage', values: { saturation: -25, temp: 15 } },
  { name: 'B&W', values: { saturation: -100 } },
  { name: 'Vivid', values: { contrast: 20, saturation: 30 } },
  { name: 'Fade', values: { brightness: 15, contrast: -20, saturation: -30 } },
]

function set(key, value) {
  if (!clip.value) return
  timeline.updateClipColor(clip.value.id, { [key]: value })
  // PreviewPlayer's deep clips watcher re-renders the still (coalesced).
  // Do not invalidatePreview() here — that nulls the frame and blanks the
  // preview until the next fetch lands.
}
function reset() {
  if (!clip.value) return
  timeline.updateClipColor(clip.value.id, {
    brightness: 0, contrast: 0, saturation: 0, hue: 0, temp: 0, tint: 0,
    highlights: 0, shadows: 0, sharpness: 0, vignette: 0, grain: 0, blur: 0,
    liftR: 0, liftG: 0, liftB: 0, gammaR: 0, gammaG: 0, gammaB: 0, gainR: 0, gainG: 0, gainB: 0,
  })
}
function apply(p) {
  setBulk(p.values)
  ui.addToast(`${p.name} applied`, 'success', 1200)
}
function setBulk(values) {
  if (!clip.value) return
  timeline.updateClipColor(clip.value.id, values)
}
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="h-9 flex-shrink-0 flex items-center justify-between gap-2 px-3 border-b border-white/10">
      <span class="ins-card-title flex items-center gap-1.5 min-w-0"><SlidersHorizontal :size="12" class="text-ink-faint flex-shrink-0" /> <span class="truncate">Grade controls</span></span>
      <button type="button" class="ins-icon-btn" title="Reset grade" aria-label="Reset grade" :disabled="!clip" @click="reset"><RotateCcw :size="12" /></button>
    </div>
    <div v-if="!clip" class="flex-1 grid place-items-center px-6">
      <span class="ins-sub text-center">Select a clip on the timeline to grade it.</span>
    </div>
    <div v-else class="flex-1 overflow-y-auto ins-scroll">
      <section id="grade-wheels" class="ins-card">
        <div class="ins-card-head"><span class="ins-card-title">Color wheels</span><span class="ins-eyebrow">lift · gamma · gain</span></div>
        <div class="flex flex-col gap-3">
          <div v-for="wheel in ['lift', 'gamma', 'gain']" :key="wheel" class="min-w-0">
            <div class="ins-eyebrow mb-1.5">{{ wheel }}</div>
            <div class="ins-grid-3">
              <div v-for="(ch, i) in ['R', 'G', 'B']" :key="ch" class="ins-field">
                <div class="ins-field-head">
                  <span class="ins-label" :class="i === 0 ? 'text-danger' : i === 1 ? 'text-success' : 'text-blue-400'">{{ ch }}</span>
                  <span class="ins-num text-[10px]">{{ color[wheel + ch] ?? 0 }}</span>
                </div>
                <input type="range" min="-100" max="100" class="ins-range" :class="['is-r', 'is-g', 'is-b'][i]"
                  :aria-label="`${wheel} ${ch}`" :value="color[wheel + ch] ?? 0" @input="set(wheel + ch, Number($event.target.value))" />
              </div>
            </div>
          </div>
        </div>
      </section>

      <section id="grade-primaries" class="ins-card">
        <div class="ins-card-head"><span class="ins-card-title">Primaries</span><span class="ins-eyebrow">{{ primaries.length }} controls</span></div>
        <div class="flex flex-col gap-2">
          <div v-for="[key, min, max] in primaries" :key="key" class="ins-field">
            <div class="ins-field-head"><span class="ins-label capitalize">{{ key }}</span><span class="ins-num text-[10px]">{{ color[key] ?? 0 }}</span></div>
            <input type="range" class="ins-range" :min="min" :max="max" :aria-label="key" :value="color[key] ?? 0" @input="set(key, Number($event.target.value))" />
          </div>
        </div>
      </section>

      <section id="grade-looks" class="ins-card">
        <div class="ins-card-head"><span class="ins-card-title">Looks</span><span class="ins-eyebrow">{{ presets.length }} presets</span></div>
        <div class="grid grid-cols-4 gap-2">
          <button v-for="p in presets" :key="p.name" type="button" class="ins-preset grid place-items-center px-1" @click="apply(p)">
            <span class="truncate max-w-full">{{ p.name }}</span>
          </button>
        </div>
      </section>

      <ColorInspector />
    </div>
  </div>
</template>
