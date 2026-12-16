<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useDesignStore, getNodeType } from '../../stores/designStore'
import { NODE_WIDTH, NODE_HEIGHT } from '../../lib/designConstants'
import { Trash2, Eye, EyeOff, Lock, Unlock } from 'lucide-vue-next'

const props = defineProps({ playheadTime: { type: Number, default: 0 } })
const designStore = useDesignStore()
const canvasRef = ref(null)
const menu = ref(null)

const drag = { mode: null, node: null, dx: 0, dy: 0, panX: 0, panY: 0 }
const link = ref(null)
const hoverSocket = ref(null)
const marquee = ref(null)
let dirty = true
let rafId = null
let observer = null

const SOCKET_COLORS = { bg: '#EAB308', fg: '#22C55E', mask: '#3B82F6', matte: '#EC4899', in: '#94A3B8', out: '#00D4FF' }
const screen = (x, y) => ({ x: (x + designStore.panX) * designStore.zoom, y: (y + designStore.panY) * designStore.zoom })
const world = (x, y) => ({ x: x / designStore.zoom - designStore.panX, y: y / designStore.zoom - designStore.panY })

function sockets(node) {
  const def = getNodeType(node.type)
  if (!def) return []
  const list = []
  def.inputs.forEach((name, i) => list.push({
    node: node.id, port: name, kind: 'in',
    x: node.x,
    y: node.y + (def.inputs.length > 1 ? 18 + (i * (NODE_HEIGHT - 24)) / (def.inputs.length - 1) : NODE_HEIGHT / 2),
  }))
  def.outputs.forEach((name, i) => list.push({
    node: node.id, port: name, kind: 'out',
    x: node.x + NODE_WIDTH,
    y: node.y + (def.outputs.length > 1 ? 18 + (i * (NODE_HEIGHT - 24)) / (def.outputs.length - 1) : NODE_HEIGHT / 2),
  }))
  return list
}
function socketAt(mx, my) {
  for (const node of designStore.nodes) {
    if (node.visible === false) continue
    for (const s of sockets(node)) {
      const p = screen(s.x, s.y)
      if (Math.hypot(p.x - mx, p.y - my) <= 18) return s
    }
  }
  return null
}
function nodeAt(mx, my) {
  for (let i = designStore.nodes.length - 1; i >= 0; i--) {
    const n = designStore.nodes[i]
    if (n.visible === false) continue
    const p = screen(n.x, n.y)
    if (mx >= p.x && mx <= p.x + NODE_WIDTH * designStore.zoom && my >= p.y && my <= p.y + NODE_HEIGHT * designStore.zoom) return n
  }
  return null
}

function draw() {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const W = canvas.width, H = canvas.height
  ctx.clearRect(0, 0, W, H)
  ctx.fillStyle = '#0C0C0D'
  ctx.fillRect(0, 0, W, H)

  const grid = 28 * designStore.zoom
  const major = grid * 4
  const ox = ((designStore.panX * designStore.zoom) % grid + grid) % grid
  const oy = ((designStore.panY * designStore.zoom) % grid + grid) % grid
  const tx = ((designStore.panX * designStore.zoom) % major + major) % major
  const ty = ((designStore.panY * designStore.zoom) % major + major) % major
  ctx.lineWidth = 1
  ctx.strokeStyle = 'rgba(255,255,255,0.04)'
  for (let x = ox; x < W; x += grid) { ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, H); ctx.stroke() }
  for (let y = oy; y < H; y += grid) { ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(W, y); ctx.stroke() }
  ctx.strokeStyle = 'rgba(255,255,255,0.07)'
  for (let x = tx; x < W; x += major) { ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, H); ctx.stroke() }
  for (let y = ty; y < H; y += major) { ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(W, y); ctx.stroke() }

  // Connections: neutral wires; a hovered socket lights its wire (the socket
  // carries the role colour). selectedConnectionId is honoured if ever set.
  for (const conn of designStore.connections) {
    const from = designStore.nodes.find(n => n.id === conn.fromNode)
    const to = designStore.nodes.find(n => n.id === conn.toNode)
    if (!from || !to) continue
    const hs = hoverSocket.value
    const hot = designStore.selectedConnectionId === conn.id || (hs && (
      (hs.kind === 'out' && hs.node === conn.fromNode && hs.port === conn.fromPort) ||
      (hs.kind === 'in' && hs.node === conn.toNode && hs.port === conn.toPort)))
    ctx.strokeStyle = hot ? 'rgba(0,212,255,0.7)' : 'rgba(255,255,255,0.25)'
    ctx.lineWidth = hot ? 2 : 1.5
    const a = screen(from.x + NODE_WIDTH, from.y + NODE_HEIGHT / 2)
    const b = screen(to.x, to.y + NODE_HEIGHT / 2)
    ctx.beginPath()
    ctx.moveTo(a.x, a.y)
    ctx.bezierCurveTo(a.x + (b.x - a.x) * 0.5, a.y, b.x - (b.x - a.x) * 0.5, b.y, b.x, b.y)
    ctx.stroke()
  }

  if (link.value) {
    const from = link.value.source
    const a = screen(from.x, from.y)
    const b = screen(world(link.value.mx, link.value.my).x, world(link.value.mx, link.value.my).y)
    ctx.strokeStyle = '#00D4FF'
    ctx.setLineDash([4, 4])
    ctx.beginPath(); ctx.moveTo(a.x, a.y)
    ctx.bezierCurveTo(a.x + (b.x - a.x) * 0.5, a.y, b.x - (b.x - a.x) * 0.5, b.y, b.x, b.y)
    ctx.stroke(); ctx.setLineDash([])
  }

  const z = designStore.zoom
  for (const node of designStore.nodes) {
    const def = getNodeType(node.type)
    if (!def) continue
    const p = screen(node.x, node.y)
    const nw = NODE_WIDTH * z, nh = NODE_HEIGHT * z
    const selected = designStore.selectedNodeIds.has(node.id) || designStore.selectedNodeId === node.id
    const radius = 6 * z
    const keyed = Object.values(node.keyframes || {}).some(k => k.length)
    // Hidden layers stay on the canvas at reduced opacity with a dashed
    // border so their wiring remains readable (hit-testing still skips them).
    const hidden = node.visible === false
    ctx.save()
    if (hidden) ctx.globalAlpha = 0.45

    ctx.save()
    ctx.beginPath(); ctx.roundRect(p.x, p.y, nw, nh, radius)
    ctx.fillStyle = selected ? 'rgba(0,212,255,0.12)' : '#17171B'
    ctx.fill()
    ctx.lineWidth = 1
    if (hidden) ctx.setLineDash([4 * z, 3 * z])
    ctx.strokeStyle = selected ? '#00D4FF' : 'rgba(255,255,255,0.10)'
    ctx.stroke()
    ctx.restore()

    ctx.save()
    ctx.beginPath(); ctx.roundRect(p.x, p.y, nw, nh, radius); ctx.clip()
    ctx.fillStyle = `${def.color}2E`
    ctx.fillRect(p.x, p.y, nw, Math.min(nh, 18 * z))
    ctx.restore()

    ctx.textAlign = 'left'
    ctx.fillStyle = def.color
    ctx.font = `600 ${Math.max(8, 10 * z)}px "IBM Plex Sans", sans-serif`
    ctx.fillText(fitText(ctx, node.label || def.label, nw - (keyed ? 28 : 16) * z), p.x + 8 * z, p.y + 12.5 * z)

    if (keyed) {
      ctx.fillStyle = '#F0B429'
      ctx.font = `${Math.max(7, 9 * z)}px monospace`
      ctx.fillText('◆', p.x + nw - 16 * z, p.y + 12.5 * z)
    }

    if (nh > 32 * z) {
      ctx.fillStyle = '#8A8A86'
      ctx.font = `${Math.max(7, 9 * z)}px "IBM Plex Sans", sans-serif`
      ctx.fillText(fitText(ctx, def.cat, nw - 16 * z), p.x + 8 * z, p.y + 32 * z)
    }

    for (const s of sockets(node)) {
      const q = screen(s.x, s.y)
      const hovered = hoverSocket.value?.node === s.node && hoverSocket.value?.port === s.port && hoverSocket.value?.kind === s.kind
      ctx.fillStyle = hovered ? '#FFFFFF' : (SOCKET_COLORS[s.kind === 'out' ? 'out' : s.port] || '#94A3B8')
      ctx.strokeStyle = '#0C0C0D'
      ctx.lineWidth = 1
      ctx.beginPath(); ctx.arc(q.x, q.y, (hovered ? 4 : 3) * z, 0, Math.PI * 2); ctx.fill(); ctx.stroke()
    }
    ctx.restore()
  }

  if (hoverSocket.value) {
    const q = screen(hoverSocket.value.x, hoverSocket.value.y)
    const label = hoverSocket.value.port
    ctx.font = `${Math.max(8, 9 * z)}px "IBM Plex Mono", monospace`
    const cw = ctx.measureText(label).width + 10, ch = 16
    const cx = Math.max(4, Math.min(W - cw - 4, q.x - cw / 2))
    const cy = q.y - 14 - ch < 4 ? q.y + 14 : q.y - 14 - ch
    ctx.fillStyle = '#17171B'
    ctx.strokeStyle = 'rgba(255,255,255,0.10)'
    ctx.lineWidth = 1
    ctx.beginPath(); ctx.roundRect(cx, cy, cw, ch, 4); ctx.fill(); ctx.stroke()
    ctx.fillStyle = '#E6E6E3'
    ctx.textAlign = 'center'
    ctx.fillText(label, cx + cw / 2, cy + 11)
    ctx.textAlign = 'left'
  }

  if (marquee.value) {
    const x = Math.min(marquee.value.x0, marquee.value.x1)
    const y = Math.min(marquee.value.y0, marquee.value.y1)
    const w = Math.abs(marquee.value.x1 - marquee.value.x0)
    const h = Math.abs(marquee.value.y1 - marquee.value.y0)
    ctx.fillStyle = 'rgba(0,212,255,0.08)'
    ctx.strokeStyle = 'rgba(0,212,255,0.5)'
    ctx.lineWidth = 1
    ctx.fillRect(x, y, w, h); ctx.strokeRect(x, y, w, h)
  }
}

function fitText(ctx, text, maxW) {
  const s = String(text ?? '')
  if (maxW <= 0) return ''
  if (ctx.measureText(s).width <= maxW) return s
  let out = s
  while (out.length > 1 && ctx.measureText(out + '…').width > maxW) out = out.slice(0, -1)
  return out + '…'
}

function schedule() {
  dirty = true
  if (!rafId) rafId = requestAnimationFrame(() => { rafId = null; if (dirty) { dirty = false; draw() } })
}
function resize() {
  const canvas = canvasRef.value
  const parent = canvas?.parentElement
  if (!canvas || !parent) return
  canvas.width = parent.clientWidth
  canvas.height = parent.clientHeight
  schedule()
}

function local(e) {
  const rect = canvasRef.value.getBoundingClientRect()
  return { x: e.clientX - rect.left, y: e.clientY - rect.top }
}

function onDown(e) {
  menu.value = null
  const { x, y } = local(e)
  const socket = socketAt(x, y)
  if (socket) {
    link.value = { source: socket, mx: x, my: y }
    return
  }
  const node = nodeAt(x, y)
  if (node && !node.locked) {
    if (e.ctrlKey || e.metaKey) designStore.toggleNodeSelection(node.id, true)
    else designStore.toggleNodeSelection(node.id)
    const w = world(x, y)
    drag.mode = 'node'; drag.node = node; drag.dx = w.x - node.x; drag.dy = w.y - node.y
    return
  }
  if (e.shiftKey) {
    marquee.value = { x0: x, y0: y, x1: x, y1: y }
    return
  }
  designStore.clearSelection()
  drag.mode = 'pan'; drag.panX = e.clientX - designStore.panX * designStore.zoom; drag.panY = e.clientY - designStore.panY * designStore.zoom
}

function onMove(e) {
  const { x, y } = local(e)
  if (link.value) { link.value.mx = x; link.value.my = y }
  else if (drag.mode === 'node' && drag.node) {
    const w = world(x, y)
    const dx = w.x - drag.dx, dy = w.y - drag.dy
    designStore.moveSelectedNodes(dx - drag.node.x, dy - drag.node.y)
  } else if (drag.mode === 'pan') {
    designStore.panX = (e.clientX - drag.panX) / designStore.zoom
    designStore.panY = (e.clientY - drag.panY) / designStore.zoom
  } else if (marquee.value) {
    marquee.value.x1 = x; marquee.value.y1 = y
  } else hoverSocket.value = socketAt(x, y)
  schedule()
}

function onUp() {
  if (link.value && hoverSocket.value) {
    const a = link.value.source, b = hoverSocket.value
    if (a.kind !== b.kind && a.node !== b.node) {
      if (a.kind === 'out') designStore.addConnection(a.node, a.port, b.node, b.port)
      else designStore.addConnection(b.node, b.port, a.node, a.port)
    }
  }
  if (drag.mode === 'node') designStore.commitSnapshot()
  if (marquee.value) {
    const x0 = Math.min(marquee.value.x0, marquee.value.x1), x1 = Math.max(marquee.value.x0, marquee.value.x1)
    const y0 = Math.min(marquee.value.y0, marquee.value.y1), y1 = Math.max(marquee.value.y0, marquee.value.y1)
    const ids = []
    for (const n of designStore.nodes) {
      const p = screen(n.x, n.y)
      if (p.x + NODE_WIDTH * designStore.zoom >= x0 && p.x <= x1 && p.y + NODE_HEIGHT * designStore.zoom >= y0 && p.y <= y1) ids.push(n.id)
    }
    if (ids.length) {
      designStore.selectedNodeIds = new Set(ids)
      designStore.selectedNodeId = ids[0]
    }
  }
  link.value = null
  drag.mode = null; drag.node = null
  marquee.value = null
  schedule()
}

function onWheel(e) {
  designStore.zoom = Math.max(0.2, Math.min(3, designStore.zoom * (e.deltaY > 0 ? 0.9 : 1.1)))
  schedule()
}
function onDblClick(e) {
  const { x, y } = local(e)
  if (nodeAt(x, y)) return
  const w = world(x, y)
  designStore.addNode('text', { x: w.x - 80, y: w.y - 30 })
}
function onContext(e) {
  e.preventDefault()
  const { x, y } = local(e)
  menu.value = { x: e.clientX, y: e.clientY, node: nodeAt(x, y) }
}
function menuAction(action) {
  const node = menu.value?.node
  if (action === 'delete' && node) designStore.removeNode(node.id)
  else if (action === 'add') {
    const rect = canvasRef.value.getBoundingClientRect()
    const w = world(menu.value.x - rect.left, menu.value.y - rect.top)
    designStore.addNode('text', { x: w.x - 80, y: w.y - 30 })
  } else if (action === 'fit') designStore.zoomFit()
  else if (action === 'visible' && node) designStore.setNodeVisible(node.id, node.visible === false)
  else if (action === 'lock' && node) designStore.setNodeLocked(node.id, !node.locked)
  menu.value = null
}

watch(() => [designStore.nodes, designStore.connections, designStore.selectedNodeId, designStore.zoom, designStore.panX, designStore.panY], schedule, { deep: true })
watch(() => props.playheadTime, schedule)
onMounted(() => {
  resize()
  observer = new ResizeObserver(resize)
  if (canvasRef.value?.parentElement) observer.observe(canvasRef.value.parentElement)
})
onUnmounted(() => {
  observer?.disconnect()
  if (rafId) cancelAnimationFrame(rafId)
})
</script>

<template>
  <div class="relative w-full h-full overflow-hidden bg-surface-well">
    <canvas ref="canvasRef" class="w-full h-full cursor-crosshair" aria-label="Node graph"
      @mousedown="onDown" @mousemove="onMove" @mouseup="onUp" @mouseleave="onUp"
      @wheel.prevent="onWheel" @dblclick="onDblClick" @contextmenu="onContext" />
    <div v-if="menu" class="fixed z-50 min-w-[132px] rounded-[6px] border border-white/10 bg-surface-panel p-1 shadow-lg shadow-black/30"
      :style="{ left: menu.x + 'px', top: menu.y + 'px' }" @mousedown.stop>
      <template v-if="menu.node">
        <button type="button" class="row-item w-full flex items-center gap-2 px-2 h-7 text-[11px]" @click="menuAction('visible')">
          <EyeOff v-if="menu.node.visible === false" :size="12" /><Eye v-else :size="12" /> {{ menu.node.visible === false ? 'Show' : 'Hide' }}
        </button>
        <button type="button" class="row-item w-full flex items-center gap-2 px-2 h-7 text-[11px]" @click="menuAction('lock')">
          <Unlock v-if="menu.node.locked" :size="12" /><Lock v-else :size="12" /> {{ menu.node.locked ? 'Unlock' : 'Lock' }}
        </button>
        <button type="button" class="row-item w-full flex items-center gap-2 px-2 h-7 text-[11px] text-danger hover:bg-danger/10 hover:text-danger" @click="menuAction('delete')">
          <Trash2 :size="12" /> Delete node
        </button>
      </template>
      <template v-else>
        <button type="button" class="row-item w-full px-2 h-7 text-left text-[11px]" @click="menuAction('add')">Add text node</button>
        <button type="button" class="row-item w-full px-2 h-7 text-left text-[11px]" @click="menuAction('fit')">Zoom to fit</button>
      </template>
    </div>
    <div class="absolute bottom-3 left-3 right-3 flex items-center justify-between gap-3 font-jetbrains-mono text-[9px] uppercase tracking-[0.08em] text-ink-faint pointer-events-none whitespace-nowrap overflow-hidden">
      <div class="flex items-center gap-2">
        <span class="flex items-center gap-1"><span class="ins-kbd">drag wire</span> connect</span>
        <span class="flex items-center gap-1"><span class="ins-kbd">shift+drag</span> marquee</span>
        <span class="flex items-center gap-1"><span class="ins-kbd">wheel</span> zoom</span>
      </div>
      <div class="flex items-center gap-2 flex-shrink-0">
        <span class="ins-kbd tabular-nums">{{ Math.round(designStore.zoom * 100) }}%</span>
        <span class="ins-kbd tabular-nums">{{ designStore.nodes.length }} nodes</span>
      </div>
    </div>
  </div>
</template>
