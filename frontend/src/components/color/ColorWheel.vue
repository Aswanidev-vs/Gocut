<template>
  <div class="flex flex-col items-center gap-1.5">
    <span class="ins-eyebrow">{{ label }}</span>
    <div class="rounded-[6px] overflow-hidden border border-white/10 bg-surface-well" style="width:128px;height:128px">
      <canvas
        ref="canvasRef"
        width="256"
        height="256"
        class="block w-full h-full cursor-grab active:cursor-grabbing touch-none transition-colors duration-[120ms]"
        tabindex="0"
        role="slider"
        :aria-label="label"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointercancel="onPointerUp"
        @keydown="onKeyDown"
      />
    </div>
    <div class="font-jetbrains-mono text-[9px] tabular-nums text-text-primary" style="height:24px;line-height:24px">
      <span class="text-danger">R</span>{{ rVal }}<span class="opacity-40 mx-1">/</span><span class="text-success">G</span>{{ gVal }}<span class="opacity-40 mx-1">/</span><span class="text-blue-400">B</span>{{ bVal }}
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'

const props = defineProps({
  label: { type: String, default: '' },
  value: { type: Object, default: () => ({ r: 0, g: 0, b: 0 }) },
})
const emit = defineEmits(['update'])

const SIZE = 128
const SCALE = 2
const CANVAS = SIZE * SCALE
const RMAX = 120 // canvas px radius of the wheel

const canvasRef = ref(null)
const dragging = ref(false)
const dx = ref(0)
const dy = ref(0)
const baseImage = ref(null)
const lastInteractionEnd = ref(0)

const rVal = computed(() => props.value?.r ?? 0)
const gVal = computed(() => props.value?.g ?? 0)
const bVal = computed(() => props.value?.b ?? 0)

const SQRT3 = Math.sqrt(3)

function fromValue(v) {
  const r = v?.r ?? 0
  const g = v?.g ?? 0
  const b = v?.b ?? 0
  const X = r - 0.5 * g - 0.5 * b
  const Y = (SQRT3 / 2) * (g - b)
  let nx = X / 150
  let ny = Y / 150
  const mag = Math.hypot(nx, ny)
  if (mag > 1) { nx /= mag; ny /= mag }
  return { x: nx, y: ny }
}

function toOffsets(x, y) {
  const rho = Math.min(1, Math.hypot(x, y))
  const theta = Math.atan2(y, x)
  return {
    r: Math.round(100 * rho * Math.cos(theta)),
    g: Math.round(100 * rho * Math.cos(theta - (2 * Math.PI) / 3)),
    b: Math.round(100 * rho * Math.cos(theta - (4 * Math.PI) / 3)),
  }
}

watch(() => props.value, (v) => {
  if (dragging.value) return
  if (Date.now() - lastInteractionEnd.value < 80) return
  const p = fromValue(v)
  dx.value = p.x
  dy.value = p.y
}, { deep: true, immediate: true })

function clampUnit(x, y) {
  const mag = Math.hypot(x, y)
  if (mag > 1) return { x: x / mag, y: y / mag }
  return { x, y }
}

function updateFromPointer(e) {
  const canvas = canvasRef.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  const cx = rect.width / 2
  const cy = rect.height / 2
  const rCss = RMAX / SCALE
  let nx = (e.clientX - rect.left - cx) / rCss
  let ny = -(e.clientY - rect.top - cy) / rCss
  const c = clampUnit(nx, ny)
  dx.value = c.x
  dy.value = c.y
  emit('update', toOffsets(dx.value, dy.value))
}

function onPointerDown(e) {
  dragging.value = true
  try { canvasRef.value?.setPointerCapture?.(e.pointerId) } catch (err) {}
  updateFromPointer(e)
  draw()
}

function onPointerMove(e) {
  if (!dragging.value) return
  updateFromPointer(e)
  draw()
}

function onPointerUp(e) {
  if (!dragging.value) return
  dragging.value = false
  lastInteractionEnd.value = Date.now()
  try { canvasRef.value?.releasePointerCapture?.(e.pointerId) } catch (err) {}
  draw()
}

function onKeyDown(e) {
  const rCss = RMAX / SCALE
  const step = (e.shiftKey ? 8 : 2) / rCss
  let handled = true
  switch (e.key) {
    case 'ArrowLeft': dx.value -= step; break
    case 'ArrowRight': dx.value += step; break
    case 'ArrowUp': dy.value += step; break
    case 'ArrowDown': dy.value -= step; break
    case 'Home': dx.value = 0; dy.value = 0; break
    default: handled = false
  }
  if (!handled) return
  e.preventDefault()
  const c = clampUnit(dx.value, dy.value)
  dx.value = c.x
  dy.value = c.y
  emit('update', toOffsets(dx.value, dy.value))
  draw()
}

function hslToRgb(h, s, l) {
  h /= 360
  let r, g, b
  if (s === 0) { r = g = b = l }
  else {
    const hue2rgb = (p, q, t) => {
      if (t < 0) t += 1
      if (t > 1) t -= 1
      if (t < 1 / 6) return p + (q - p) * 6 * t
      if (t < 1 / 2) return q
      if (t < 2 / 3) return p + (q - p) * (2 / 3 - t) * 6
      return p
    }
    const q = l < 0.5 ? l * (1 + s) : l + s - l * s
    const p = 2 * l - q
    r = hue2rgb(p, q, h + 1 / 3)
    g = hue2rgb(p, q, h)
    b = hue2rgb(p, q, h - 1 / 3)
  }
  return [Math.round(r * 255), Math.round(g * 255), Math.round(b * 255)]
}

function draw() {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  const size = CANVAS
  const cx = size / 2
  const cy = size / 2

  if (!baseImage.value) {
    const imgData = ctx.createImageData(size, size)
    const data = imgData.data
    for (let py = 0; py < size; py++) {
      for (let px = 0; px < size; px++) {
        const x = px + 0.5 - cx
        const y = py + 0.5 - cy
        const r = Math.hypot(x, y)
        const idx = (py * size + px) * 4
        if (r <= RMAX) {
          const angle = Math.atan2(y, x)
          const h = ((angle * 180 / Math.PI) + 360) % 360
          const s = r / RMAX
          const l = 0.5
          const [rr, gg, bb] = hslToRgb(h, s, l)
          data[idx] = rr
          data[idx + 1] = gg
          data[idx + 2] = bb
          data[idx + 3] = 255
        } else {
          data[idx + 3] = 0
        }
      }
    }
    baseImage.value = imgData
  }
  ctx.putImageData(baseImage.value, 0, 0)

  // knob
  const kx = cx + dx.value * RMAX
  const ky = cy - dy.value * RMAX
  const kr = 6 // canvas px (3 CSS)
  ctx.fillStyle = '#ffffff'
  ctx.beginPath()
  ctx.arc(kx, ky, kr, 0, Math.PI * 2)
  ctx.fill()
  ctx.strokeStyle = 'rgba(0,0,0,0.65)'
  ctx.lineWidth = 2
  ctx.stroke()
  if (dragging.value) {
    ctx.strokeStyle = 'rgb(0, 212, 255)'
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.arc(kx, ky, kr + 3, 0, Math.PI * 2)
    ctx.stroke()
  }
}

onMounted(() => {
  draw()
})

watch([dx, dy, dragging], () => draw(), { flush: 'post' })
</script>
