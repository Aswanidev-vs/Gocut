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
    <div class="h-9 flex-shrink-0 flex items-center justify-between gap-2 px-3 border-b border-white/10">
      <span class="ins-eyebrow">Parameters</span>
      <div v-if="node" class="flex items-center gap-1">
        <button type="button" class="ins-chip !px-2 !py-0.5" :class="designStore.viewer1NodeId === node.id ? 'is-active' : ''"
          title="Send to viewer A" aria-label="Send to viewer A" @click="designStore.setViewer1(node.id)">A</button>
        <button type="button" class="ins-chip !px-2 !py-0.5" :class="designStore.viewer2NodeId === node.id ? 'is-active' : ''"
          title="Send to viewer B" aria-label="Send to viewer B" @click="designStore.setViewer2(node.id)">B</button>
        <span class="ins-kbd">{{ type?.label }}</span>
      </div>
    </div>

    <div v-if="!node" class="flex-1 flex flex-col items-center justify-center gap-2 px-6 text-center">
      <div class="w-10 h-10 rounded-md border border-white/10 bg-surface-well flex items-center justify-center text-ink-faint">
        <Diamond :size="18" />
      </div>
      <div class="ins-title">Select a node to tune it.</div>
      <div class="ins-hint max-w-[220px]">Its animated properties appear as diamonds below.</div>
    </div>

    <div v-else class="flex-1 overflow-y-auto">
      <div class="ins-identity">
        <div class="ins-thumb grid place-items-center">
          <span class="w-2.5 h-2.5 rounded-full" :style="{ background: type?.color }" />
        </div>
        <div class="min-w-0 flex-1">
          <div class="ins-eyebrow mb-1">{{ type?.category }}</div>
          <input :value="node.label" aria-label="Layer name" class="ins-input !text-[12px] !font-semibold font-sans" @change="rename" />
          <div class="ins-sub mt-1 truncate">{{ type?.label }} · {{ type?.params?.length || 0 }} params</div>
        </div>
        <div class="flex items-center gap-0.5 flex-shrink-0">
          <button type="button" class="ins-icon-btn" :class="node.visible === false ? '' : 'is-active'"
            :title="node.visible === false ? 'Show layer' : 'Hide layer'" :aria-label="`Toggle ${node.label} visibility`"
            @click="designStore.setNodeVisible(node.id, node.visible === false)">
            <EyeOff v-if="node.visible === false" :size="12" /><Eye v-else :size="12" />
          </button>
          <button type="button" class="ins-icon-btn" :class="node.locked ? 'is-active' : ''"
            :title="node.locked ? 'Unlock layer' : 'Lock layer'" :aria-label="`Lock ${node.label}`"
            @click="designStore.setNodeLocked(node.id, !node.locked)">
            <Lock v-if="node.locked" :size="12" /><Unlock v-else :size="12" />
          </button>
        </div>
      </div>

      <div class="p-3 space-y-3">
        <div v-if="!type?.params?.length" class="ins-hint px-1">This layer has no adjustable properties.</div>

        <section v-else class="ins-card !mb-0">
          <div class="ins-card-head">
            <span class="ins-card-title">Properties</span>
            <span class="ins-eyebrow">{{ type.params.length }}</span>
          </div>

          <div class="space-y-3">
            <div v-for="p in type.params" :key="p.id">
              <div class="ins-field">
                <div class="ins-field-head">
                  <span class="ins-label min-w-0 truncate" :title="p.label">{{ p.label }}</span>
                  <div class="flex items-center gap-0.5">
                    <span class="ins-num text-[10px]" :class="animated(p.id) ? 'text-accent' : ''">{{ live(p.id) }}</span>
                    <button type="button" class="ins-icon-btn"
                      :class="atPlayhead(p.id) ? 'is-active' : (animated(p.id) ? 'text-accent' : 'text-ink-faint')"
                      :title="atPlayhead(p.id) ? 'Remove keyframe here' : 'Keyframe at playhead'" :aria-label="`Keyframe ${p.label}`"
                      @click="toggleKeyframe(p.id, p)">
                      <Diamond :size="11" :fill="atPlayhead(p.id) || animated(p.id) ? 'currentColor' : 'none'" />
                    </button>
                    <button v-if="!isDefault(p)" type="button" class="ins-icon-btn text-ink-faint" :title="`Reset ${p.label}`" :aria-label="`Reset ${p.label}`" @click="reset(p.id, p)">
                      <RotateCcw :size="11" />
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
                  :placeholder="p.type === 'font' ? 'Default font' : ''"
                  :aria-label="p.label" @input="update(p.id, $event.target.value)" />
              </div>

              <div v-if="curves[p.id]?.length" class="mt-2 border-t border-white/10 pt-2 space-y-1">
                <div class="ins-eyebrow">{{ curves[p.id].length }} keyframes</div>
                <div v-for="kf in curves[p.id]" :key="kf.id" class="flex items-center gap-1.5">
                  <span class="ins-num text-[10px] w-10 flex-shrink-0">{{ kf.time.toFixed(2) }}s</span>
                  <span class="ins-num text-[10px] flex-1 min-w-0 truncate">{{ typeof kf.value === 'number' ? Number(kf.value.toFixed(2)) : kf.value }}</span>
                  <select class="ins-input !w-20 !h-6 font-sans flex-shrink-0" :value="kf.easing" :aria-label="`Easing at ${kf.time} seconds`"
                    @change="setEasing(p.id, kf.id, $event)">
                    <option v-for="e in EASING_TYPES" :key="e.id" :value="e.id">{{ e.label }}</option>
                  </select>
                  <button type="button" class="ins-icon-btn flex-shrink-0" :title="`Remove keyframe at ${kf.time}s`" :aria-label="`Remove keyframe at ${kf.time}s`"
                    @click="designStore.removeKeyframe(node.id, p.id, kf.id)"><Trash2 :size="11" /></button>
                </div>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>
