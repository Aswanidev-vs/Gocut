<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { useDesignStore, applyEasingCurve, EASING_TYPES } from '../../stores/designStore'

const props = defineProps({ playheadTime: { type: Number, default: 0 } })
const emit = defineEmits(['seek'])
const designStore = useDesignStore()
const canvasRef = ref(null)
const activeParam = ref(null)
let observer = null

const node = computed(() => designStore.selectedNode)
const tracks = computed(() => Object.entries(node.value?.keyframes || {}).filter(([, k]) => k.length))
watch(() => node.value?.id, () => {
  const ids = tracks.value.map(([id]) => id)
  activeParam.value = ids.includes(activeParam.value) ? activeParam.value : (ids[0] ?? null)
}, { immediate: true })
watch(tracks, (list) => {
  const ids = list.map(([id]) => id)
  if (!ids.includes(activeParam.value)) activeParam.value = ids[0] ?? null
})

function bounds(keys) {
  const minT = Math.max(0, keys[0].time - 0.2)
  const maxT = Math.max(minT + 0.5, keys[keys.length - 1].time + 0.2)
  const vals = keys.map(k => k.value)
  const minV = Math.min(...vals), maxV = Math.max(...vals)
  const pad = (maxV - minV || 1) * 0.1
  return { minT, maxT, minV: minV - pad, maxV: maxV + pad }
}

function draw() {
  const c = canvasRef.value
  if (!c) return
  const ctx = c.getContext('2d')
  const W = c.width, H = c.height
  ctx.fillStyle = '#0C0C0D'
  ctx.fillRect(0, 0, W, H)
  if (!node.value || !activeParam.value || !node.value.keyframes[activeParam.value]?.length) return

  const keys = [...node.value.keyframes[activeParam.value]].sort((a, b) => a.time - b.time)
  if (keys.length < 2) return
  const b = bounds(keys)
  const pad = { l: 40, r: 12, t: 12, b: 20 }
  const pw = W - pad.l - pad.r, ph = H - pad.t - pad.b
  const px = (t) => pad.l + ((t - b.minT) / (b.maxT - b.minT)) * pw
  const py = (v) => pad.t + (1 - (v - b.minV) / (b.maxV - b.minV)) * ph

  ctx.strokeStyle = 'rgba(255,255,255,0.06)'
  ctx.lineWidth = 1
  ctx.fillStyle = '#8A8A86'
  ctx.font = '9px "IBM Plex Mono", monospace'
  for (let i = 0; i <= 4; i++) {
    const y = pad.t + (i / 4) * ph
    ctx.beginPath(); ctx.moveTo(pad.l, y); ctx.lineTo(W - pad.r, y); ctx.stroke()
    ctx.textAlign = 'right'
    ctx.fillText((b.maxV - (i / 4) * (b.maxV - b.minV)).toFixed(1), pad.l - 6, y + 3)
  }
  for (let i = 0; i <= 8; i++) {
    const x = pad.l + (i / 8) * pw
    ctx.beginPath(); ctx.moveTo(x, pad.t); ctx.lineTo(x, H - pad.b); ctx.stroke()
    ctx.textAlign = 'center'
    ctx.fillText((b.minT + (i / 8) * (b.maxT - b.minT)).toFixed(1), x, H - 5)
  }

  if (b.minV <= 0 && b.maxV >= 0) {
    const zeroY = py(0)
    ctx.strokeStyle = 'rgba(255,255,255,0.10)'
    ctx.beginPath(); ctx.moveTo(pad.l, zeroY); ctx.lineTo(W - pad.r, zeroY); ctx.stroke()
  }

  if (props.playheadTime >= b.minT && props.playheadTime <= b.maxT) {
    ctx.strokeStyle = '#F0B429'
    ctx.lineWidth = 1
    ctx.beginPath(); ctx.moveTo(px(props.playheadTime), pad.t); ctx.lineTo(px(props.playheadTime), H - pad.b); ctx.stroke()
  }

  ctx.strokeStyle = '#00D4FF'
  ctx.lineWidth = 1.5
  ctx.beginPath()
  const steps = 120
  for (let i = 0; i <= steps; i++) {
    const t = b.minT + (i / steps) * (b.maxT - b.minT)
    let v = keys[0].value
    if (t >= keys[keys.length - 1].time) v = keys[keys.length - 1].value
    else {
      const j = keys.findIndex((k, idx) => idx < keys.length - 1 && t >= k.time && t <= keys[idx + 1].time)
      if (j >= 0) {
        const a = keys[j], n = keys[j + 1]
        const ratio = a.time === n.time ? 0 : (t - a.time) / (n.time - a.time)
        v = a.value + (n.value - a.value) * applyEasingCurve(ratio, a.easing)
      }
    }
    const x = px(t), y = py(v)
    i ? ctx.lineTo(x, y) : ctx.moveTo(x, y)
  }
  ctx.stroke()

  for (const k of keys) {
    const x = px(k.time), y = py(k.value)
    const active = Math.abs(k.time - props.playheadTime) < 0.02
    ctx.beginPath(); ctx.arc(x, y, active ? 4 : 3, 0, Math.PI * 2)
    ctx.fillStyle = active ? '#00D4FF' : '#0C0C0D'
    ctx.fill()
    ctx.lineWidth = active ? 2 : 1.5
    ctx.strokeStyle = active ? '#0C0C0D' : '#00D4FF'
    ctx.stroke()
  }
}

function resize() {
  const c = canvasRef.value
  const p = c?.parentElement
  if (!c || !p) return
  c.width = p.clientWidth; c.height = p.clientHeight
  draw()
}
function onSeek(e) {
  if (!node.value || !activeParam.value || !node.value.keyframes[activeParam.value]?.length) return
  const c = canvasRef.value
  const rect = c.getBoundingClientRect()
  const keys = [...node.value.keyframes[activeParam.value]].sort((a, b) => a.time - b.time)
  const b = bounds(keys)
  const pct = Math.max(0, Math.min(1, (e.clientX - rect.left - 40) / (c.width - 52)))
  emit('seek', b.minT + pct * (b.maxT - b.minT))
}
function setEasing(e) {
  if (!node.value || !activeParam.value) return
  for (const k of node.value.keyframes[activeParam.value]) {
    designStore.updateKeyframeEasing(node.value.id, activeParam.value, k.id, e.target.value)
  }
}

watch(() => [designStore.selectedNodeId, activeParam.value, designStore.nodes, props.playheadTime], draw, { deep: true })
onMounted(() => {
  resize()
  observer = new ResizeObserver(resize)
  if (canvasRef.value?.parentElement) observer.observe(canvasRef.value.parentElement)
})
onUnmounted(() => observer?.disconnect())
</script>

<template>
  <div class="h-full flex flex-col">
    <div class="h-8 flex-shrink-0 flex items-center gap-2 px-3 border-b border-white/10">
      <span class="ins-card-title">Spline</span>
      <span v-if="node" class="ins-eyebrow uppercase truncate">{{ node.label }}</span>
      <select v-if="tracks.length" v-model="activeParam" aria-label="Animated parameter"
        class="ins-input !w-36 !h-6 font-sans">
        <option v-for="[id] in tracks" :key="id" :value="id">{{ id }}</option>
      </select>
      <div class="flex-1" />
      <select v-if="tracks.length" aria-label="Easing for all keyframes" class="ins-input !w-28 !h-6 font-sans" @change="setEasing">
        <option value="">Easing…</option>
        <option v-for="e in EASING_TYPES" :key="e.id" :value="e.id">{{ e.label }}</option>
      </select>
    </div>
    <div class="flex-1 min-h-0 relative">
      <canvas ref="canvasRef" class="w-full h-full cursor-crosshair" aria-label="Spline editor" @click="onSeek" />
      <div v-if="!tracks.length" class="absolute inset-0 grid place-items-center ins-hint pointer-events-none">
        Select a node with keyframed parameters
      </div>
    </div>
  </div>
</template>
