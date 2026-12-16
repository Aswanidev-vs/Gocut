<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useDesignStore } from '../../stores/designStore'
import { useCompositingStore } from '../../stores/compositingStore'
import { evaluateGraph } from '../../engine/graphEvaluator'
import { nodeEvaluators } from '../../engine/nodeEvaluators'

const props = defineProps({
  playheadTime: { type: Number, default: 0 },
  safeFrames: { type: Boolean, default: true },
})

const designStore = useDesignStore()
const compositingStore = useCompositingStore()
const canvasRef = ref(null)
const status = ref('')
let frameId = null
let generation = 0

function schedule() {
  if (frameId) cancelAnimationFrame(frameId)
  frameId = requestAnimationFrame(() => { frameId = null; render() })
}

async function render() {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const token = ++generation
  const started = performance.now()
  compositingStore.setRendering(true)
  ctx.fillStyle = designStore.composition.background || '#08080b'
  ctx.fillRect(0, 0, canvas.width, canvas.height)

  if (!designStore.nodes.length) {
    compositingStore.setRendering(false)
    return
  }

  const res = { width: designStore.composition.width, height: designStore.composition.height }
  try {
    const outputs = await evaluateGraph(designStore.nodes, designStore.connections, props.playheadTime, res, nodeEvaluators)
    if (token !== generation) return
    const sink = designStore.nodes.find(n => n.type === 'output' || n.type === 'mediaOut')
    const image = sink && outputs.has(sink.id)
      ? outputs.get(sink.id)?.input
      : [...outputs.values()].filter(o => o && o.type !== 'output').at(-1)

    if (image) paint(ctx, image, canvas.width, canvas.height, res)
    else status.value = 'Connect a layer to Output'
    if (image) status.value = ''
    if (props.safeFrames) guides(ctx, canvas.width, canvas.height)

    compositingStore.setNodeOutputs(outputs)
    compositingStore.clearError()
    compositingStore.setRenderTime(performance.now() - started)
  } catch (err) {
    compositingStore.setError(err.message)
    status.value = err.message
  } finally {
    compositingStore.setRendering(false)
  }
}

function paint(ctx, out, w, h, res) {
  if (!out) return
  const sx = w / res.width
  const sy = h / res.height

  switch (out.type) {
    case 'background': {
      ctx.save()
      ctx.globalAlpha = out.alpha ?? 1
      if (out.bgType === 'radial') {
        const g = ctx.createRadialGradient(w / 2, h / 2, 0, w / 2, h / 2, Math.max(w, h) / 2)
        g.addColorStop(0, out.color || '#000')
        g.addColorStop(1, out.color2 || '#1e293b')
        ctx.fillStyle = g
      } else if (out.bgType === 'horizontal' || out.bgType === 'vertical') {
        const g = out.bgType === 'horizontal'
          ? ctx.createLinearGradient(0, 0, w, 0)
          : ctx.createLinearGradient(0, 0, 0, h)
        g.addColorStop(0, out.color || '#000')
        g.addColorStop(1, out.color2 || '#1e293b')
        ctx.fillStyle = g
      } else ctx.fillStyle = out.color || '#000'
      ctx.fillRect(0, 0, w, h)
      ctx.restore()
      break
    }
    case 'shape': {
      const bw = (out.width || 200) * sx
      const bh = (out.height || 200) * sy
      const x = (w - bw) / 2
      const y = (h - bh) / 2
      ctx.save()
      if (out.transform) {
        ctx.translate(w / 2, h / 2)
        ctx.rotate(((out.transform.rotation || 0) * Math.PI) / 180)
        ctx.translate(-w / 2, -h / 2)
      }
      ctx.fillStyle = out.fill || '#00D4FF'
      ctx.beginPath()
      if (out.shape === 'ellipse') ctx.ellipse(x + bw / 2, y + bh / 2, bw / 2, bh / 2, 0, 0, Math.PI * 2)
      else ctx.roundRect(x, y, bw, bh, (out.cornerRadius || 0) * sx)
      ctx.fill()
      ctx.restore()
      break
    }
    case 'gradient': {
      const angle = ((out.angle ?? 90) * Math.PI) / 180
      const r = Math.max(w, h) / 2
      const g = ctx.createLinearGradient(w / 2 - Math.cos(angle) * r, h / 2 - Math.sin(angle) * r, w / 2 + Math.cos(angle) * r, h / 2 + Math.sin(angle) * r)
      g.addColorStop(0, out.color1 || '#00D4FF')
      g.addColorStop(1, out.color2 || '#EC4899')
      ctx.fillStyle = g
      ctx.fillRect(0, 0, w, h)
      break
    }
    case 'text': {
      ctx.save()
      const size = (out.fontSize || 48) * Math.min(sx, sy)
      ctx.font = `${out.italic ? 'italic ' : ''}${out.bold ? 'bold ' : ''}${size}px ${out.fontFamily || 'sans-serif'}`
      ctx.fillStyle = out.color || '#FFF'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillText(out.text || 'Text', w / 2, h / 2)
      ctx.restore()
      break
    }
    case 'transform': {
      if (!out.input) break
      ctx.save()
      ctx.globalAlpha = out.opacity ?? 1
      ctx.translate(w / 2 + (out.x || 0) * sx, h / 2 + (out.y || 0) * sy)
      ctx.rotate(((out.rotation || 0) * Math.PI) / 180)
      ctx.scale(out.scaleX ?? 1, out.scaleY ?? 1)
      ctx.translate(-w / 2, -h / 2)
      paint(ctx, out.input, w, h, res)
      ctx.restore()
      break
    }
    case 'blur':
    case 'colorCorrect':
    case 'colorCorrector':
    case 'temperature':
    case 'directionalBlur':
    case 'levels': {
      if (!out.input) break
      const filters = []
      if (out.type === 'blur') filters.push(`blur(${out.radius ?? 5}px)`)
      if (out.type === 'directionalBlur') filters.push(`blur(${(out.distance ?? 10) * 0.4}px)`)
      if (out.type === 'colorCorrect') {
        if (out.brightness) filters.push(`brightness(${1 + out.brightness})`)
        if (out.contrast) filters.push(`contrast(${1 + out.contrast})`)
        if (out.saturation) filters.push(`saturate(${1 + out.saturation})`)
        if (out.hue) filters.push(`hue-rotate(${out.hue}deg)`)
      }
      if (out.type === 'colorCorrector') {
        if (out.lift || out.gain !== 1) filters.push(`brightness(${Math.max(0, 1 + (out.lift || 0)) * (out.gain ?? 1)})`)
        if (out.gamma && out.gamma !== 1) filters.push(`contrast(${1 / out.gamma})`)
        if (out.saturation && out.saturation !== 1) filters.push(`saturate(${out.saturation})`)
        if (out.tint) filters.push(`hue-rotate(${out.tint * 30}deg)`)
      }
      if (out.type === 'temperature') {
        if (out.temperature) filters.push(`sepia(${Math.abs(out.temperature) * 0.5})`)
        if (out.tint) filters.push(`hue-rotate(${out.tint * 30}deg)`)
      }
      if (out.type === 'levels') {
        if (out.outBlack) filters.push(`brightness(${1 + out.outBlack / 255})`)
        const contrast = ((out.outWhite ?? 255) - (out.outBlack ?? 0)) / ((out.inWhite ?? 255) - (out.inBlack || 0) || 1) - 1
        if (contrast) filters.push(`contrast(${1 + contrast})`)
      }
      ctx.save()
      if (filters.length) ctx.filter = filters.join(' ')
      paint(ctx, out.input, w, h, res)
      ctx.restore()
      break
    }
    case 'merge': {
      if (out.bg) paint(ctx, out.bg, w, h, res)
      if (!out.fg) break
      const modes = {
        normal: 'source-over', multiply: 'multiply', screen: 'screen', overlay: 'overlay',
        lighten: 'lighten', darken: 'darken', colordodge: 'color-dodge', colorburn: 'color-burn',
        difference: 'difference', add: 'lighter', subtract: 'source-over',
      }
      ctx.save()
      ctx.globalCompositeOperation = modes[out.mode] || 'source-over'
      ctx.globalAlpha = out.blend ?? 1
      paint(ctx, out.fg, w, h, res)
      ctx.restore()
      break
    }
    case 'output':
      paint(ctx, out.input, w, h, res)
      break
    case 'mask':
    case 'crop': {
      if (!out.input) break
      ctx.save()
      ctx.beginPath()
      const x = (out.x || 0) * sx
      const y = (out.y || 0) * sy
      const bw = (out.width || res.width) * sx
      const bh = (out.height || res.height) * sy
      if (out.type === 'mask' && out.maskType === 'ellipse') ctx.ellipse(x + bw / 2, y + bh / 2, bw / 2, bh / 2, 0, 0, Math.PI * 2)
      else ctx.rect(x, y, bw, bh)
      ctx.clip()
      paint(ctx, out.input, w, h, res)
      ctx.restore()
      break
    }
    case 'invert': {
      if (!out.input) break
      paint(ctx, out.input, w, h, res)
      ctx.save()
      ctx.globalCompositeOperation = 'difference'
      ctx.fillStyle = '#fff'
      ctx.fillRect(0, 0, w, h)
      ctx.restore()
      break
    }
    case 'glow': {
      if (!out.input) break
      const radius = Math.max(1, (out.radius ?? 10) * Math.min(sx, sy))
      ctx.save()
      ctx.globalCompositeOperation = 'lighter'
      for (let i = 0; i < Math.max(1, Math.round(out.intensity ?? 1)); i++) {
        ctx.save()
        ctx.filter = `blur(${radius}px) drop-shadow(0 0 ${radius}px ${out.color || '#00D4FF'})`
        paint(ctx, out.input, w, h, res)
        ctx.restore()
      }
      ctx.restore()
      paint(ctx, out.input, w, h, res)
      break
    }
    case 'shadow': {
      if (!out.input) break
      const layer = offscreen(out.input, w, h, res)
      ctx.save()
      ctx.globalAlpha = 0.55
      ctx.filter = `blur(${Math.max(0, (out.blur ?? 8) * Math.min(sx, sy))}px)`
      ctx.drawImage(layer, (out.offsetX || 0) * sx, (out.offsetY ?? 4) * sy)
      ctx.restore()
      ctx.drawImage(layer, 0, 0)
      break
    }
    case 'chromaKey': {
      if (!out.input) break
      const layer = offscreen(out.input, w, h, res)
      const lctx = layer.getContext('2d')
      const data = lctx.getImageData(0, 0, layer.width, layer.height)
      const key = rgb(out.keyColor || '#00ff00')
      const near = (out.similarity ?? 0.4) * 441
      const soft = Math.max(1, (out.smoothness ?? 0.1) * 441)
      for (let i = 0; i < data.data.length; i += 4) {
        if (!data.data[i + 3]) continue
        const d = Math.hypot(data.data[i] - key.r, data.data[i + 1] - key.g, data.data[i + 2] - key.b)
        if (d < near) data.data[i + 3] = 0
        else if (d < near + soft) data.data[i + 3] = Math.round(255 * (d - near) / soft)
      }
      lctx.putImageData(data, 0, 0)
      ctx.drawImage(layer, 0, 0)
      break
    }
    case 'fastNoise':
    case 'noise': {
      const tile = Math.max(4, Math.round(out.scale || 15))
      const patch = document.createElement('canvas')
      patch.width = patch.height = tile
      const pctx = patch.getContext('2d')
      const img = pctx.createImageData(tile, tile)
      const a = rgb(out.color1 || '#000')
      const b = rgb(out.color2 || '#fff')
      for (let i = 0; i < img.data.length; i += 4) {
        const v = ((Math.sin(i * 12.9898 + (out.seethe || out.seed || 0)) * 43758.5453) % 1 + 1) % 1
        img.data[i] = a.r + (b.r - a.r) * v
        img.data[i + 1] = a.g + (b.g - a.g) * v
        img.data[i + 2] = a.b + (b.b - a.b) * v
        img.data[i + 3] = 255
      }
      pctx.putImageData(img, 0, 0)
      ctx.fillStyle = ctx.createPattern(patch, 'repeat') || '#111'
      ctx.fillRect(0, 0, w, h)
      break
    }
    case 'maskPolygon': {
      ctx.save()
      ctx.fillStyle = '#fff'
      const inset = Math.min(w, h) * 0.08
      ctx.beginPath()
      ctx.roundRect(inset, inset, w - inset * 2, h - inset * 2, 8)
      if (out.invert) { ctx.rect(0, 0, w, h); ctx.fill('evenodd') }
      else ctx.fill()
      ctx.restore()
      break
    }
    case 'particleEmitter': {
      if (out.input) paint(ctx, out.input, w, h, res)
      ctx.save()
      ctx.fillStyle = out.color || '#fff'
      for (let i = 0; i < Math.min(300, (out.rate || 100) / 5); i++) {
        const a = ((out.angle ?? 90) + (((i * 37) % 100) / 100 - 0.5) * (out.spread ?? 30)) * Math.PI / 180
        const d = ((i % 40) / 40) * h * 0.45
        ctx.globalAlpha = 0.5 * (1 - (i % 40) / 40)
        ctx.beginPath()
        ctx.arc(w / 2 + Math.cos(a) * d, h / 2 + Math.sin(a) * d, Math.max(1, (out.size || 8) * sx * 0.4), 0, Math.PI * 2)
        ctx.fill()
      }
      ctx.restore()
      break
    }
    case 'timeShift':
    case 'expression':
    case 'camera3D':
      paint(ctx, out.input, w, h, res)
      break
    case 'media': {
      ctx.fillStyle = '#0E0E12'
      ctx.fillRect(0, 0, w, h)
      ctx.strokeStyle = '#25252d'
      ctx.strokeRect(0.5, 0.5, w - 1, h - 1)
      ctx.fillStyle = '#8A8A94'
      ctx.font = `${Math.max(10, Math.round(h * 0.028))}px monospace`
      ctx.textAlign = 'center'
      ctx.fillText(out.assetId ? `MediaIn · ${String(out.assetId).slice(0, 8)}` : 'MediaIn · pick a source', w / 2, h / 2)
      ctx.textAlign = 'left'
      break
    }
    default:
      ctx.fillStyle = '#2a2a32'
      ctx.fillRect(0, 0, w, h)
  }
}

function offscreen(out, w, h, res) {
  const canvas = document.createElement('canvas')
  canvas.width = w
  canvas.height = h
  paint(canvas.getContext('2d'), out, w, h, res)
  return canvas
}

function rgb(hex) {
  let s = String(hex).trim().replace(/^#/, '')
  if (s.length === 3) s = s.split('').map(c => c + c).join('')
  if (!/^[0-9a-f]{6}$/i.test(s)) return { r: 255, g: 255, b: 255 }
  return { r: parseInt(s.slice(0, 2), 16), g: parseInt(s.slice(2, 4), 16), b: parseInt(s.slice(4, 6), 16) }
}

function guides(ctx, w, h) {
  ctx.save()
  ctx.strokeStyle = 'rgba(255,255,255,0.06)'
  ctx.setLineDash([5, 5])
  ctx.lineWidth = 1
  ctx.strokeRect(w * 0.05, h * 0.05, w * 0.9, h * 0.9)
  ctx.strokeRect(w * 0.1, h * 0.1, w * 0.8, h * 0.8)
  ctx.setLineDash([])
  const cx = Math.round(w / 2), cy = Math.round(h / 2)
  const arm = Math.max(6, Math.round(Math.min(w, h) * 0.02))
  ctx.beginPath()
  ctx.moveTo(cx - arm, cy); ctx.lineTo(cx + arm, cy)
  ctx.moveTo(cx, cy - arm); ctx.lineTo(cx, cy + arm)
  ctx.stroke()
  ctx.restore()
}

watch(() => [designStore.nodes, designStore.connections, designStore.composition, props.playheadTime, props.safeFrames], schedule, { deep: true })

onMounted(schedule)
onUnmounted(() => { generation++; if (frameId) cancelAnimationFrame(frameId) })
</script>

<template>
  <div class="h-full w-full flex items-center justify-center min-h-0 min-w-0 p-2">
    <div class="relative w-full max-w-full max-h-full aspect-video bg-surface-well border border-white/10 rounded-[6px] overflow-hidden flex flex-col">
      <div class="h-7 flex-shrink-0 flex items-center justify-between gap-2 px-2.5 bg-surface-panel border-b border-white/10">
        <div class="flex items-center gap-2 min-w-0">
          <span class="ins-kbd">Output</span>
          <span v-if="status" class="text-[10px] text-signal truncate">{{ status }}</span>
        </div>
        <span v-if="compositingStore.renderTime > 0" class="ins-eyebrow flex-shrink-0">{{ compositingStore.renderTime.toFixed(1) }}ms</span>
      </div>
      <div class="relative flex-1 min-h-0 flex items-center justify-center overflow-hidden p-2">
        <canvas ref="canvasRef" :width="designStore.composition.width" :height="designStore.composition.height"
          class="max-w-full max-h-full object-contain" aria-label="Composition preview" />
        <span class="absolute bottom-1.5 left-1.5 rounded bg-surface-panel/80 px-1.5 py-0.5 font-jetbrains-mono tabular-nums text-[9px] text-ink-faint pointer-events-none">{{ designStore.composition.width }}×{{ designStore.composition.height }}</span>
        <span class="absolute bottom-1.5 right-1.5 rounded bg-surface-panel/80 px-1.5 py-0.5 font-jetbrains-mono tabular-nums text-[9px] text-ink-faint pointer-events-none">{{ playheadTime.toFixed(2) }}s</span>
      </div>
    </div>
  </div>
</template>
