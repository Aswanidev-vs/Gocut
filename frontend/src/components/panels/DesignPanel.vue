<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useTimelineStore, getInterpolatedProperty } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { useUiStore } from '../../stores/uiStore'
import {
  Sparkles, Move3D, Type, Layers, Palette, Wand2, Plus, Trash2, Key, Info, HelpCircle, Compass, Sliders, Settings
} from 'lucide-vue-next'

const timelineStore = useTimelineStore()
const projectStore = useProjectStore()
const uiStore = useUiStore()

const activeSection = ref('node_props') // node_props, presets, shapes, keyframes
const selectedProperty = ref('x') // x, y, scaleX, scaleY, rotation, opacity

// Shapes configuration
const shapeColor = ref('#ffffff')
const shapeStrokeColor = ref('#000000')
const shapeStrokeWidth = ref(3)

// Custom SVG path
const customPath = ref('M 50 10 L 90 90 L 10 90 Z')

// Selected Fusion node properties
const activeNode = ref({ id: 'transform', label: 'Transform1', type: 'transform' })

// Listen to select node events from Node Graph
function handleNodeSelect(e) {
  activeNode.value = e.detail
  activeSection.value = 'node_props'
}

onMounted(() => {
  window.addEventListener('fusion:select-node', handleNodeSelect)
})

onUnmounted(() => {
  window.removeEventListener('fusion:select-node', handleNodeSelect)
})

// Presets mapping
const kits = [
  { id: 'node_props', label: 'Inspector', hint: 'Selected Node properties' },
  { id: 'presets', label: 'Presets', hint: 'Animation & Text FX presets' },
  { id: 'shapes', label: 'Shapes', hint: 'Speech bubbles & shapes' },
  { id: 'keyframes', label: 'Keyframes', hint: 'Curve & graph editor' },
]

const selectedClip = computed(() => {
  if (timelineStore.selectedClips.length > 0) {
    return timelineStore.selectedClips[0]
  }
  return null
})

const isText = computed(() => !!selectedClip.value?.textProps)

const presetAnimations = [
  { id: 'slide_in', name: 'Slide In', desc: 'Smooth horizontal entrance', type: 'motion' },
  { id: 'zoom_pulse', name: 'Zoom Pulse', desc: 'Continuous scaling heartbeat pulse', type: 'motion' },
  { id: 'orbit_drift', name: 'Orbit Drift', desc: 'Gentle orbital circular movement', type: 'motion' },
  { id: 'bounce_pop', name: 'Bounce Pop', desc: 'Elastic scale pop entrance', type: 'motion' },
  { id: 'spin_in', name: 'Spin In', desc: 'Rotational scale build-up', type: 'motion' },
  
  { id: 'glow_shimmer', name: 'Glow Shimmer', desc: 'Pulsing text glow shadow effect', type: 'text' },
  { id: 'typewriter', name: 'Typewriter', desc: 'Animated text content revelation', type: 'text' },
]

const presetShapes = [
  {
    id: 'speech_round',
    name: 'Round Bubble',
    desc: 'Classic manga dialogue bubble',
    svg: (fill, stroke, sw) => `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 50 10 C 25 10, 10 25, 10 45 C 10 57, 18 68, 30 74 L 25 90 L 45 82 C 47 82, 48 82, 50 82 C 75 82, 90 67, 90 45 C 90 25, 75 10, 50 10 Z" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  },
  {
    id: 'speech_spiky',
    name: 'Spiky Bubble',
    desc: 'Manga scream / shout bubble',
    svg: (fill, stroke, sw) => `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 50 10 L 57 25 L 72 17 L 70 33 L 86 31 L 78 45 L 92 52 L 77 59 L 85 73 L 69 70 L 68 87 L 55 77 L 45 89 L 42 74 L 27 82 L 30 66 L 14 68 L 24 54 L 10 45 L 25 38 L 18 23 L 33 28 L 35 11 Z" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  },
  {
    id: 'explosion_pow',
    name: 'Action Spark',
    desc: 'Retro comic action backdrop',
    svg: (fill, stroke, sw) => `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 50 15 L 58 32 L 75 25 L 70 42 L 88 45 L 73 55 L 80 73 L 65 68 L 58 85 L 48 70 L 35 82 L 33 65 L 15 70 L 26 55 L 12 43 L 28 38 L 25 20 L 40 30 Z" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  },
  {
    id: 'manga_lines',
    name: 'Action Lines',
    desc: 'Speed lines for dynamic focus',
    svg: (fill, stroke, sw) => `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 0 0 L 10 100 M 15 0 L 20 100 M 35 0 L 30 100 M 50 0 L 52 100 M 65 0 L 60 100 M 80 0 L 85 100 M 95 0 L 100 100" fill="none" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  },
  {
    id: 'star',
    name: 'Magic Star',
    desc: '5-point vector star shape',
    svg: (fill, stroke, sw) => `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 50 5 L 63 35 L 95 38 L 70 60 L 78 92 L 50 75 L 22 92 L 30 60 L 5 38 L 37 35 Z" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  },
  {
    id: 'heart',
    name: 'Romantic Heart',
    desc: 'Perfect romantic heart shape',
    svg: (fill, stroke, sw) => `<svg viewBox="0 0 100 100" width="100" height="100"><path d="M 50 85 C 50 85, 15 55, 15 32 C 15 17, 27 10, 40 10 C 47 10, 49 14, 50 15 C 51 14, 53 10, 60 10 C 73 10, 85 17, 85 32 C 85 55, 50 85, 50 85 Z" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/></svg>`
  }
]

// Add Shape to Timeline
function addShapeToTimeline(shape) {
  const svgContent = shape.svg(shapeColor.value, shapeStrokeColor.value, shapeStrokeWidth.value)
  timelineStore.addClip({
    trackType: 'sticker',
    startTime: timelineStore.currentTime,
    duration: 3.0,
    stickerProps: {
      svg: svgContent,
      width: 1.0,
      rotation: 0
    }
  })
  uiStore.addToast(`Added ${shape.name} shape to timeline`, 'success', 1500)
}

// Apply Animation Preset
function applyAnimationPreset(preset) {
  if (!selectedClip.value) {
    uiStore.addToast('Please select a clip on the timeline first', 'warning', 1800)
    return
  }

  const duration = selectedClip.value.duration
  const currentKfs = [...(selectedClip.value.keyframes || [])]

  // Clear existing keyframes for target properties
  let filteredKfs = []
  if (preset.type === 'motion') {
    filteredKfs = currentKfs.filter(k => !['x', 'y', 'scaleX', 'scaleY', 'rotation', 'opacity'].includes(k.property))
  }

  const newKfs = []

  if (preset.id === 'slide_in') {
    newKfs.push(
      { id: crypto.randomUUID(), property: 'x', value: -800, time: 0, easing: 'ease-out' },
      { id: crypto.randomUUID(), property: 'x', value: 0, time: 0.5, easing: 'ease-out' }
    )
  } else if (preset.id === 'zoom_pulse') {
    newKfs.push(
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: 0 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: 0 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.25, time: duration / 4 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.25, time: duration / 4 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: duration / 2 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: duration / 2 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.25, time: (3 * duration) / 4 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.25, time: (3 * duration) / 4 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: duration },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: duration }
    )
  } else if (preset.id === 'orbit_drift') {
    newKfs.push(
      { id: crypto.randomUUID(), property: 'x', value: 0, time: 0 },
      { id: crypto.randomUUID(), property: 'y', value: 0, time: 0 },
      { id: crypto.randomUUID(), property: 'x', value: 50, time: duration / 3 },
      { id: crypto.randomUUID(), property: 'y', value: 20, time: duration / 3 },
      { id: crypto.randomUUID(), property: 'x', value: -40, time: (2 * duration) / 3 },
      { id: crypto.randomUUID(), property: 'y', value: -30, time: (2 * duration) / 3 },
      { id: crypto.randomUUID(), property: 'x', value: 0, time: duration },
      { id: crypto.randomUUID(), property: 'y', value: 0, time: duration }
    )
  } else if (preset.id === 'bounce_pop') {
    newKfs.push(
      { id: crypto.randomUUID(), property: 'scaleX', value: 0.0, time: 0 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 0.0, time: 0 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.25, time: 0.3 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.25, time: 0.3 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 0.95, time: 0.45 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 0.95, time: 0.45 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: 0.6 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: 0.6 }
    )
  } else if (preset.id === 'spin_in') {
    newKfs.push(
      { id: crypto.randomUUID(), property: 'rotation', value: -180, time: 0 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 0.0, time: 0 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 0.0, time: 0 },
      { id: crypto.randomUUID(), property: 'rotation', value: 0, time: 0.6 },
      { id: crypto.randomUUID(), property: 'scaleX', value: 1.0, time: 0.6 },
      { id: crypto.randomUUID(), property: 'scaleY', value: 1.0, time: 0.6 }
    )
  } else if (preset.id === 'glow_shimmer') {
    if (!selectedClip.value.textProps) {
      uiStore.addToast('Glow Shimmer only works on Text clips', 'warning', 1800)
      return
    }
    const tp = { 
      ...selectedClip.value.textProps, 
      shadowBlur: 20, 
      shadowColor: '#ef4444', 
      shadowOffsetX: 0, 
      shadowOffsetY: 0 
    }
    timelineStore.updateClip(selectedClip.value.id, { textProps: tp })
    uiStore.addToast('Applied Glow Effect to Text', 'success', 1500)
    return
  }

  // Update selected clip with combined keyframes
  timelineStore.updateClip(selectedClip.value.id, { keyframes: [...filteredKfs, ...newKfs] })
  uiStore.addToast(`Applied ${preset.name} animation keyframes`, 'success', 1500)
}

const getClipKfs = computed(() => {
  if (!selectedClip.value || !selectedClip.value.keyframes) return []
  return selectedClip.value.keyframes
    .filter(k => k.property === selectedProperty.value)
    .sort((a, b) => a.time - b.time)
})

function addKeyframeAtPlayhead() {
  if (!selectedClip.value) return
  const relativeTime = timelineStore.currentTime - selectedClip.value.startTime
  if (relativeTime < 0 || relativeTime > selectedClip.value.duration) {
    uiStore.addToast('Playhead is outside the selected clip', 'warning', 1800)
    return
  }

  let defVal = 0
  if (selectedProperty.value.startsWith('scale')) defVal = 1.0
  if (selectedProperty.value === 'opacity') defVal = 1.0

  const val = getInterpolatedProperty(selectedClip.value, selectedProperty.value, relativeTime, defVal)
  
  timelineStore.addKeyframe(selectedClip.value.id, selectedProperty.value, val, relativeTime)
  uiStore.addToast(`Keyframe added for ${selectedProperty.value}`, 'success', 1200)
}

function removeKeyframe(kfId) {
  if (!selectedClip.value) return
  selectedClip.value.keyframes = selectedClip.value.keyframes.filter(k => k.id !== kfId)
  timelineStore.updateClip(selectedClip.value.id, { keyframes: selectedClip.value.keyframes })
  uiStore.addToast('Keyframe removed', 'info', 1200)
}

function updateKeyframeVal(kf, val) {
  if (!selectedClip.value) return
  kf.value = parseFloat(val) || 0
  timelineStore.updateClip(selectedClip.value.id, { keyframes: selectedClip.value.keyframes })
}

function updateKeyframeTime(kf, time) {
  if (!selectedClip.value) return
  kf.time = Math.max(0, Math.min(parseFloat(time) || 0, selectedClip.value.duration))
  timelineStore.updateClip(selectedClip.value.id, { keyframes: selectedClip.value.keyframes })
}

function updateKeyframeEasing(kf, easing) {
  if (!selectedClip.value) return
  kf.easing = easing
  timelineStore.updateClip(selectedClip.value.id, { keyframes: selectedClip.value.keyframes })
}

function updateClipTransform(key, val) {
  if (!selectedClip.value) return
  timelineStore.updateClipTransform(selectedClip.value.id, { [key]: parseFloat(val) || 0 })
}

function updateClipColor(key, val) {
  if (!selectedClip.value) return
  timelineStore.updateClipColor(selectedClip.value.id, { [key]: parseInt(val) || 0 })
}
</script>

<template>
  <div class="flex flex-col">
    <div class="flex items-center justify-between gap-2 h-9 px-3 border-b border-white/10 shrink-0">
      <span class="ins-eyebrow">Design</span>
      <span class="ins-eyebrow">Fusion</span>
    </div>

    <div class="p-3 space-y-3 text-ink select-none max-w-full">
      <!-- Header/Selector tab bar -->
      <div class="rounded-md border border-white/10 bg-surface-app p-2">
        <div class="flex items-center gap-1.5 mb-2 px-0.5">
          <Sparkles :size="11" class="text-ink-faint" />
          <span class="ins-eyebrow">Fusion inspector</span>
        </div>
        <div class="grid grid-cols-2 gap-1">
          <button
            v-for="kit in kits"
            :key="kit.id"
            class="ins-chip text-center truncate"
            :class="activeSection === kit.id ? 'is-active' : ''"
            :aria-pressed="activeSection === kit.id"
            @click="activeSection = kit.id"
            :title="kit.hint"
          >
            {{ kit.label }}
          </button>
        </div>
      </div>

      <!-- 0. NODE INSPECTOR TAB -->
      <div v-if="activeSection === 'node_props'" class="space-y-3">
        <section class="rounded-md border border-white/10 bg-surface-app p-3">
          <div class="flex items-center gap-2 mb-3">
            <component
              :is="activeNode.type === 'transform' ? Compass : activeNode.type === 'color' ? Sliders : Settings"
              :size="12"
              class="text-ink-faint"
            />
            <span class="ins-card-title">{{ activeNode.label }}</span>
            <span class="ins-eyebrow">({{ activeNode.type }})</span>
          </div>

          <div v-if="!selectedClip" class="text-center py-6 ins-hint">
            No active media clip selected to modify.
          </div>

          <!-- Transform Node Settings -->
          <div v-else-if="activeNode.type === 'transform'" class="space-y-2">
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Center X</span><span class="ins-num text-[10px]">{{ selectedClip.transform?.x || 0 }}px</span></div>
              <input type="range" min="-1000" max="1000" :value="selectedClip.transform?.x || 0" @input="(e) => updateClipTransform('x', e.target.value)" class="ins-range" />
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Center Y</span><span class="ins-num text-[10px]">{{ selectedClip.transform?.y || 0 }}px</span></div>
              <input type="range" min="-1000" max="1000" :value="selectedClip.transform?.y || 0" @input="(e) => updateClipTransform('y', e.target.value)" class="ins-range" />
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Size (scale)</span><span class="ins-num text-[10px]">{{ selectedClip.transform?.scaleX || 1.0 }}</span></div>
              <input type="range" min="0.1" max="4.0" step="0.05" :value="selectedClip.transform?.scaleX || 1.0" @input="(e) => { updateClipTransform('scaleX', e.target.value); updateClipTransform('scaleY', e.target.value) }" class="ins-range" />
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Angle (rotation)</span><span class="ins-num text-[10px]">{{ selectedClip.transform?.rotation || 0 }}°</span></div>
              <input type="range" min="-180" max="180" :value="selectedClip.transform?.rotation || 0" @input="(e) => updateClipTransform('rotation', e.target.value)" class="ins-range" />
            </div>
          </div>

          <!-- Color Node Settings -->
          <div v-else-if="activeNode.type === 'color'" class="space-y-2">
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Brightness</span><span class="ins-num text-[10px]">{{ selectedClip.color?.brightness || 0 }}</span></div>
              <input type="range" min="-100" max="100" :value="selectedClip.color?.brightness || 0" @input="(e) => updateClipColor('brightness', e.target.value)" class="ins-range" />
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Contrast</span><span class="ins-num text-[10px]">{{ selectedClip.color?.contrast || 0 }}</span></div>
              <input type="range" min="-100" max="100" :value="selectedClip.color?.contrast || 0" @input="(e) => updateClipColor('contrast', e.target.value)" class="ins-range" />
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Saturation</span><span class="ins-num text-[10px]">{{ selectedClip.color?.saturation || 0 }}</span></div>
              <input type="range" min="-100" max="100" :value="selectedClip.color?.saturation || 0" @input="(e) => updateClipColor('saturation', e.target.value)" class="ins-range" />
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Blur filter</span><span class="ins-num text-[10px]">{{ selectedClip.color?.blur || 0 }}px</span></div>
              <input type="range" min="0" max="30" :value="selectedClip.color?.blur || 0" @input="(e) => updateClipColor('blur', e.target.value)" class="ins-range" />
            </div>
          </div>

          <!-- Default Settings / Info -->
          <div v-else class="space-y-2">
            <p class="ins-hint">This node processes active video/graphics layering composition in real-time.</p>
            <div class="flex items-center gap-1.5 rounded-md border border-white/10 bg-surface-well p-2">
              <Info :size="11" class="text-ink-faint shrink-0" />
              <span class="ins-hint">Settings auto-bind to the active media properties on selection.</span>
            </div>
          </div>
        </section>
      </div>

      <!-- 1. PRESETS WORKSPACE -->
      <div v-else-if="activeSection === 'presets'" class="space-y-3">
        <section class="rounded-md border border-white/10 bg-surface-app p-3">
          <div class="ins-card-head"><span class="ins-card-title">Creative animations</span></div>
          <p class="ins-hint mb-3">Apply easing curves and keyframe motion styles instantly to your selection.</p>

          <div class="space-y-2">
            <button
              v-for="anim in presetAnimations.filter(a => a.type === 'motion')"
              :key="anim.id"
              class="w-full text-left rounded-md border border-white/10 bg-surface-app p-2 hover:border-white/20 hover:bg-white/[0.03] transition-colors flex items-start gap-2"
              @click="applyAnimationPreset(anim)"
            >
              <span class="p-1 rounded bg-surface-well text-ink-faint mt-0.5">
                <Move3D :size="12" />
              </span>
              <div class="min-w-0">
                <div class="text-[11px] font-semibold text-ink flex items-center gap-1.5">
                  {{ anim.name }}
                  <span class="text-[9px] uppercase font-mono px-1 rounded bg-white/10 text-ink-dim">Keyframes</span>
                </div>
                <p class="ins-hint mt-0.5">{{ anim.desc }}</p>
              </div>
            </button>
          </div>
        </section>
      </div>

      <!-- 2. SHAPES / GRAPHICS -->
      <div v-else-if="activeSection === 'shapes'" class="space-y-3">
        <!-- Styling Customizer -->
        <section class="rounded-md border border-white/10 bg-surface-app p-3 space-y-3">
          <div class="ins-card-head mb-0"><span class="ins-card-title">Shape properties</span></div>

          <div class="flex flex-col gap-2">
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Fill color</span></div>
              <div class="ins-row">
                <input type="color" v-model="shapeColor" class="ins-swatch w-8 shrink-0" aria-label="Fill color" />
                <input type="text" v-model="shapeColor" class="ins-input flex-1 min-w-0" aria-label="Fill color value" />
              </div>
            </div>
            <div class="ins-field">
              <div class="ins-field-head"><span class="ins-label">Stroke color</span></div>
              <div class="ins-row">
                <input type="color" v-model="shapeStrokeColor" class="ins-swatch w-8 shrink-0" aria-label="Stroke color" />
                <input type="text" v-model="shapeStrokeColor" class="ins-input flex-1 min-w-0" aria-label="Stroke color value" />
              </div>
            </div>
          </div>

          <div class="ins-field">
            <div class="ins-field-head">
              <span class="ins-label">Stroke width</span>
              <span class="ins-num text-[10px]">{{ shapeStrokeWidth }}px</span>
            </div>
            <input type="range" min="0" max="15" step="1" v-model.number="shapeStrokeWidth" class="ins-range" />
          </div>
        </section>

        <!-- Preset Shapes -->
        <div class="grid grid-cols-2 gap-2">
          <button
            v-for="shape in presetShapes"
            :key="shape.id"
            class="rounded-md border border-white/10 bg-surface-app p-2 text-left hover:border-white/20 hover:bg-white/[0.03] transition-colors flex flex-col justify-between h-24"
            @click="addShapeToTimeline(shape)"
          >
            <div class="w-full flex justify-between items-start gap-1">
              <span class="text-[10px] font-semibold text-ink truncate">{{ shape.name }}</span>
              <span class="text-ink-faint shrink-0"><Plus :size="10" /></span>
            </div>
            <div class="w-full flex items-center justify-center my-1.5 h-10 overflow-hidden" v-html="shape.svg(shapeColor, shapeStrokeColor, shapeStrokeWidth)"></div>
            <span class="text-[9px] text-ink-faint block truncate">{{ shape.desc }}</span>
          </button>
        </div>
      </div>

      <!-- 3. KEYFRAME GRAPH EDITOR -->
      <div v-else-if="activeSection === 'keyframes'" class="space-y-3">
        <section class="rounded-md border border-white/10 bg-surface-app p-3">
          <div class="flex items-center justify-between gap-2 mb-2">
            <span class="ins-card-title flex items-center gap-1.5">
              <Key :size="11" class="text-ink-faint" />
              Keyframe curves
            </span>
            <button
              @click="addKeyframeAtPlayhead"
              class="ins-chip flex items-center gap-1"
              :disabled="!selectedClip"
            >
              <Plus :size="10" /> Add key
            </button>
          </div>

          <div class="flex gap-1 flex-wrap mb-3">
            <button
              v-for="prop in ['x', 'y', 'scaleX', 'scaleY', 'rotation', 'opacity']"
              :key="prop"
              class="ins-chip font-mono capitalize"
              :class="selectedProperty === prop ? 'is-active' : ''"
              :aria-pressed="selectedProperty === prop"
              @click="selectedProperty = prop"
            >
              {{ prop }}
            </button>
          </div>

          <!-- Keyframe List -->
          <div v-if="!selectedClip" class="text-center py-6 ins-hint">
            No clip selected. Choose a clip on the timeline to inspect keyframes.
          </div>
          <div v-else-if="getClipKfs.length === 0" class="text-center py-6 ins-hint">
            No keyframes for <strong class="text-ink font-semibold">{{ selectedProperty }}</strong>. Click Add key to set one at the current frame.
          </div>
          <div v-else class="space-y-1.5 max-h-48 overflow-y-auto pr-1">
            <div
              v-for="(kf, idx) in getClipKfs"
              :key="kf.id"
              class="flex flex-col gap-1.5 bg-surface-well border border-white/10 rounded-md px-2 py-1.5"
            >
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="ins-num text-[9px] w-4 shrink-0">#{{ idx + 1 }}</span>

                <div class="flex items-center gap-1 flex-1 min-w-0">
                  <span class="ins-eyebrow shrink-0">T</span>
                  <input
                    type="number"
                    step="0.05"
                    min="0"
                    :max="selectedClip.duration"
                    :value="kf.time.toFixed(2)"
                    @input="(e) => updateKeyframeTime(kf, e.target.value)"
                    class="ins-input flex-1 min-w-0"
                    aria-label="Keyframe time"
                  />
                </div>

                <div class="flex items-center gap-1 flex-1 min-w-0">
                  <span class="ins-eyebrow shrink-0">V</span>
                  <input
                    type="number"
                    step="0.1"
                    :value="kf.value"
                    @input="(e) => updateKeyframeVal(kf, e.target.value)"
                    class="ins-input flex-1 min-w-0"
                    aria-label="Keyframe value"
                  />
                </div>
              </div>

              <div class="flex items-center gap-1.5">
                <select
                  :value="kf.easing || 'linear'"
                  @change="(e) => updateKeyframeEasing(kf, e.target.value)"
                  class="ins-input flex-1 min-w-0"
                  aria-label="Keyframe easing"
                >
                  <option value="linear">Linear</option>
                  <option value="ease-in">Ease in</option>
                  <option value="ease-out">Ease out</option>
                  <option value="ease-in-out">Ease I/O</option>
                </select>
                <button
                  @click="removeKeyframe(kf.id)"
                  class="ins-icon-btn hover:!text-danger shrink-0"
                  title="Remove keyframe" aria-label="Remove keyframe"
                >
                  <Trash2 :size="10" />
                </button>
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- FUSION USER QUICK GUIDE (Low Learning Curve) -->
      <section class="rounded-md border border-white/10 bg-surface-app p-3 space-y-2">
        <div class="flex items-center gap-1.5">
          <HelpCircle :size="11" class="text-ink-faint" />
          <span class="ins-eyebrow">Fusion quick guide</span>
        </div>
        <ul class="space-y-1.5 ins-hint list-disc pl-3">
          <li><strong class="text-ink font-semibold">Connect nodes</strong>: Click output port (colored dot) of Node A, then click input port (dark dot) of Node B.</li>
          <li><strong class="text-ink font-semibold">Detach node</strong>: Hold <span class="ins-kbd">Left Shift</span> and drag a node to unplug it and heal the pipeline gap.</li>
          <li><strong class="text-ink font-semibold">Add shapes</strong>: Use the "Shapes" tab or the "Custom SVG" designer in the Right Panel to build manga shape overlays.</li>
          <li><strong class="text-ink font-semibold">Animate</strong>: Select `Transform1` node, go to Keyframes tab, set properties (X, Y, Scale) at different times, and click "Add key".</li>
          <li><strong class="text-ink font-semibold">Direct timeline use</strong>: Switch back to "Edit" workspace at bottom to see all shapes/animations directly on the timeline!</li>
        </ul>
      </section>
    </div>
  </div>
</template>
