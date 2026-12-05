<script setup>
import { ref, computed } from 'vue'
import { useDesignStore, NODE_TYPES, getNodeType } from '../../stores/designStore'
import { useUiStore } from '../../stores/uiStore'
import { RECIPES, RECIPE_GROUPS, LOOK_RECIPES, applyLook } from '../../lib/designRecipes'
import { Search, Eye, EyeOff, Lock, Unlock, Diamond, Layers3, Sparkles, Plus, Box } from 'lucide-vue-next'

const emit = defineEmits(['recipe', 'blank'])
const designStore = useDesignStore()
const uiStore = useUiStore()

const search = ref('')
const searchRef = ref(null)
const openGroups = ref(new Set(['Titles']))
const showLooks = ref(false)
const showNodes = ref(false)
const query = computed(() => search.value.trim().toLowerCase())
const matches = (item) => !query.value || `${item.name} ${item.blurb || ''}`.toLowerCase().includes(query.value)

const groups = computed(() => RECIPE_GROUPS
  .map(name => ({ name, items: RECIPES.filter(r => r.group === name && matches(r)) }))
  .filter(g => g.items.length))
const looks = computed(() => LOOK_RECIPES.filter(matches))
const layers = computed(() => [...designStore.nodes].filter(n => n.type !== 'output').reverse())
const palette = computed(() => {
  const map = {}
  for (const [key, def] of Object.entries(NODE_TYPES)) {
    if (query.value && !def.label.toLowerCase().includes(query.value)) continue
    ;(map[def.cat] ||= []).push({ type: key, ...def })
  }
  return map
})

function toggle(name, refObj) {
  const next = new Set(refObj.value)
  next.has(name) ? next.delete(name) : next.add(name)
  refObj.value = next
}
function runLook(look) {
  const target = designStore.selectedNode
  applyLook(designStore, look)
  uiStore.addToast(target && target.type !== 'output' ? `${look.name} → ${target.label}` : `${look.name} added`, 'success', 1500)
}
function hasKeys(node) { return Object.values(node.keyframes || {}).some(k => k.length) }
function focusSearch() { searchRef.value?.focus() }
defineExpose({ focusSearch })
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="p-3 border-b border-white/10">
      <div class="relative">
        <Search :size="13" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-faint pointer-events-none" />
        <input ref="searchRef" v-model="search" type="search" placeholder="Find a move or node" aria-label="Find a move or node"
          class="w-full bg-surface-well border border-white/10 rounded-md pl-8 pr-2.5 py-2 text-[11px] text-ink outline-none focus:border-accent placeholder:text-ink-faint" />
      </div>
    </div>

    <div class="flex-1 overflow-y-auto">
      <div class="px-3 py-3">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title">Moves</span><span class="ins-eyebrow">{{ RECIPES.length }}</span>
        </div>
        <div v-for="group in groups" :key="group.name" class="mb-1">
          <button type="button" class="w-full flex items-center gap-1.5 px-0.5 py-1.5 text-[11px] text-ink-dim hover:text-ink"
            :aria-expanded="openGroups.has(group.name)" @click="toggle(group.name, openGroups)">
            <span class="text-[9px] w-2">{{ openGroups.has(group.name) ? '▾' : '▸' }}</span>
            <span class="flex-1 text-left">{{ group.name }}</span><span class="ins-kbd">{{ group.items.length }}</span>
          </button>
          <div v-show="openGroups.has(group.name)" class="space-y-px">
            <button v-for="r in group.items" :key="r.id" type="button"
              class="w-full text-left px-2 py-1.5 rounded-md border-l-2 border-transparent hover:border-accent hover:bg-white/5 group"
              @click="emit('recipe', r.id)">
              <span class="block text-[11px] text-ink group-hover:text-accent">{{ r.name }}</span>
              <span class="block text-[10px] text-ink-faint leading-snug">{{ r.blurb }}</span>
            </button>
          </div>
        </div>
      </div>

      <div class="px-3 py-3 border-t border-white/10">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title flex items-center gap-1.5"><Layers3 :size="12" /> Nodes</span>
          <button type="button" class="ins-icon-btn !w-5 !h-5" :aria-expanded="showNodes" aria-label="Toggle node palette" @click="showNodes = !showNodes">
            <span class="text-[9px]">{{ showNodes ? '▾' : '▸' }}</span>
          </button>
        </div>
        <div v-show="showNodes" class="space-y-2 pb-1">
          <div v-for="(items, cat) in palette" :key="cat">
            <div class="ins-eyebrow mb-1">{{ cat }}</div>
            <div class="grid grid-cols-2 gap-1">
              <button v-for="item in items" :key="item.type" type="button"
                class="flex items-center gap-1.5 px-1.5 py-1 rounded-md border border-white/10 hover:border-accent/40 text-left"
                :title="`Add ${item.label}`" @click="designStore.addNode(item.type)">
                <span class="w-1.5 h-1.5 rounded-full flex-shrink-0" :style="{ background: item.col }" />
                <span class="text-[10px] text-ink truncate">{{ item.label }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="px-3 py-3 border-t border-white/10">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title">Layers</span><span class="ins-eyebrow">{{ layers.length }}</span>
        </div>
        <div class="space-y-1">
          <div v-for="node in layers" :key="node.id"
            class="group flex items-center gap-1.5 px-2 py-1.5 rounded-md border border-white/10 cursor-pointer"
            :class="designStore.selectedNodeId === node.id ? 'border-accent/30 bg-accent/10' : 'hover:bg-white/5'"
            @click="designStore.toggleNodeSelection(node.id)">
            <span class="w-1.5 h-1.5 rounded-full flex-shrink-0" :style="{ background: getNodeType(node.type)?.color }" />
            <span class="flex-1 min-w-0 text-[11px] text-ink truncate" :class="node.visible === false ? 'opacity-40' : ''">{{ node.label }}</span>
            <Diamond v-if="hasKeys(node)" :size="9" class="text-signal flex-shrink-0" fill="currentColor" />
            <button type="button" class="ins-icon-btn !w-5 !h-5" :aria-label="`Toggle ${node.label} visibility`" @click.stop="designStore.setNodeVisible(node.id, node.visible === false)">
              <EyeOff v-if="node.visible === false" :size="11" /><Eye v-else :size="11" />
            </button>
            <button type="button" class="ins-icon-btn !w-5 !h-5" :class="node.locked ? 'is-active' : ''" :aria-label="`Lock ${node.label}`" @click.stop="designStore.setNodeLocked(node.id, !node.locked)">
              <Lock v-if="node.locked" :size="11" /><Unlock v-else :size="11" />
            </button>
          </div>
        </div>
      </div>

      <div class="border-t border-white/10">
        <button type="button" class="w-full flex items-center gap-1.5 px-3 py-2.5 text-[11px] text-ink-dim hover:text-ink" :aria-expanded="showLooks" @click="showLooks = !showLooks">
          <Sparkles :size="12" /><span class="flex-1 text-left">Looks</span><span class="ins-eyebrow">{{ LOOK_RECIPES.length }}</span>
        </button>
        <div v-show="showLooks" class="px-3 pb-3 space-y-px">
          <div class="ins-hint mb-2">Inserts after the selected node.</div>
          <button v-for="look in looks" :key="look.id" type="button" class="w-full text-left px-2 py-1.5 rounded-md hover:bg-white/5 group" @click="runLook(look)">
            <span class="block text-[11px] text-ink group-hover:text-signal">{{ look.name }}</span>
            <span class="block text-[10px] text-ink-faint">{{ look.blurb }}</span>
          </button>
        </div>
      </div>
    </div>

    <div class="p-3 border-t border-white/10">
      <button type="button" class="ins-chip w-full flex items-center justify-center gap-1.5" @click="emit('blank')"><Plus :size="11" /> Blank composition</button>
    </div>
  </div>
</template>
