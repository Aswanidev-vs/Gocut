<script setup>
// Sticker inspector — edits the selected clip's StickerProps.
//
// Mounting note: this is an isolated, self-contained component. The RightPanel
// agent owns RightPanel.vue and should render `<StickerInspector />` when the
// selected clip has `stickerProps` (or add a dedicated "Sticker" tab). It reads
// everything it needs from the timeline store, so no props are required.
//
// Binding model: each control writes through `timelineStore.updateClip`, which
// performs a shallow `Object.assign` on the clip — so we must spread the
// existing `stickerProps` when mutating a single field (same pattern as
// `setTextProp` in RightPanel.vue). This keeps the existing store action as the
// single source of truth and avoids introducing new store mutations.

import { computed } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { RotateCcw, Move, Maximize, RotateCw, Droplets } from 'lucide-vue-next'

const timelineStore = useTimelineStore()

const clip = computed(() => timelineStore.selectedClips[0] || null)
const stickerProps = computed(() => clip.value?.stickerProps || null)

// Defaults mirror the values used when a sticker clip is created in
// StickerPanel `addSticker` / PreviewPlayer fallback (width/height act as a
// scale factor in the live preview, not literal px).
const DEFAULTS = {
  x: 0,
  y: 0,
  width: 0.2,
  height: 0.2,
  rotation: 0,
  opacity: 1,
  flipH: false,
  flipV: false,
}

function getProp(key) {
  const sp = stickerProps.value
  if (!sp) return DEFAULTS[key]
  return sp[key] !== undefined ? sp[key] : DEFAULTS[key]
}

function setProp(key, value) {
  const c = clip.value
  if (!c || !c.stickerProps) return
  timelineStore.updateClip(c.id, {
    stickerProps: { ...c.stickerProps, [key]: value },
  })
}

// Number helpers (X / Y are px offsets, Width / Height are scale factors).
function setNumber(key, raw) {
  const n = parseFloat(raw)
  setProp(key, isNaN(n) ? DEFAULTS[key] : n)
}

// Opacity is stored 0..1 but shown as a percentage.
const opacityPct = computed(() => Math.round(getProp('opacity') * 100))
function setOpacityPct(raw) {
  const pct = parseFloat(raw)
  const clamped = Math.max(0, Math.min(100, isNaN(pct) ? 100 : pct))
  setProp('opacity', clamped / 100)
}

function toggleFlip(key) {
  setProp(key, !getProp(key))
}

function resetSticker() {
  const c = clip.value
  if (!c || !c.stickerProps) return
  // Merge transform defaults over the existing props so identity fields
  // (svg / name / imagePath) set by addSticker are preserved — the live
  // preview renders from `svg`, so dropping it would hide the sticker.
  timelineStore.updateClip(c.id, {
    stickerProps: { ...c.stickerProps, ...DEFAULTS },
  })
}
</script>

<template>
  <div v-if="stickerProps" class="flex flex-col">
    <!-- Position -->
    <section class="ins-card">
      <div class="ins-card-head">
        <span class="ins-card-title flex items-center gap-1.5"><Move :size="12" class="text-ink-faint" /> Position</span>
        <button class="ins-icon-btn" @click="resetSticker" title="Reset sticker" aria-label="Reset sticker">
          <RotateCcw :size="11" />
        </button>
      </div>
      <div class="ins-grid-2">
        <div class="ins-field">
          <div class="ins-field-head"><span class="ins-label">X (px)</span></div>
          <input
            type="number"
            :value="getProp('x')"
            @input="(e) => setNumber('x', e.target.value)"
            class="ins-input"
            aria-label="Sticker X offset"
          />
        </div>
        <div class="ins-field">
          <div class="ins-field-head"><span class="ins-label">Y (px)</span></div>
          <input
            type="number"
            :value="getProp('y')"
            @input="(e) => setNumber('y', e.target.value)"
            class="ins-input"
            aria-label="Sticker Y offset"
          />
        </div>
      </div>
    </section>

    <!-- Size (scale) -->
    <section class="ins-card">
      <div class="ins-card-head">
        <span class="ins-card-title flex items-center gap-1.5"><Maximize :size="12" class="text-ink-faint" /> Size</span>
        <span class="ins-eyebrow">scale</span>
      </div>
      <div class="ins-grid-2">
        <div class="ins-field">
          <div class="ins-field-head"><span class="ins-label">Width</span></div>
          <input
            type="number" step="0.05" min="0.05"
            :value="getProp('width')"
            @input="(e) => setNumber('width', e.target.value)"
            class="ins-input"
            aria-label="Sticker width"
          />
        </div>
        <div class="ins-field">
          <div class="ins-field-head"><span class="ins-label">Height</span></div>
          <input
            type="number" step="0.05" min="0.05"
            :value="getProp('height')"
            @input="(e) => setNumber('height', e.target.value)"
            class="ins-input"
            aria-label="Sticker height"
          />
        </div>
      </div>
    </section>

    <!-- Rotation -->
    <section class="ins-card">
      <div class="ins-card-head">
        <span class="ins-card-title flex items-center gap-1.5"><RotateCw :size="12" class="text-ink-faint" /> Rotation</span>
        <span class="ins-num text-[10px]">{{ Math.round(getProp('rotation')) }}°</span>
      </div>
      <div class="ins-row">
        <input
          type="range" min="-180" max="180" step="1"
          :value="getProp('rotation')"
          @input="(e) => setProp('rotation', parseFloat(e.target.value))"
          class="ins-range flex-1"
          aria-label="Sticker rotation"
        />
        <input
          type="number"
          :value="getProp('rotation')"
          @input="(e) => setNumber('rotation', e.target.value)"
          class="ins-input w-[64px]"
          aria-label="Sticker rotation value"
        />
      </div>
    </section>

    <!-- Opacity -->
    <section class="ins-card">
      <div class="ins-card-head">
        <span class="ins-card-title flex items-center gap-1.5"><Droplets :size="12" class="text-ink-faint" /> Opacity</span>
        <span class="ins-num text-[10px]">{{ opacityPct }}%</span>
      </div>
      <div class="ins-row">
        <input
          type="range" min="0" max="100" step="1"
          :value="opacityPct"
          @input="(e) => setOpacityPct(e.target.value)"
          class="ins-range flex-1"
          aria-label="Sticker opacity"
        />
        <input
          type="number" min="0" max="100"
          :value="opacityPct"
          @input="(e) => setOpacityPct(e.target.value)"
          class="ins-input w-[64px]"
          aria-label="Sticker opacity percent"
        />
      </div>
    </section>

    <!-- Flip -->
    <section class="ins-card">
      <div class="ins-card-head"><span class="ins-card-title">Flip</span></div>
      <div class="ins-row">
        <button
          class="ins-chip flex-1"
          :class="getProp('flipH') ? 'is-active' : ''"
          :aria-pressed="!!getProp('flipH')"
          @click="toggleFlip('flipH')"
        >
          Flip H
        </button>
        <button
          class="ins-chip flex-1"
          :class="getProp('flipV') ? 'is-active' : ''"
          :aria-pressed="!!getProp('flipV')"
          @click="toggleFlip('flipV')"
        >
          Flip V
        </button>
      </div>
    </section>

    <!-- Reset -->
    <button
      class="ins-chip w-full flex items-center justify-center gap-1.5"
      @click="resetSticker"
    >
      <RotateCcw :size="11" /> Reset sticker
    </button>
  </div>
</template>
