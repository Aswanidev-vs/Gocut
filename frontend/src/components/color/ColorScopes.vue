<script setup>
import { ref, watch, computed, onMounted } from 'vue'
import { usePlayerStore } from '../../stores/playerStore'

const playerStore = usePlayerStore()
const waveRef = ref(null)
const vectorRef = ref(null)
const histRef = ref(null)
const hasFrame = computed(() => !!playerStore.previewImage)

function setup(canvas) {
  if (!canvas) return null
  const ctx = canvas.getContext('2d')
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  ctx.fillStyle = '#0C0C0D'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.strokeStyle = 'rgba(255,255,255,0.06)'
  for (let i = 1; i < 4; i++) {
    ctx.beginPath(); ctx.moveTo((i * canvas.width) / 4, 0); ctx.lineTo((i * canvas.width) / 4, canvas.height); ctx.stroke()
    ctx.beginPath(); ctx.moveTo(0, (i * canvas.height) / 4); ctx.lineTo(canvas.width, (i * canvas.height) / 4); ctx.stroke()
  }
  return ctx
}

function analyze() {
  const w = setup(waveRef.value)
  const v = setup(vectorRef.value)
  const h = setup(histRef.value)
  if (!w || !v || !h || !playerStore.previewImage) return

  const img = new Image()
  img.onload = () => {
    const off = document.createElement('canvas')
    off.width = 200; off.height = 112
    const octx = off.getContext('2d')
    octx.drawImage(img, 0, 0, off.width, off.height)
    const data = octx.getImageData(0, 0, off.width, off.height).data

    // Waveform: min/max luminance per column.
    for (let x = 0; x < off.width; x++) {
      let lo = 255, hi = 0
      for (let y = 0; y < off.height; y++) {
        const i = (y * off.width + x) * 4
        const l = 0.2126 * data[i] + 0.7152 * data[i + 1] + 0.0722 * data[i + 2]
        lo = Math.min(lo, l); hi = Math.max(hi, l)
      }
      const px = (x / off.width) * waveRef.value.width
      w.fillStyle = 'rgba(0,212,255,0.55)'
      w.fillRect(px, (1 - hi / 255) * waveRef.value.height, 1.2, Math.max(1, ((hi - lo) / 255) * waveRef.value.height))
    }

    // Vectorscope: Cb/Cr scatter, compact grid.
    const cx = vectorRef.value.width / 2, cy = vectorRef.value.height / 2
    const r = Math.min(cx, cy) * 0.85
    v.strokeStyle = 'rgba(255,255,255,0.12)'
    for (const k of [0.5, 1]) { v.beginPath(); v.arc(cx, cy, r * k, 0, Math.PI * 2); v.stroke() }
    v.fillStyle = 'rgba(240,180,41,0.35)'
    for (let i = 0; i < data.length; i += 16) {
      const R = data[i], G = data[i + 1], B = data[i + 2]
      const cb = -0.169 * R - 0.331 * G + 0.5 * B
      const cr = 0.5 * R - 0.419 * G - 0.081 * B
      v.fillRect(cx + (cb / 128) * r, cy - (cr / 128) * r, 1, 1)
    }

    // Histogram: R/G/B channels in their own ink, luma in white.
    const bins = [new Array(256).fill(0), new Array(256).fill(0), new Array(256).fill(0), new Array(256).fill(0)]
    for (let i = 0; i < data.length; i += 4) {
      bins[0][data[i]]++; bins[1][data[i + 1]]++; bins[2][data[i + 2]]++
      bins[3][Math.round(0.2126 * data[i] + 0.7152 * data[i + 1] + 0.0722 * data[i + 2])]++
    }
    const peak = Math.max(...bins.flat()) || 1
    const colors = ['rgb(229,72,77)', 'rgb(76,175,122)', 'rgb(59,130,246)', 'rgba(230,230,227,0.55)']
    bins.forEach((bin, ci) => {
      h.strokeStyle = colors[ci]
      h.lineWidth = 1
      h.beginPath()
      for (let i = 0; i < 256; i++) {
        const x = (i / 255) * histRef.value.width
        const y = histRef.value.height - (bin[i] / peak) * histRef.value.height * 0.95
        i ? h.lineTo(x, y) : h.moveTo(x, y)
      }
      h.stroke()
    })
  }
  img.src = `data:image/jpeg;base64,${playerStore.previewImage}`
}

watch(() => playerStore.previewImage, analyze)
onMounted(analyze)
</script>

<template>
  <div class="h-full grid grid-cols-3 gap-2 min-w-0">
    <div class="min-w-0 min-h-0 flex flex-col rounded-md border border-white/10 bg-surface-well overflow-hidden p-2">
      <div class="flex items-center justify-between gap-2 pb-1.5 border-b border-white/10">
        <span class="text-[9px] font-jetbrains-mono uppercase tracking-[0.1em] text-ink-faint truncate">Waveform</span>
        <span class="w-1.5 h-1.5 rounded-full flex-shrink-0" :class="hasFrame ? 'bg-success' : 'bg-ink-faint'" />
      </div>
      <div class="relative flex-1 min-h-0 mt-1.5">
        <canvas ref="waveRef" width="280" height="120" class="w-full h-full block" aria-label="Waveform scope" />
        <div v-if="!hasFrame" class="absolute inset-0 grid place-items-center px-2 text-center text-[10px] text-ink-faint bg-surface-well/85">No preview frame</div>
      </div>
    </div>
    <div class="min-w-0 min-h-0 flex flex-col rounded-md border border-white/10 bg-surface-well overflow-hidden p-2">
      <div class="flex items-center justify-between gap-2 pb-1.5 border-b border-white/10">
        <span class="text-[9px] font-jetbrains-mono uppercase tracking-[0.1em] text-ink-faint truncate">Vectorscope</span>
        <span class="w-1.5 h-1.5 rounded-full flex-shrink-0" :class="hasFrame ? 'bg-success' : 'bg-ink-faint'" />
      </div>
      <div class="relative flex-1 min-h-0 mt-1.5 grid place-items-center">
        <canvas ref="vectorRef" width="280" height="120" class="block h-full w-auto max-w-full" aria-label="Vectorscope" />
        <div v-if="!hasFrame" class="absolute inset-0 grid place-items-center px-2 text-center text-[10px] text-ink-faint bg-surface-well/85">No preview frame</div>
      </div>
    </div>
    <div class="min-w-0 min-h-0 flex flex-col rounded-md border border-white/10 bg-surface-well overflow-hidden p-2">
      <div class="flex items-center justify-between gap-2 pb-1.5 border-b border-white/10">
        <span class="text-[9px] font-jetbrains-mono uppercase tracking-[0.1em] text-ink-faint truncate">Histogram</span>
        <span class="w-1.5 h-1.5 rounded-full flex-shrink-0" :class="hasFrame ? 'bg-success' : 'bg-ink-faint'" />
      </div>
      <div class="relative flex-1 min-h-0 mt-1.5">
        <canvas ref="histRef" width="280" height="120" class="w-full h-full block" aria-label="Histogram scope" />
        <div v-if="!hasFrame" class="absolute inset-0 grid place-items-center px-2 text-center text-[10px] text-ink-faint bg-surface-well/85">No preview frame</div>
      </div>
    </div>
  </div>
</template>
