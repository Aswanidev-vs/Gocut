<script setup>
import { computed, ref, watch } from 'vue'
import { useDesignStore, getNodeType, EASING_TYPES } from '../../stores/designStore'
import { RotateCcw, Diamond, Trash2, Eye, EyeOff, Lock, Unlock } from 'lucide-vue-next'

const props = defineProps({ playheadTime: { type: Number, default: 0 } })
const designStore = useDesignStore()

const node = computed(() => designStore.selectedNode)
const type = computed(() => (node.value ? getNodeType(node.value.type) : null))
const curves = computed(() => node.value?.keyframes || {})
const values = ref({})

function sync() { values.value = node.value ? { ...node.value.params } : {} }
watch(() => node.value?.id, sync, { immediate: true })
watch(() => JSON.stringify(node.value?.params), () => {
  if (node.value && JSON.stringify(values.value) !== JSON.stringify(node.value.params)) sync()
})

function live(param) {
  if (!node.value) return ''
  const v = designStore.getParamValue(node.value.id, param, props.playheadTime)
  return typeof v === 'number' ? Number(v.toFixed(3)) : v
}
function animated(param) { return (curves.value[param] || []).length > 0 }
function atPlayhead(param) {
  return (curves.value[param] || []).some(k => Math.abs(k.time - props.playheadTime) < 0.02)
}
function update(param, value) {
  if (!node.value) return
  values.value[param] = value
  if (animated(param)) designStore.addKeyframe(node.value.id, param, props.playheadTime, value, 'easeInOut')
  else designStore.updateNodeParam(node.value.id, param, value)
}
function toggleKeyframe(param, p) {
  if (!node.value) return
  const hit = (curves.value[param] || []).find(k => Math.abs(k.time - props.playheadTime) < 0.02)
  if (hit) designStore.removeKeyframe(node.value.id, param, hit.id)
  else designStore.addKeyframe(node.value.id, param, props.playheadTime, live(param), 'easeInOut')
}
function reset(param, p) {
  update(param, p.def !== undefined ? p.def : (p.type === 'toggle' ? false : ''))
}
function rename(e) {
  if (!node.value) return
  designStore.renameNode(node.value.id, e.target.value.trim())
  e.target.value = node.value.label
}
function setEasing(param, id, e) { designStore.updateKeyframeEasing(node.value.id, param, id, e.target.value) }
function isDefault(p) {
  const expected = p.def !== undefined ? p.def : (p.type === 'toggle' ? false : '')
  return (values.value[p.id] ?? expected) === expected
}
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="h-9 flex-shrink-0 flex items-center justify-between px-3 bg-surface-raised border-b border-white/10">
      <span class="ins-eyebrow">Parameters</span>
      <div v-if="node" class="flex items-center gap-1">
        <button type="button" class="ins-chip !px-1.5 !py-0.5" :class="designStore.viewer1NodeId === node.id ? 'is-active' : ''"
          title="Send to viewer A" aria-label="Send to viewer A" @click="designStore.setViewer1(node.id)">A</button>
        <button type="button" class="ins-chip !px-1.5 !py-0.5" :class="designStore.viewer2NodeId === node.id ? 'is-active' : ''"
          title="Send to viewer B" aria-label="Send to viewer B" @click="designStore.setViewer2(node.id)">B</button>
        <span class="ins-kbd">{{ type?.label }}</span>
      </div>
    </div>

    <div v-if="!node" class="flex-1 flex flex-col items-center justify-center gap-3 px-6 text-center">
      <div class="w-12 h-12 rounded-md border border-white/10 bg-surface-well flex items-center justify-center text-ink-faint">
        <Diamond :size="20" />
      </div>
      <div class="text-xs text-ink-dim">Select a node to tune it.</div>
      <div class="ins-hint">Its animated properties appear as diamonds below.</div>
    </div>

    <div v-else class="flex-1 overflow-y-auto p-3">
      <section class="ins-card">
        <div class="ins-card-head">
          <span class="ins-card-title">Layer</span>
          <div class="flex items-center gap-1">
            <button type="button" class="ins-icon-btn !w-6 !h-6" :class="node.visible === false ? '' : 'is-active'"
              :title="node.visible === false ? 'Show layer' : 'Hide layer'" :aria-label="`Toggle ${node.label} visibility`"
              @click="designStore.setNodeVisible(node.id, node.visible === false)">
              <EyeOff v-if="node.visible === false" :size="12" /><Eye v-else :size="12" />
            </button>
            <button type="button" class="ins-icon-btn !w-6 !h-6" :class="node.locked ? 'is-active' : ''"
              :title="node.locked ? 'Unlock layer' : 'Lock layer'" :aria-label="`Lock ${node.label}`"
              @click="designStore.setNodeLocked(node.id, !node.locked)">
              <Lock v-if="node.locked" :size="12" /><Unlock v-else :size="12" />
            </button>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full flex-shrink-0" :style="{ background: type?.color }" />
          <input :value="node.label" aria-label="Layer name" class="ins-input flex-1 font-sans" @change="rename" />
        </div>
      </section>

      <div v-if="!type?.params?.length" class="ins-hint px-1 pb-3">This layer has no adjustable properties.</div>

      <section v-for="p in type?.params" :key="p.id" class="ins-card">
        <div class="ins-card-head">
          <span class="ins-card-title">{{ p.label }}</span>
          <div class="flex items-center gap-1">
            <span class="ins-num text-[10px]" :class="animated(p.id) ? '!text-signal' : ''">{{ live(p.id) }}</span>
            <button type="button" class="ins-icon-btn" :class="atPlayhead(p.id) ? 'is-active' : ''"
              :title="atPlayhead(p.id) ? 'Remove keyframe here' : 'Keyframe at playhead'" :aria-label="`Keyframe ${p.label}`"
              @click="toggleKeyframe(p.id, p)">
              <Diamond :size="10" :fill="atPlayhead(p.id) ? 'currentColor' : 'none'" />
            </button>
            <button v-if="!isDefault(p)" type="button" class="ins-icon-btn" :title="`Reset ${p.label}`" :aria-label="`Reset ${p.label}`" @click="reset(p.id, p)">
              <RotateCcw :size="10" />
            </button>
          </div>
        </div>

        <input v-if="p.type === 'number' && p.min !== undefined && p.max !== undefined" type="range"
          class="ins-range" :min="p.min" :max="p.max" :step="p.step || 0.01" :value="values[p.id] ?? p.def ?? 0"
          :aria-label="p.label" @input="update(p.id, Number($event.target.value))" />
        <input v-if="p.type === 'number'" type="number" class="ins-input mt-1"
          :min="p.min" :max="p.max" :step="p.step || 0.01" :value="values[p.id] ?? p.def ?? 0"
          :aria-label="`${p.label} value`" @input="update(p.id, Number($event.target.value))" />

        <input v-else-if="p.type === 'color'" type="color" class="ins-swatch" :value="values[p.id] || '#000000'"
          :aria-label="p.label" @input="update(p.id, $event.target.value)" />

        <select v-else-if="p.type === 'select'" class="ins-input font-sans" :value="values[p.id] ?? p.def ?? ''"
          :aria-label="p.label" @change="update(p.id, $event.target.value)">
          <option v-for="opt in p.options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
        </select>

        <button v-else-if="p.type === 'toggle'" type="button" class="ins-switch"
          :class="values[p.id] ? 'is-on' : ''" role="switch" :aria-checked="!!values[p.id]" :aria-label="p.label"
          @click="update(p.id, !values[p.id])" />

        <input v-else type="text" class="ins-input font-sans" :value="values[p.id] ?? p.def ?? ''"
          :aria-label="p.label" @input="update(p.id, $event.target.value)" />

        <div v-if="curves[p.id]?.length" class="mt-2 border-t border-white/10 pt-2">
          <div class="ins-eyebrow mb-1">{{ curves[p.id].length }} keyframes</div>
          <div v-for="kf in curves[p.id]" :key="kf.id" class="flex items-center gap-1.5 py-1">
            <span class="ins-num text-[10px] w-10">{{ kf.time.toFixed(2) }}s</span>
            <span class="ins-num text-[10px] flex-1 truncate">{{ typeof kf.value === 'number' ? Number(kf.value.toFixed(2)) : kf.value }}</span>
            <select class="ins-input !w-20 !h-6 font-sans text-[10px]" :value="kf.easing" :aria-label="`Easing at ${kf.time} seconds`"
              @change="setEasing(p.id, kf.id, $event)">
              <option v-for="e in EASING_TYPES" :key="e.id" :value="e.id">{{ e.label }}</option>
            </select>
            <button type="button" class="ins-icon-btn" :title="`Remove keyframe at ${kf.time}s`" :aria-label="`Remove keyframe at ${kf.time}s`"
              @click="designStore.removeKeyframe(node.id, p.id, kf.id)"><Trash2 :size="10" /></button>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
