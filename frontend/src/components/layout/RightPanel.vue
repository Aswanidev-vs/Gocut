<script setup>
import { ref, computed, watch, nextTick, onMounted } from 'vue'
import { useTimelineStore, getInterpolatedProperty } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { useUiStore } from '../../stores/uiStore'
import { ChevronRight, Trash2, Copy, RotateCcw, Diamond, Wand2, Plus, Activity, Smile, Palette, Headphones, Film as FilmIcon, Type, Music } from 'lucide-vue-next'
import ColorInspector from '../inspector/ColorInspector.vue'
import KeyframeEasingDialog from '../timeline/KeyframeEasingDialog.vue'
import StickerInspector from '../inspector/StickerInspector.vue'
import { GetSystemFonts } from '../../lib/wails'

const timelineStore = useTimelineStore()
const projectStore = useProjectStore()
const uiStore = useUiStore()
const showEasingDialog = ref(false)

const hasSelection = computed(() => timelineStore.selectedClips.length > 0)
const selectedClip = computed(() => timelineStore.selectedClips[0])
const asset = computed(() => selectedClip.value ? projectStore.getAsset(selectedClip.value.assetId) : null)
const isText = computed(() => !!selectedClip.value?.textProps)
const isVideo = computed(() => {
  if (!selectedClip.value) return false
  const track = timelineStore.tracks.find(t => t.id === selectedClip.value.trackId)
  return track?.type === 'video'
})
const isAudio = computed(() => {
  if (!selectedClip.value) return false
  const track = timelineStore.tracks.find(t => t.id === selectedClip.value.trackId)
  return track?.type === 'audio'
})
const isImage = computed(() => {
  if (!selectedClip.value) return false
  const track = timelineStore.tracks.find(t => t.id === selectedClip.value.trackId)
  const t = track?.type
  return t === 'image' || t === 'pip'
})
const isSticker = computed(() => !!selectedClip.value?.stickerProps)

const activeTab = computed({
  get: () => uiStore.activeInspectorTab,
  set: (v) => uiStore.setActiveInspectorTab(v),
})

// Sync workspace changes to inspector tab
watch(() => uiStore.activeWorkspace, (ws) => {
  if (ws === 'color') activeTab.value = 'color'
  else if (ws === 'audio') activeTab.value = 'audio'
  else activeTab.value = 'edit'
})

const tabs = computed(() => {
  const list = [{ id: 'edit', label: 'Edit' }]
  if (isVideo.value || isText.value) list.push({ id: 'color', label: 'Color' })
  if (isVideo.value || isAudio.value) list.push({ id: 'audio', label: 'Audio' })
  if (isText.value) list.push({ id: 'text', label: 'Text' })
  return list
})

const editSections = computed(() => {
  const list = []
  if (!isAudio.value) list.push({ id: 'ins-transform', label: 'Transform' })
  if (isVideo.value || isImage.value) list.push({ id: 'ins-crop', label: 'Crop' })
  if (isVideo.value || isImage.value) list.push({ id: 'ins-loop', label: 'Loop media' })
  if (isVideo.value || isText.value) list.push({ id: 'ins-color', label: 'Quick color' })
  if (isVideo.value || isAudio.value) list.push({ id: 'ins-volume', label: 'Volume' })
  list.push({ id: 'ins-speed', label: 'Speed' })
  if (!isAudio.value) list.push({ id: 'ins-opacity', label: 'Opacity' })
  return list
})

function scrollTo(id) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// Workspace switching can request a tab the selected clip does not support
// (e.g. Audio with a text clip). Fall back instead of showing an empty panel.
watch(tabs, (list) => {
  if (list.length && !list.some(t => t.id === activeTab.value)) activeTab.value = list[0].id
}, { immediate: true })

const clipTime = computed(() => {
  if (!selectedClip.value) return 0
  return timelineStore.currentTime - selectedClip.value.startTime
})

function hasKeyframe(prop) {
  if (!selectedClip.value || !selectedClip.value.keyframes) return false
  const t = clipTime.value
  return selectedClip.value.keyframes.some(k => k.property === prop && Math.abs(k.time - t) < 0.001)
}

function hasAnyKeyframe(prop) {
  if (!selectedClip.value || !selectedClip.value.keyframes) return false
  return selectedClip.value.keyframes.some(k => k.property === prop)
}

function getPropValue(prop, defaultValue) {
  if (!selectedClip.value) return defaultValue
  if (hasAnyKeyframe(prop)) {
    return getInterpolatedProperty(selectedClip.value, prop, clipTime.value, defaultValue)
  }
  if (prop === 'opacity') {
    return selectedClip.value.opacity !== undefined ? selectedClip.value.opacity : 1.0
  }
  if (prop === 'volume') {
    return selectedClip.value.volume !== undefined ? selectedClip.value.volume : 1.0
  }
  return selectedClip.value.transform?.[prop] !== undefined ? selectedClip.value.transform[prop] : defaultValue
}

function toggleKeyframe(prop, value) {
  if (!selectedClip.value) return
  if (hasKeyframe(prop)) {
    timelineStore.removeKeyframeAtTime(selectedClip.value.id, prop, clipTime.value)
  } else {
    timelineStore.addKeyframe(selectedClip.value.id, prop, value, clipTime.value)
  }
}

function setTransform(key, val) {
  if (!selectedClip.value) return
  if (hasAnyKeyframe(key)) {
    timelineStore.addKeyframe(selectedClip.value.id, key, val, clipTime.value)
  }
  timelineStore.updateClipTransform(selectedClip.value.id, { [key]: val })
}
function setColor(key, val) {
  if (!selectedClip.value) return
  timelineStore.updateClipColor(selectedClip.value.id, { [key]: val })
}
function setTextProp(key, val) {
  if (!selectedClip.value) return
  const tp = { ...selectedClip.value.textProps, [key]: val }
  timelineStore.updateClip(selectedClip.value.id, { textProps: tp })
}
function updateClipField(key, val) {
  if (!selectedClip.value) return
  if ((key === 'opacity' || key === 'volume') && hasAnyKeyframe(key)) {
    timelineStore.addKeyframe(selectedClip.value.id, key, val, clipTime.value)
  }
  timelineStore.updateClip(selectedClip.value.id, { [key]: val })
}
function resetTransform() {
  if (!selectedClip.value) return
  timelineStore.updateClipTransform(selectedClip.value.id, {
    x: 0, y: 0, scaleX: 1, scaleY: 1, rotation: 0, flipH: false, flipV: false,
    cropX: 0, cropY: 0, cropW: 0, cropH: 0,
  })
}

// --- Crop controls (video clips) ---
// Source dimensions come from the underlying asset so aspect presets can
// compute a centered crop rectangle that fits the original media.
const sourceDims = computed(() => {
  const a = asset.value
  return { w: a?.width || 0, h: a?.height || 0 }
})
const cropPresets = [
  { label: '1:1', ratio: 1 },
  { label: '16:9', ratio: 16 / 9 },
  { label: '9:16', ratio: 9 / 16 },
  { label: '4:3', ratio: 4 / 3 },
]
function setCrop(key, val) {
  if (!selectedClip.value) return
  timelineStore.updateClipTransform(selectedClip.value.id, { [key]: val })
}
function applyCropPreset(ratio) {
  if (!selectedClip.value) return
  const { w, h } = sourceDims.value
  if (!w || !h) {
    uiStore.addToast('Source dimensions unavailable for crop', 'warning', 1500)
    return
  }
  // Largest rectangle of the target aspect ratio that fits inside the source, centered.
  let cw, ch
  if (w / h > ratio) { ch = h; cw = Math.round(h * ratio) }
  else { cw = w; ch = Math.round(w / ratio) }
  const cx = Math.round((w - cw) / 2)
  const cy = Math.round((h - ch) / 2)
  timelineStore.updateClipTransform(selectedClip.value.id, { cropX: cx, cropY: cy, cropW: cw, cropH: ch })
}
function resetCrop() {
  if (!selectedClip.value) return
  timelineStore.updateClipTransform(selectedClip.value.id, { cropX: 0, cropY: 0, cropW: 0, cropH: 0 })
}

// --- System font picker (text clips) ---
const systemFonts = ref([])
const fontsLoading = ref(false)
const fontsError = ref('')
async function loadSystemFonts() {
  if (fontsLoading.value) return
  fontsLoading.value = true
  fontsError.value = ''
  try {
    const list = await GetSystemFonts()
    systemFonts.value = Array.isArray(list) ? list : []
  } catch (e) {
    fontsError.value = e?.message || String(e)
  } finally {
    fontsLoading.value = false
  }
}
onMounted(() => { loadSystemFonts() })
// Refresh whenever a text clip becomes selected (fonts may not be loaded yet).
watch(() => isText.value, (v) => { if (v && systemFonts.value.length === 0) loadSystemFonts() })
// Ensure the currently stored fontFamily is always selectable even if it was
// set before the font list loaded (e.g. a preset name like "DM Sans").
const fontOptions = computed(() => {
  const list = systemFonts.value
  const current = selectedClip.value?.textProps?.fontFamily
  if (current && !list.some(f => f.path === current)) {
    return [{ family: current, path: current, style: '' }, ...list]
  }
  return list
})

// --- Emoji picker (text clips) ---
const showEmoji = ref(false)
const textAreaRef = ref(null)
const commonEmojis = [
  '😀','😁','😂','🤣','😊','😍','😎','🤔','🤩','😅',
  '😉','😘','😜','🤗','😇','🙃','😴','😭','😡','🥳',
  '👍','👎','👏','🙌','🤝','💪','✌️','🤞','❤️','🔥',
  '⭐','✨','💡','🎉','🎊','🎬','🎥','📹','🎵','🎶',
  '🌟','💯','✅','❌','⚡','🌈','☀️','🌙','💎','🚀',
]
function insertEmoji(emoji) {
  if (!selectedClip.value) return
  const cur = selectedClip.value.textProps?.text || ''
  let start = cur.length
  let end = cur.length
  const ta = textAreaRef.value
  if (ta && typeof ta.selectionStart === 'number') {
    start = ta.selectionStart
    end = ta.selectionEnd ?? start
  }
  const next = cur.slice(0, start) + emoji + cur.slice(end)
  setTextProp('text', next)
  const caret = start + emoji.length
  nextTick(() => {
    if (ta) {
      ta.focus()
      try { ta.setSelectionRange(caret, caret) } catch (_) { /* ignore */ }
    }
  })
}
function resetColor() {
  if (!selectedClip.value) return
  timelineStore.updateClipColor(selectedClip.value.id, {
    brightness: 0, contrast: 0, saturation: 0, hue: 0,
    sharpness: 0, vignette: 0, grain: 0, blur: 0,
    tint: 0, temp: 0, highlights: 0, shadows: 0,
    liftR: 0, liftG: 0, liftB: 0,
    gammaR: 0, gammaG: 0, gammaB: 0,
    gainR: 0, gainG: 0, gainB: 0,
    curves: '',
    chromaKeyColor: '',
    chromaKeySimilarity: 0.01,
    chromaKeyBlend: 0.0,
    lutPath: '',
  })
}
function resetVolume() {
  if (!selectedClip.value) return
  updateClipField('volume', 1.0)
}
function resetSpeed() {
  if (!selectedClip.value) return
  updateClipField('speed', 1.0)
}
function resetOpacity() {
  if (!selectedClip.value) return
  updateClipField('opacity', 1.0)
}
function resetColorWheels() {
  if (!selectedClip.value) return
  timelineStore.updateClipColor(selectedClip.value.id, {
    liftR: 0, liftG: 0, liftB: 0,
    gammaR: 0, gammaG: 0, gammaB: 0,
    gainR: 0, gainG: 0, gainB: 0,
  })
}
function resetFade() {
  if (!selectedClip.value) return
  updateClipField('transition', { type: 'none', duration: 0.5 })
}
function resetTextStroke() {
  if (!selectedClip.value) return
  setTextProp('strokeWidth', 0)
  setTextProp('strokeColor', '#000000')
}
function resetTextShadow() {
  if (!selectedClip.value) return
  setTextProp('shadowBlur', 0)
  setTextProp('shadowOffsetX', 0)
  setTextProp('shadowOffsetY', 0)
  setTextProp('shadowColor', '#000000')
}
function deleteSelected() { timelineStore.removeSelected() }
function duplicateSelected() {
  if (!selectedClip.value) return
  const src = selectedClip.value
  timelineStore.addClip({
    assetId: src.assetId, trackId: src.trackId, trackType: null,
    startTime: src.startTime + src.duration, duration: src.duration,
    trimStart: src.trimStart, trimEnd: src.trimEnd,
    textProps: src.textProps ? JSON.parse(JSON.stringify(src.textProps)) : null,
    stickerProps: src.stickerProps ? JSON.parse(JSON.stringify(src.stickerProps)) : null,
  })
}

const filterPresets = [
  { name: 'Natural',   color: { brightness: 0,  contrast: 5,   saturation: 0,  hue: 0 } },
  { name: 'Cinema',    color: { brightness: -5, contrast: 15,  saturation: -10, hue: 0 } },
  { name: 'Warm',      color: { brightness: 5,  contrast: 0,   saturation: 10, hue: 5, temp: 10 } },
  { name: 'Cool',      color: { brightness: 0,  contrast: 5,   saturation: -5, hue: -5, temp: -10 } },
  { name: 'Vintage',   color: { brightness: 5,  contrast: -5,  saturation: -25, hue: 10, temp: 15 } },
  { name: 'B&W',       color: { saturation: -100 } },
  { name: 'Vivid',     color: { brightness: 5,  contrast: 20,  saturation: 30 } },
  { name: 'Matte',     color: { brightness: 5,  contrast: -10, saturation: -15, hue: -5 } },
  { name: 'Golden Hour', color: { brightness: 10, contrast: 0, saturation: 15, hue: 8, temp: 20 } },
  { name: 'Cyberpunk', color: { brightness: 0,  contrast: 20,  saturation: 25, hue: -15, temp: -20 } },
  { name: 'Soft',      color: { brightness: 8,  contrast: -10, saturation: -10 } },
  { name: 'Fade',      color: { brightness: 15, contrast: -20, saturation: -30 } },
]
function applyPreset(p) {
  if (!selectedClip.value) return
  timelineStore.updateClipColor(selectedClip.value.id, p.color)
  uiStore.addToast('Applied ' + p.name, 'success', 1200)
}
function fileName(p) { if (!p) return ''; return p.split(/[\\/]/).pop() || p }

// --- Fusion Workspace Custom Shape / Animation State ---
const designSubTab = ref('shapes') // shapes, animations
const shapeType = ref('star') // star, polygon, bubble
const starPoints = ref(5)
const starInnerRadius = ref(20)
const starOuterRadius = ref(45)
const polySides = ref(5)
const shapeColor = ref('#ffffff')
const shapeStrokeColor = ref('#000000')
const shapeStrokeWidth = ref(3)
const bubbleTailPosition = ref('bottom-left')

const animType = ref('drift')
const animDuration = ref(3.0)
const animStrength = ref(1.0)
const animEasing = ref('linear')

const customShapeSvg = computed(() => {
  const fill = shapeColor.value
  const stroke = shapeStrokeColor.value
  const sw = shapeStrokeWidth.value
  
  if (shapeType.value === 'star') {
    const path = generateStarPath(starPoints.value, starInnerRadius.value, starOuterRadius.value)
    return `<svg viewBox="0 0 100 100" width="100" height="100"><path d="${path}" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  } else if (shapeType.value === 'polygon') {
    const path = generatePolygonPath(polySides.value, 45)
    return `<svg viewBox="0 0 100 100" width="100" height="100"><path d="${path}" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  } else {
    const tailD = bubbleTailPosition.value === 'bottom-left' ? 'L 25 90 L 45 82' : 'L 75 90 L 55 82'
    return `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 50 10 C 25 10, 10 25, 10 45 C 10 57, 18 68, 30 74 ${tailD} C 47 82, 48 82, 50 82 C 75 82, 90 67, 90 45 C 90 25, 75 10, 50 10 Z" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  }
})

function generateStarPath(points, innerRadius, outerRadius) {
  let path = ''
  const cx = 50, cy = 50
  const angle = Math.PI / points
  for (let i = 0; i < 2 * points; i++) {
    const r = i % 2 === 0 ? outerRadius : innerRadius
    const currAngle = i * angle - Math.PI / 2
    const x = cx + r * Math.cos(currAngle)
    const y = cy + r * Math.sin(currAngle)
    path += (i === 0 ? 'M' : 'L') + ` ${x.toFixed(2)} ${y.toFixed(2)}`
  }
  path += ' Z'
  return path
}

function generatePolygonPath(sides, radius) {
  let path = ''
  const cx = 50, cy = 50
  const angle = (2 * Math.PI) / sides
  for (let i = 0; i < sides; i++) {
    const currAngle = i * angle - Math.PI / 2
    const x = cx + radius * Math.cos(currAngle)
    const y = cy + radius * Math.sin(currAngle)
    path += (i === 0 ? 'M' : 'L') + ` ${x.toFixed(2)} ${y.toFixed(2)}`
  }
  path += ' Z'
  return path
}

function addCustomShape() {
  timelineStore.addClip({
    trackType: 'sticker',
    startTime: timelineStore.currentTime,
    duration: 3.0,
    stickerProps: {
      svg: customShapeSvg.value,
      width: 1.0,
      rotation: 0
    }
  })
  uiStore.addToast('Added custom designed vector shape to timeline', 'success', 1500)
}

function applyCustomAnimation() {
  if (!selectedClip.value) {
    uiStore.addToast('Please select a clip on the timeline first', 'warning', 1800)
    return
  }
  
  const clip = selectedClip.value
  const duration = Math.min(animDuration.value, clip.duration)
  const strength = animStrength.value
  const easing = animEasing.value
  const kfs = [...(clip.keyframes || [])]
  
  let filtered = []
  if (animType.value === 'drift') {
    filtered = kfs.filter(k => !['x', 'y'].includes(k.property))
    filtered.push(
      { id: crypto.randomUUID(), property: 'x', value: 0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'y', value: 0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'x', value: 50 * strength, time: duration / 2, easing },
      { id: crypto.randomUUID(), property: 'y', value: -30 * strength, time: duration / 2, easing },
      { id: crypto.randomUUID(), property: 'x', value: 0, time: duration, easing },
      { id: crypto.randomUUID(), property: 'y', value: 0, time: duration, easing }
    )
  } else if (animType.value === 'pulse') {
    filtered = kfs.filter(k => !['scaleX', 'scaleY'].includes(k.property))
    filtered.push(
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0 + 0.35 * strength, time: duration / 2, easing },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0 + 0.35 * strength, time: duration / 2, easing },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: duration, easing },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: duration, easing }
    )
  } else if (animType.value === 'spin') {
    filtered = kfs.filter(k => !['rotation'].includes(k.property))
    filtered.push(
      { id: crypto.randomUUID(), property: 'rotation', value: 0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'rotation', value: 360 * strength, time: duration, easing }
    )
  } else if (animType.value === 'bounce') {
    filtered = kfs.filter(k => !['scaleX', 'scaleY'].includes(k.property))
    filtered.push(
      { id: crypto.randomUUID(), property: 'scaleX', value: 0.0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'scaleY', value: 0.0, time: 0, easing },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.25 * strength, time: duration * 0.4, easing: 'ease-out' },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.25 * strength, time: duration * 0.4, easing: 'ease-out' },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: duration, easing: 'ease-in-out' },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: duration, easing: 'ease-in-out' }
    )
  }
  
  timelineStore.updateClip(clip.id, { keyframes: filtered })
  uiStore.addToast(`Applied custom ${animType.value} animation`, 'success', 1500)
}
</script>

<template>
  <div class="bg-panel border-l border-white/10 flex flex-col overflow-hidden flex-shrink-0">
    <!-- Creative Studio — only mounted in the Design workspace -->
    <template v-if="uiStore.activeWorkspace === 'design'">
      <div class="flex flex-col h-full">
        <div class="ins-identity shrink-0">
          <span class="w-[42px] h-[42px] rounded-md bg-surface-well border border-white/10 flex items-center justify-center text-accent shrink-0">
            <Wand2 :size="15" />
          </span>
          <div class="flex-1 min-w-0">
            <div class="ins-eyebrow">Creative studio</div>
            <div class="ins-title">Custom designer</div>
          </div>
        </div>

        <div class="ins-tabs shrink-0" role="tablist" aria-label="Creative studio tools">
          <button v-for="s in [{ id: 'shapes', label: 'Shapes' }, { id: 'animations', label: 'Animations' }]" :key="s.id"
            type="button" role="tab" class="ins-tab flex-1 px-2.5 text-center whitespace-nowrap" :class="designSubTab === s.id ? 'is-active' : ''"
            :aria-selected="designSubTab === s.id" @click="designSubTab = s.id">{{ s.label }}</button>
        </div>

        <div class="flex-1 overflow-y-auto ins-scroll">
          <template v-if="designSubTab === 'shapes'">
            <section class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Shape template</span></div>
              <select v-model="shapeType" aria-label="Shape template" class="ins-input font-sans">
                <option value="star">Star / sparkle</option>
                <option value="polygon">Polygon</option>
                <option value="bubble">Speech bubble</option>
              </select>
              <div class="ins-grid-2 mt-3">
                <div v-if="shapeType === 'star'" class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Points</span><span class="ins-num">{{ starPoints }}</span></div>
                  <input v-model.number="starPoints" type="range" min="3" max="15" step="1" class="ins-range" aria-label="Star points" />
                </div>
                <div v-if="shapeType === 'star'" class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Pointiness</span><span class="ins-num">{{ starInnerRadius }}</span></div>
                  <input v-model.number="starInnerRadius" type="range" min="5" max="40" step="1" class="ins-range" aria-label="Star pointiness" />
                </div>
                <div v-if="shapeType === 'polygon'" class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Sides</span><span class="ins-num">{{ polySides }}</span></div>
                  <input v-model.number="polySides" type="range" min="3" max="12" step="1" class="ins-range" aria-label="Polygon sides" />
                </div>
                <div v-if="shapeType === 'bubble'" class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Tail</span></div>
                  <select v-model="bubbleTailPosition" aria-label="Tail position" class="ins-input font-sans">
                    <option value="bottom-left">Bottom left</option>
                    <option value="bottom-right">Bottom right</option>
                  </select>
                </div>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Fill &amp; outline</span></div>
              <div class="ins-grid-2">
                <div class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Fill</span></div>
                  <input v-model="shapeColor" type="color" aria-label="Fill color" class="ins-swatch" />
                </div>
                <div class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Stroke</span></div>
                  <input v-model="shapeStrokeColor" type="color" aria-label="Stroke color" class="ins-swatch" />
                </div>
              </div>
              <div class="ins-field mt-3">
                <div class="ins-field-head"><span class="ins-label">Stroke width</span><span class="ins-num">{{ shapeStrokeWidth }}px</span></div>
                <input v-model.number="shapeStrokeWidth" type="range" min="0" max="12" step="1" class="ins-range" aria-label="Stroke width" />
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Vector preview</span>
                <span class="ins-eyebrow">SVG</span>
              </div>
              <div class="h-28 rounded-md border border-white/10 bg-surface-well flex items-center justify-center" v-html="customShapeSvg" />
            </section>

            <button type="button" @click="addCustomShape"
              class="w-full h-7 rounded-[6px] bg-accent text-surface-app text-[11px] font-semibold hover:bg-accent-hover transition-colors flex items-center justify-center gap-1.5">
              <Plus :size="12" /> Add shape to timeline
            </button>
          </template>

          <template v-else>
            <section class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Animation style</span></div>
              <select v-model="animType" aria-label="Animation style" class="ins-input font-sans">
                <option value="drift">Orbital drift</option>
                <option value="pulse">Heartbeat pulse</option>
                <option value="spin">Full spin</option>
                <option value="bounce">Elastic bounce</option>
              </select>
              <div class="ins-field mt-3">
                <div class="ins-field-head"><span class="ins-label">Duration</span><span class="ins-num">{{ animDuration.toFixed(1) }}s</span></div>
                <input v-model.number="animDuration" type="range" min="0.5" max="8" step="0.1" class="ins-range" aria-label="Animation duration" />
              </div>
              <div class="ins-field mt-3">
                <div class="ins-field-head"><span class="ins-label">Strength</span><span class="ins-num">{{ animStrength.toFixed(1) }}x</span></div>
                <input v-model.number="animStrength" type="range" min="0.2" max="2.5" step="0.1" class="ins-range" aria-label="Animation strength" />
              </div>
              <div class="ins-field mt-3">
                <div class="ins-field-head"><span class="ins-label">Easing</span></div>
                <select v-model="animEasing" aria-label="Easing" class="ins-input font-sans">
                  <option value="linear">Linear</option>
                  <option value="ease-out">Ease out</option>
                  <option value="ease-in-out">Ease in / out</option>
                </select>
              </div>
            </section>
            <div class="ins-hint mb-3">Applies keyframes to the selected clip on the timeline.</div>
            <button type="button" @click="applyCustomAnimation"
              class="w-full h-7 rounded-md border border-accent/40 bg-accent/10 text-accent text-[11px] font-medium hover:bg-accent/15 transition-colors flex items-center justify-center gap-1.5">
              <Wand2 :size="12" /> Apply animation to selection
            </button>
          </template>
        </div>
      </div>
    </template>

    <!-- Editor / Color / Audio inspectors -->
    <template v-else>
      <div v-if="!hasSelection" class="flex-1 flex flex-col items-center justify-center gap-3 px-6 text-center">
        <div class="p-3 rounded-md border border-white/10 bg-surface-well flex items-center justify-center text-ink-faint">
          <component :is="uiStore.activeWorkspace === 'color' ? Palette : uiStore.activeWorkspace === 'audio' ? Headphones : ChevronRight" :size="16" />
        </div>
        <div>
          <div class="text-[11px] text-ink-dim mb-1">
            <template v-if="uiStore.activeWorkspace === 'color'">Select a video or text clip to grade it.</template>
            <template v-else-if="uiStore.activeWorkspace === 'audio'">Select an audio or video clip to adjust its sound.</template>
            <template v-else>Select a clip on the timeline to inspect it.</template>
          </div>
          <div class="ins-hint">Changes apply to the clip you select.</div>
        </div>
        <div class="flex items-center gap-2">
          <span class="ins-kbd">Click</span><span class="ins-hint">a clip</span>
          <span class="ins-kbd ml-2">Space</span><span class="ins-hint">to preview</span>
        </div>
      </div>

      <div v-else class="flex flex-col h-full">
        <!-- Selected clip identity -->
        <div class="ins-identity shrink-0">
          <img v-if="asset?.thumbnail" class="ins-thumb" :src="`data:image/jpeg;base64,${asset.thumbnail}`" alt="" />
          <div v-else class="ins-thumb flex items-center justify-center text-accent">
            <component :is="isText ? Type : isAudio ? Music : isSticker ? Smile : FilmIcon" :size="16" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="ins-eyebrow truncate">{{ asset?.type || (isText ? 'Text' : isSticker ? 'Sticker' : 'Clip') }}</div>
            <div class="ins-title truncate">{{ isText ? selectedClip.textProps.text : fileName(asset?.path || '') }}</div>
            <div class="ins-sub flex items-center gap-1.5 min-w-0">
              <span class="font-jetbrains-mono tabular-nums">{{ (selectedClip.duration || 0).toFixed(2) }}s</span>
              <span aria-hidden="true">·</span>
              <span class="font-jetbrains-mono tabular-nums truncate">{{ asset?.width && asset?.height ? `${asset.width}×${asset.height}` : 'media' }}</span>
            </div>
          </div>
          <div class="ins-row shrink-0">
            <button type="button" class="ins-icon-btn" @click="duplicateSelected" title="Duplicate clip" aria-label="Duplicate clip"><Copy :size="13" /></button>
            <button type="button" class="ins-icon-btn hover:!text-danger" @click="deleteSelected" title="Delete clip" aria-label="Delete clip"><Trash2 :size="13" /></button>
          </div>
        </div>

        <div class="ins-tabs shrink-0" role="tablist" aria-label="Inspector sections">
          <button v-for="s in tabs" :key="s.id" type="button" role="tab"
            class="ins-tab flex-1 px-2.5 text-center whitespace-nowrap" :class="activeTab === s.id ? 'is-active' : ''"
            :aria-selected="activeTab === s.id" @click="activeTab = s.id">{{ s.label }}</button>
        </div>

        <div v-if="activeTab === 'edit'" class="sticky top-0 z-10 flex gap-1 overflow-x-auto px-3 py-1.5 bg-surface-panel/95 backdrop-blur-sm border-b border-white/10">
          <button v-for="s in editSections" :key="s.id" type="button" class="ins-chip !px-2 !py-0.5 text-[9px]" @click="scrollTo(s.id)">{{ s.label }}</button>
        </div>

        <div class="flex-1 overflow-y-auto ins-scroll">
          <!-- ============ EDIT ============ -->
          <template v-if="activeTab === 'edit'">
            <!-- Audio has no spatial transform; skip the card instead of
                 showing controls that cannot affect the clip. -->
            <section id="ins-transform" v-if="!isAudio" class="ins-card scroll-mt-2">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Transform</span><span class="ins-eyebrow">px</span></div>
                <div class="ins-row">
                  <button type="button" class="ins-chip flex items-center gap-1" @click="showEasingDialog = true" title="Keyframe curve editor"><Activity :size="10" /> Curves</button>
                  <button type="button" class="ins-icon-btn" @click="resetTransform" title="Reset transform" aria-label="Reset transform"><RotateCcw :size="11" /></button>
                </div>
              </div>
              <div class="ins-grid-2">
                <div v-for="f in [{ k: 'x', l: 'Position X', d: 0 }, { k: 'y', l: 'Position Y', d: 0 }, { k: 'scaleX', l: 'Scale W', d: 1 }, { k: 'scaleY', l: 'Scale H', d: 1 }]" :key="f.k" class="ins-field">
                  <div class="ins-field-head">
                    <span class="ins-label">{{ f.l }}</span>
                    <button type="button" class="ins-icon-btn" :class="hasKeyframe(f.k) ? 'is-active' : ''" :title="`Keyframe ${f.l}`" :aria-label="`Keyframe ${f.l}`" @click="toggleKeyframe(f.k, getPropValue(f.k, f.d))">
                      <Diamond :size="10" :fill="hasKeyframe(f.k) ? 'currentColor' : 'none'" />
                    </button>
                  </div>
                  <input type="number" class="ins-input" :step="f.k.startsWith('scale') ? 0.1 : 1" :value="getPropValue(f.k, f.d)" :aria-label="f.l" @input="(e) => setTransform(f.k, parseFloat(e.target.value) || f.d)" />
                </div>
              </div>
              <div class="ins-field mt-3">
                <div class="ins-field-head">
                  <span class="ins-label">Rotation</span>
                  <span class="ins-num">{{ Math.round(getPropValue('rotation', 0)) }}°</span>
                  <button type="button" class="ins-icon-btn" :class="hasKeyframe('rotation') ? 'is-active' : ''" title="Keyframe rotation" aria-label="Keyframe rotation" @click="toggleKeyframe('rotation', getPropValue('rotation', 0))">
                    <Diamond :size="10" :fill="hasKeyframe('rotation') ? 'currentColor' : 'none'" />
                  </button>
                </div>
                <div class="ins-row">
                  <input type="range" min="-180" max="180" step="1" class="ins-range flex-1" :value="getPropValue('rotation', 0)" aria-label="Rotation" @input="(e) => setTransform('rotation', parseFloat(e.target.value))" />
                  <input type="number" class="ins-input w-[58px]" :value="getPropValue('rotation', 0)" aria-label="Rotation value" @input="(e) => setTransform('rotation', parseFloat(e.target.value) || 0)" />
                </div>
              </div>
              <div class="ins-row mt-3">
                <button type="button" class="ins-chip flex-1" :class="selectedClip.transform?.flipH ? 'is-active' : ''" :aria-pressed="!!selectedClip.transform?.flipH" @click="setTransform('flipH', !selectedClip.transform?.flipH)">Flip H</button>
                <button type="button" class="ins-chip flex-1" :class="selectedClip.transform?.flipV ? 'is-active' : ''" :aria-pressed="!!selectedClip.transform?.flipV" @click="setTransform('flipV', !selectedClip.transform?.flipV)">Flip V</button>
              </div>
            </section>

            <section id="ins-crop" v-if="isVideo || isImage" class="ins-card scroll-mt-2">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Crop</span><span class="ins-eyebrow">{{ sourceDims.w ? `${sourceDims.w}×${sourceDims.h}` : 'source' }}</span></div>
                <button type="button" class="ins-icon-btn" @click="resetCrop" title="Reset crop" aria-label="Reset crop"><RotateCcw :size="11" /></button>
              </div>
              <div class="ins-hint mb-2">{{ uiStore.cropMode ? 'Drag the handles on the preview · Esc to finish' : 'Click the preview to crop visually, or enter values below.' }}</div>
              <div class="ins-grid-2">
                <div v-for="f in [{ k: 'cropX', l: 'X' }, { k: 'cropY', l: 'Y' }, { k: 'cropW', l: 'Width' }, { k: 'cropH', l: 'Height' }]" :key="f.k" class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">{{ f.l }}</span></div>
                  <input type="number" min="0" class="ins-input" :value="getPropValue(f.k, 0)" :aria-label="`Crop ${f.l}`" @input="(e) => setCrop(f.k, Math.max(0, parseFloat(e.target.value) || 0))" />
                </div>
              </div>
              <div class="ins-row mt-3 flex-wrap">
                <button v-for="p in cropPresets" :key="p.label" type="button" class="ins-chip" @click="applyCropPreset(p.ratio)">{{ p.label }}</button>
              </div>
            </section>

            <StickerInspector v-if="isSticker" />

            <section id="ins-loop" v-if="isVideo || isImage" class="ins-card scroll-mt-2">
              <div class="ins-row justify-between">
                <div><div class="ins-label">Loop media</div><div class="ins-hint mt-0.5">Repeat the source for the full clip duration.</div></div>
                <button type="button" class="ins-switch hover:border-white/25" :class="selectedClip.loop ? 'is-on' : ''" role="switch" :aria-checked="!!selectedClip.loop" aria-label="Loop media" @click="updateClipField('loop', !selectedClip.loop)" />
              </div>
            </section>

            <section id="ins-color" v-if="isVideo || isText" class="ins-card scroll-mt-2">
              <div class="ins-card-head">
                <span class="ins-card-title">Quick color</span>
                <button type="button" class="ins-icon-btn" @click="resetColor" title="Reset color" aria-label="Reset color"><RotateCcw :size="11" /></button>
              </div>
              <div v-for="k in [['brightness', -100, 100], ['contrast', -100, 100], ['saturation', -100, 100]]" :key="k[0]" class="ins-field mb-2">
                <div class="ins-field-head"><span class="ins-label capitalize">{{ k[0] }}</span><span class="ins-num">{{ (selectedClip.color[k[0]] ?? 0) }}</span></div>
                <input type="range" class="ins-range" :min="k[1]" :max="k[2]" :value="(selectedClip.color[k[0]] ?? 0)" :aria-label="k[0]" @input="(e) => setColor(k[0], parseInt(e.target.value))" />
              </div>
            </section>

            <section id="ins-volume" v-if="isVideo || isAudio" class="ins-card scroll-mt-2">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Volume</span><span class="ins-eyebrow">%</span></div>
                <div class="ins-row">
                  <button type="button" class="ins-icon-btn" :class="hasKeyframe('volume') ? 'is-active' : ''" title="Keyframe volume" aria-label="Keyframe volume" @click="toggleKeyframe('volume', getPropValue('volume', 1))"><Diamond :size="10" :fill="hasKeyframe('volume') ? 'currentColor' : 'none'" /></button>
                  <button type="button" class="ins-icon-btn" @click="resetVolume" title="Reset volume" aria-label="Reset volume"><RotateCcw :size="11" /></button>
                </div>
              </div>
              <div class="ins-row">
                <input type="range" min="0" max="2" step="0.01" class="ins-range flex-1" :value="getPropValue('volume', 1)" aria-label="Volume" @input="(e) => updateClipField('volume', parseFloat(e.target.value))" />
                <input type="number" class="ins-input w-[58px]" :value="Math.round(getPropValue('volume', 1) * 100)" min="0" max="200" aria-label="Volume percent" @input="(e) => updateClipField('volume', Math.max(0, Math.min(2, (parseFloat(e.target.value) || 0) / 100)))" />
              </div>
            </section>

            <section id="ins-speed" class="ins-card scroll-mt-2">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Speed</span><span class="ins-eyebrow">×</span></div>
                <button type="button" class="ins-icon-btn" @click="resetSpeed" title="Reset speed" aria-label="Reset speed"><RotateCcw :size="11" /></button>
              </div>
              <div class="ins-row">
                <input type="range" min="0.1" max="4" step="0.1" class="ins-range flex-1" :value="selectedClip.speed" aria-label="Speed" @input="(e) => updateClipField('speed', parseFloat(e.target.value))" />
                <input type="number" class="ins-input w-[58px]" :value="selectedClip.speed" min="0.1" step="0.1" aria-label="Speed value" @input="(e) => updateClipField('speed', parseFloat(e.target.value) || 1)" />
              </div>
              <div class="ins-row mt-3 flex-wrap">
                <button v-for="sp in [0.25, 0.5, 1, 1.5, 2, 4]" :key="sp" type="button" class="ins-chip" :class="selectedClip.speed === sp ? 'is-active' : ''" :aria-pressed="selectedClip.speed === sp" @click="updateClipField('speed', sp)">{{ sp }}×</button>
              </div>
            </section>

            <section id="ins-opacity" v-if="!isAudio" class="ins-card scroll-mt-2">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Opacity</span><span class="ins-eyebrow">%</span></div>
                <div class="ins-row">
                  <button type="button" class="ins-icon-btn" :class="hasKeyframe('opacity') ? 'is-active' : ''" title="Keyframe opacity" aria-label="Keyframe opacity" @click="toggleKeyframe('opacity', getPropValue('opacity', 1))"><Diamond :size="10" :fill="hasKeyframe('opacity') ? 'currentColor' : 'none'" /></button>
                  <button type="button" class="ins-icon-btn" @click="resetOpacity" title="Reset opacity" aria-label="Reset opacity"><RotateCcw :size="11" /></button>
                </div>
              </div>
              <div class="ins-row">
                <input type="range" min="0" max="1" step="0.01" class="ins-range flex-1" :value="getPropValue('opacity', 1)" aria-label="Opacity" @input="(e) => updateClipField('opacity', parseFloat(e.target.value))" />
                <input type="number" class="ins-input w-[58px]" :value="Math.round(getPropValue('opacity', 1) * 100)" min="0" max="100" aria-label="Opacity percent" @input="(e) => updateClipField('opacity', Math.max(0, Math.min(1, (parseFloat(e.target.value) || 0) / 100)))" />
              </div>
            </section>
          </template>

          <!-- ============ COLOR ============ -->
          <template v-if="activeTab === 'color'">
            <ColorInspector />

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Primary adjustments</span>
                <button type="button" class="ins-icon-btn" @click="resetColor" title="Reset all color" aria-label="Reset all color"><RotateCcw :size="11" /></button>
              </div>
              <div v-for="k in [
                ['brightness', -100, 100], ['contrast', -100, 100], ['saturation', -100, 100], ['hue', -180, 180],
                ['temp', -100, 100], ['tint', -100, 100], ['highlights', -100, 100], ['shadows', -100, 100],
                ['sharpness', 0, 100], ['vignette', 0, 100], ['grain', 0, 100], ['blur', 0, 20]
              ]" :key="k[0]" class="ins-field mb-2">
                <div class="ins-field-head"><span class="ins-label capitalize">{{ k[0] }}</span><span class="ins-num">{{ (selectedClip.color[k[0]] ?? 0) }}</span></div>
                <input type="range" class="ins-range" :min="k[1]" :max="k[2]" :value="(selectedClip.color[k[0]] ?? 0)" :aria-label="k[0]" @input="(e) => setColor(k[0], parseInt(e.target.value))" />
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Color wheels</span>
                <button type="button" class="ins-icon-btn" @click="resetColorWheels" title="Reset wheels" aria-label="Reset color wheels"><RotateCcw :size="11" /></button>
              </div>
              <div v-for="wheel in ['lift', 'gamma', 'gain']" :key="wheel" class="mb-3">
                <div class="ins-eyebrow mb-2">{{ wheel }}</div>
                <div class="ins-grid-3">
                  <div v-for="(ch, i) in ['R', 'G', 'B']" :key="ch" class="ins-field">
                    <div class="ins-field-head"><span class="ins-label" :class="i === 0 ? 'text-danger' : i === 1 ? 'text-success' : 'text-blue-400'">{{ ch }}</span><span class="ins-num">{{ (selectedClip.color[wheel + ch] ?? 0) }}</span></div>
                    <input type="range" class="ins-range" :class="['is-r', 'is-g', 'is-b'][i]" min="-100" max="100" :value="(selectedClip.color[wheel + ch] ?? 0)" :aria-label="`${wheel} ${ch}`" @input="(e) => setColor(wheel + ch, parseInt(e.target.value))" />
                  </div>
                </div>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Filter presets</span><span class="ins-eyebrow">{{ filterPresets.length }}</span></div>
              <div class="grid grid-cols-3 gap-2">
                <button v-for="p in filterPresets" :key="p.name" type="button" class="ins-preset flex items-center justify-center"
                  :style="{ background: 'linear-gradient(135deg, ' + (((p.color.temp || 0) > 0 ? '#F59E0B' : (p.color.temp || 0) < 0 ? '#3B82F6' : '#888')) + ', ' + (((p.color.saturation || 0) < -50 ? '#888' : (p.color.saturation || 0) > 50 ? '#EC4899' : '#00D4FF')) + ')' }"
                  @click="applyPreset(p)" :title="p.name"><span class="bg-surface-app/75 px-1 rounded">{{ p.name }}</span></button>
              </div>
            </section>
          </template>

          <!-- ============ AUDIO ============ -->
          <template v-if="activeTab === 'audio'">
            <section class="ins-card">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Volume</span><span class="ins-eyebrow">%</span></div>
                <div class="ins-row">
                  <button type="button" class="ins-icon-btn" :class="hasKeyframe('volume') ? 'is-active' : ''" title="Keyframe volume" aria-label="Keyframe volume" @click="toggleKeyframe('volume', getPropValue('volume', 1))"><Diamond :size="10" :fill="hasKeyframe('volume') ? 'currentColor' : 'none'" /></button>
                  <button type="button" class="ins-icon-btn" @click="resetVolume" title="Reset volume" aria-label="Reset volume"><RotateCcw :size="11" /></button>
                </div>
              </div>
              <div class="ins-row">
                <input type="range" min="0" max="2" step="0.01" class="ins-range flex-1" :value="getPropValue('volume', 1)" aria-label="Volume" @input="(e) => updateClipField('volume', parseFloat(e.target.value))" />
                <input type="number" class="ins-input w-[64px]" :value="Math.round(getPropValue('volume', 1) * 100)" min="0" max="200" aria-label="Volume percent" @input="(e) => updateClipField('volume', Math.max(0, Math.min(2, (parseFloat(e.target.value) || 0) / 100)))" />
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <div class="ins-row gap-2"><span class="ins-card-title">Playback speed</span><span class="ins-eyebrow">×</span></div>
                <button type="button" class="ins-icon-btn" @click="resetSpeed" title="Reset speed" aria-label="Reset speed"><RotateCcw :size="11" /></button>
              </div>
              <div class="ins-row">
                <input type="range" min="0.1" max="4" step="0.1" class="ins-range flex-1" :value="selectedClip.speed" aria-label="Playback speed" @input="(e) => updateClipField('speed', parseFloat(e.target.value))" />
                <input type="number" class="ins-input w-[64px]" :value="selectedClip.speed" min="0.1" step="0.1" aria-label="Speed value" @input="(e) => updateClipField('speed', parseFloat(e.target.value) || 1)" />
              </div>
              <div class="ins-row mt-3 flex-wrap">
                <button v-for="sp in [0.25, 0.5, 1, 1.5, 2, 4]" :key="sp" type="button" class="ins-chip" :class="selectedClip.speed === sp ? 'is-active' : ''" :aria-pressed="selectedClip.speed === sp" @click="updateClipField('speed', sp)">{{ sp }}×</button>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-row justify-between mb-3">
                <div><div class="ins-label">Loudness normalization</div><div class="ins-hint mt-0.5">EBU R128 · I −16 · TP −1.5 · LRA 11</div></div>
                <button type="button" class="ins-switch hover:border-white/25" :class="selectedClip.normalize ? 'is-on' : ''" role="switch" :aria-checked="!!selectedClip.normalize" aria-label="Loudness normalization" @click="updateClipField('normalize', !selectedClip.normalize)" />
              </div>
              <div class="ins-row justify-between">
                <div><div class="ins-label">Noise reduction</div><div class="ins-hint mt-0.5">FFT based · afftdn nf=−25</div></div>
                <button type="button" class="ins-switch hover:border-white/25" :class="selectedClip.noiseReduction ? 'is-on' : ''" role="switch" :aria-checked="!!selectedClip.noiseReduction" aria-label="Noise reduction" @click="updateClipField('noiseReduction', !selectedClip.noiseReduction)" />
              </div>
            </section>

            <section v-if="asset && asset.waveform && asset.waveform.length" class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Waveform</span><span class="ins-eyebrow">{{ asset.waveform.length }} samples</span></div>
              <div class="ins-meter flex items-center gap-px">
                <div v-for="(v, i) in asset.waveform" :key="i" class="flex-1 bg-accent/60 rounded" :style="{ height: Math.max(2, Math.abs(v) * 100) + '%' }" />
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Fade</span>
                <button type="button" class="ins-icon-btn" @click="resetFade" title="Reset fade" aria-label="Reset fade"><RotateCcw :size="11" /></button>
              </div>
              <div class="ins-grid-2">
                <div class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Fade in (s)</span></div>
                  <input type="number" min="0" max="10" step="0.1" class="ins-input" :value="selectedClip.transition?.duration || 0" aria-label="Fade in duration" @input="(e) => updateClipField('transition', { type: 'fade', duration: parseFloat(e.target.value) || 0 })" />
                </div>
                <div class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">Type</span></div>
                  <select class="ins-input font-sans" :value="selectedClip.transition?.type || 'none'" aria-label="Fade type" @change="(e) => updateClipField('transition', { type: e.target.value, duration: selectedClip.transition?.duration || 0.5 })">
                    <option value="none">None</option><option value="fade">Fade</option><option value="dissolve">Dissolve</option>
                    <option value="wipeleft">Wipe left</option><option value="wiperight">Wipe right</option>
                  </select>
                </div>
              </div>
            </section>
          </template>

          <!-- ============ TEXT ============ -->
          <template v-if="activeTab === 'text' && isText">
            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Content</span>
                <button type="button" class="ins-icon-btn" :class="showEmoji ? 'is-active' : ''" @click="showEmoji = !showEmoji" title="Insert emoji" aria-label="Insert emoji"><Smile :size="13" /></button>
              </div>
              <textarea ref="textAreaRef" rows="3" class="ins-input !h-auto py-2 resize-none font-sans" :value="selectedClip.textProps.text" aria-label="Text content" @input="(e) => setTextProp('text', e.target.value)" />
              <div v-if="showEmoji" class="mt-2 grid grid-cols-8 gap-1 rounded-md border border-white/10 bg-surface-well p-2">
                <button v-for="(em, i) in commonEmojis" :key="i" type="button" class="text-base leading-none py-1 rounded hover:bg-accent/15 transition-colors" @click="insertEmoji(em)">{{ em }}</button>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Type</span><span class="ins-eyebrow">font</span></div>
              <select class="ins-input font-sans" :value="selectedClip.textProps.fontFamily" aria-label="Font family" @change="(e) => setTextProp('fontFamily', e.target.value)">
                <option v-if="fontsLoading" value="" disabled>Loading fonts…</option>
                <option v-if="fontsError" value="" disabled>Fonts unavailable</option>
                <option v-for="f in fontOptions" :key="f.path" :value="f.path">{{ f.family }}<template v-if="f.style"> ({{ f.style }})</template></option>
              </select>
              <div class="ins-field mt-3">
                <div class="ins-field-head"><span class="ins-label">Size</span><span class="ins-num">{{ selectedClip.textProps.fontSize }}px</span></div>
                <input type="range" min="8" max="300" class="ins-range" :value="selectedClip.textProps.fontSize" aria-label="Font size" @input="(e) => setTextProp('fontSize', parseInt(e.target.value))" />
              </div>
              <div class="ins-field mt-3">
                <div class="ins-field-head"><span class="ins-label">Color</span></div>
                <div class="ins-row">
                  <input type="color" class="ins-swatch w-10 flex-shrink-0" :value="selectedClip.textProps.color || '#FFFFFF'" aria-label="Text color" @input="(e) => setTextProp('color', e.target.value)" />
                  <input type="text" class="ins-input flex-1" :value="selectedClip.textProps.color || '#FFFFFF'" aria-label="Text color value" @input="(e) => setTextProp('color', e.target.value)" />
                </div>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head"><span class="ins-card-title">Style</span></div>
              <div class="ins-row flex-wrap">
                <button v-for="s in [{ k: 'bold', l: 'B', class: 'font-bold' }, { k: 'italic', l: 'I', class: 'italic' }, { k: 'underline', l: 'U', class: 'underline' }]" :key="s.k" type="button" class="ins-chip min-w-[30px]" :class="[s.class, selectedClip.textProps[s.k] ? 'is-active' : '']" :aria-pressed="!!selectedClip.textProps[s.k]" :aria-label="s.k" @click="setTextProp(s.k, !selectedClip.textProps[s.k])">{{ s.l }}</button>
                <span class="w-px h-5 bg-white/10 mx-1" />
                <button v-for="a in ['left', 'center', 'right']" :key="a" type="button" class="ins-chip capitalize" :class="selectedClip.textProps.align === a ? 'is-active' : ''" :aria-pressed="selectedClip.textProps.align === a" @click="setTextProp('align', a)">{{ a }}</button>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Stroke</span>
                <button type="button" class="ins-icon-btn" @click="resetTextStroke" title="Reset stroke" aria-label="Reset stroke"><RotateCcw :size="11" /></button>
              </div>
              <div class="ins-grid-2">
                <div class="ins-field"><div class="ins-field-head"><span class="ins-label">Width</span></div><input type="number" min="0" max="20" class="ins-input" :value="selectedClip.textProps.strokeWidth" aria-label="Stroke width" @input="(e) => setTextProp('strokeWidth', parseInt(e.target.value) || 0)" /></div>
                <div class="ins-field"><div class="ins-field-head"><span class="ins-label">Color</span></div><input type="color" class="ins-swatch" :value="selectedClip.textProps.strokeColor || '#000000'" aria-label="Stroke color" @input="(e) => setTextProp('strokeColor', e.target.value)" /></div>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Shadow</span>
                <button type="button" class="ins-icon-btn" @click="resetTextShadow" title="Reset shadow" aria-label="Reset shadow"><RotateCcw :size="11" /></button>
              </div>
              <div class="ins-grid-3">
                <div v-for="f in [{ k: 'shadowBlur', l: 'Blur' }, { k: 'shadowOffsetX', l: 'X' }, { k: 'shadowOffsetY', l: 'Y' }]" :key="f.k" class="ins-field">
                  <div class="ins-field-head"><span class="ins-label">{{ f.l }}</span></div>
                  <input type="number" class="ins-input" :value="selectedClip.textProps[f.k]" :aria-label="`Shadow ${f.l}`" @input="(e) => setTextProp(f.k, parseInt(e.target.value) || 0)" />
                </div>
              </div>
            </section>

            <section class="ins-card">
              <div class="ins-card-head">
                <span class="ins-card-title">Animation</span>
                <button type="button" class="ins-icon-btn" @click="setTextProp('animation', '')" title="Reset animation" aria-label="Reset animation"><RotateCcw :size="11" /></button>
              </div>
              <select class="ins-input font-sans" :value="selectedClip.textProps?.animation || ''" aria-label="Text animation" @change="(e) => setTextProp('animation', e.target.value)">
                <option value="">None</option><option value="fade_in">Fade in</option><option value="fade_out">Fade out</option>
                <option value="typewriter">Typewriter</option><option value="slide_left">Slide from left</option>
                <option value="slide_right">Slide from right</option><option value="slide_top">Slide from top</option>
                <option value="slide_bottom">Slide from bottom</option><option value="bounce">Bounce</option>
                <option value="pop">Pop</option><option value="zoom_in">Zoom in</option><option value="wipe">Wipe</option>
              </select>
              <div class="ins-field mt-3" :class="{ 'opacity-40 pointer-events-none': !selectedClip.textProps?.animation }">
                <div class="ins-field-head"><span class="ins-label">Duration</span><span class="ins-num">{{ (selectedClip.textProps?.animationDuration || 0.5).toFixed(1) }}s</span></div>
                <input type="range" min="0.1" max="2" step="0.1" class="ins-range" :value="selectedClip.textProps?.animationDuration || 0.5" :disabled="!selectedClip.textProps?.animation" aria-label="Animation duration" @input="(e) => setTextProp('animationDuration', parseFloat(e.target.value))" />
              </div>
            </section>
          </template>
        </div>
      </div>
    </template>

    <KeyframeEasingDialog :isOpen="showEasingDialog" @close="showEasingDialog = false" />
  </div>
</template>
