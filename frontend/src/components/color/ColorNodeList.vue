<script setup>
import { computed } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { GitBranch, Check } from 'lucide-vue-next'

const timeline = useTimelineStore()
const project = useProjectStore()
const clip = computed(() => timeline.selectedClips[0])
const asset = computed(() => clip.value ? project.getAsset(clip.value.assetId) : null)

const nodes = [
  { id: 'wheels', label: 'Color wheels', note: 'Lift / gamma / gain' },
  { id: 'primaries', label: 'Primaries', note: 'Balance and contrast' },
  { id: 'looks', label: 'Looks', note: 'Creative presets' },
  { id: 'curves', label: 'Curves', note: 'RGB tone response' },
  { id: 'lut', label: '3D LUT', note: 'External .cube' },
  { id: 'chroma', label: 'Chroma key', note: 'Key and matte' },
  { id: 'histogram', label: 'Histogram', note: 'Real-time analysis' },
]

function focus(id) {
  document.getElementById(`grade-${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
function enabled(id) {
  if (!clip.value) return false
  const c = clip.value.color || {}
  if (id === 'wheels') return ['liftR', 'gammaR', 'gainR'].some(k => c[k])
  if (id === 'primaries') return ['brightness', 'contrast', 'saturation', 'hue', 'temp', 'tint'].some(k => c[k])
  if (id === 'lut') return !!c.lutPath
  if (id === 'chroma') return !!c.chromaKeyColor
  if (id === 'curves') return !!c.curves
  return false
}
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="p-3 border-b border-white/10">
      <div class="ins-eyebrow uppercase">Selected clip</div>
      <div class="text-[11px] text-ink truncate mt-1">{{ asset ? asset.path.split(/[\\/]/).pop() : 'None' }}</div>
      <div class="ins-hint mt-1">{{ clip ? `${clip.duration.toFixed(2)}s on ${clip.trackId}` : 'Pick a clip below' }}</div>
    </div>
    <div class="flex-1 overflow-y-auto p-3">
      <div class="flex items-center gap-1.5 mb-3">
        <GitBranch :size="12" class="text-accent" />
        <span class="ins-card-title">Grade nodes</span>
        <span class="ins-eyebrow ml-auto">{{ nodes.length }}</span>
      </div>
      <div class="space-y-1">
        <button v-for="(node, i) in nodes" :key="node.id" type="button"
          class="w-full flex items-center gap-2 px-2 py-2 rounded-md border border-white/10 hover:border-accent/40 text-left transition-colors"
          @click="focus(node.id)">
          <span class="w-5 h-5 rounded-md border border-white/10 grid place-items-center text-[9px] font-jetbrains-mono text-ink-faint flex-shrink-0">{{ i + 1 }}</span>
          <span class="flex-1 min-w-0">
            <span class="block text-[11px] text-ink">{{ node.label }}</span>
            <span class="block text-[10px] text-ink-faint truncate">{{ node.note }}</span>
          </span>
          <Check v-if="enabled(node.id)" :size="11" class="text-success flex-shrink-0" />
        </button>
      </div>
    </div>
  </div>
</template>
