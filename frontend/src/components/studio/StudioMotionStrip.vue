<script setup>
import { computed } from 'vue'
import { useDesignStore, getNodeType } from '../../stores/designStore'
import { Diamond, Plus } from 'lucide-vue-next'

const props = defineProps({ playheadTime: { type: Number, default: 0 } })
const emit = defineEmits(['seek'])

const designStore = useDesignStore()
const duration = computed(() => designStore.composition.duration || 5)
const node = computed(() => designStore.selectedNode)
const params = computed(() => getNodeType(node.value?.type)?.params || [])

const COLORS = ['#00D4FF', '#F0B429', '#4CAF7A', '#EC4899', '#8B5CF6']
const marks = computed(() => [...node.value?.keyframes || {}].flatMap(([param, list], i) =>
  list.map(k => ({ ...k, param, color: COLORS[i % COLORS.length], pct: Math.min(100, (k.time / duration.value) * 100) }))
))

const ticks = computed(() => Array.from({ length: Math.floor(duration.value) + 1 }, (_, i) => i))
const headPct = computed(() => Math.min(100, (props.playheadTime / duration.value) * 100))

function seekFromEvent(e) {
  const rect = e.currentTarget.getBoundingClientRect()
  const pct = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width))
  emit('seek', pct * duration.value)
}

function keyframeAll() {
  if (!node.value) return
  for (const p of params.value) {
    if (!node.value.keyframes[p.id]?.length) {
      designStore.addKeyframe(node.value.id, p.id, props.playheadTime,
        designStore.getParamValue(node.value.id, p.id, props.playheadTime), 'easeInOut')
    }
  }
}
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="h-8 flex-shrink-0 flex items-center gap-2 px-3 bg-surface-raised border-b border-white/10">
      <span class="ins-card-title">Motion</span>
      <span class="ins-eyebrow truncate">{{ node ? node.label : 'No layer selected' }}</span>
      <span class="ins-kbd">{{ marks.length }} keys</span>
      <div class="flex-1" />
      <button type="button" class="ins-chip flex items-center gap-1" :disabled="!node" @click="keyframeAll">
        <Diamond :size="9" /> Keyframe all
      </button>
    </div>

    <div class="h-6 flex-shrink-0 relative border-b border-white/10 bg-surface-panel cursor-pointer" @click="seekFromEvent">
      <span v-for="t in ticks" :key="t" class="absolute top-0 bottom-0 border-l border-white/10" :style="{ left: `${(t / duration) * 100}%` }">
        <span class="absolute left-1 top-0.5 font-jetbrains-mono text-[9px] text-ink-faint">{{ t }}s</span>
      </span>
    </div>

    <div class="flex-1 relative bg-surface-well cursor-crosshair min-h-0" @click="seekFromEvent">
      <div class="absolute inset-0 pointer-events-none" style="background-image: linear-gradient(90deg, rgba(255,255,255,0.035) 1px, transparent 1px); background-size: 10% 100%" />
      <template v-if="node">
        <button v-for="k in marks" :key="k.id" type="button"
          class="absolute top-1/2 w-2.5 h-2.5 -translate-x-1/2 -translate-y-1/2 rotate-45 border border-white/70 hover:scale-125 transition-transform z-10"
          :style="{ left: `${k.pct}%`, background: k.color }"
          :title="`${k.param} · ${k.time.toFixed(2)}s`" :aria-label="`${k.param} keyframe at ${k.time.toFixed(2)} seconds`"
          @click.stop="emit('seek', k.time)" />
      </template>
      <div v-else class="absolute inset-0 flex items-center justify-center gap-1.5 text-[10px] text-ink-faint">
        <Plus :size="11" /> Select a layer to see its keyframes
      </div>
      <div class="absolute top-0 bottom-0 w-px bg-signal pointer-events-none z-20" :style="{ left: `${headPct}%` }">
        <span class="absolute -top-1 -left-1 w-2 h-2 rotate-45 bg-signal" />
      </div>
    </div>
  </div>
</template>
