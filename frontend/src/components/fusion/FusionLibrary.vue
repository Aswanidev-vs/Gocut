<script setup>
import { ref, computed } from 'vue'
import { useDesignStore, NODE_TYPES, getNodeType } from '../../stores/designStore'
import { useUiStore } from '../../stores/uiStore'
import { RECIPES, RECIPE_GROUPS, LOOK_RECIPES, applyLook } from '../../lib/designRecipes'
import { Search, Eye, EyeOff, Lock, Unlock, Diamond, Layers3, Sparkles, Plus, ChevronDown, ChevronRight } from 'lucide-vue-next'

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
        <Search :size="12" class="absolute left-2 top-1/2 -translate-y-1/2 text-ink-faint pointer-events-none" />
        <input ref="searchRef" v-model="search" type="search" placeholder="Find a move or node" aria-label="Find a move or node"
          class="ins-input !pl-7 font-sans" />
      </div>
    </div>

    <div class="flex-1 overflow-y-auto">
      <div class="px-3 py-3">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title">Moves</span><span class="ins-eyebrow">{{ RECIPES.length }}</span>
        </div>
        <div v-for="group in groups" :key="group.name" class="mb-1">
          <button type="button" class="row-item w-full flex items-center gap-1.5 px-2 py-1.5"
            :aria-expanded="openGroups.has(group.name)" @click="toggle(group.name, openGroups)">
            <ChevronDown v-if="openGroups.has(group.name)" :size="11" class="text-ink-faint flex-shrink-0" />
            <ChevronRight v-else :size="11" class="text-ink-faint flex-shrink-0" />
            <span class="ins-eyebrow flex-1 text-left truncate">{{ group.name }}</span>
            <span class="ins-kbd flex-shrink-0">{{ group.items.length }}</span>
          </button>
          <div v-show="openGroups.has(group.name)" class="space-y-px mt-0.5">
            <button v-for="r in group.items" :key="r.id" type="button"
              class="row-item group w-full text-left px-2 py-1.5 flex items-start gap-2"
              @click="emit('recipe', r.id)">
              <span class="min-w-0 flex-1">
                <span class="block text-[11px] text-ink truncate" :title="r.name">{{ r.name }}</span>
                <span class="block text-[10px] text-ink-faint truncate" :title="r.blurb">{{ r.blurb }}</span>
              </span>
              <Plus :size="11" class="mt-0.5 text-ink-faint opacity-0 group-hover:opacity-100 transition-opacity flex-shrink-0" />
            </button>
          </div>
        </div>
      </div>

      <div class="px-3 py-3 border-t border-white/10">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title flex items-center gap-1.5"><Layers3 :size="12" /> Nodes</span>
          <button type="button" class="ins-icon-btn" :aria-expanded="showNodes" aria-label="Toggle node palette" @click="showNodes = !showNodes">
            <ChevronDown v-if="showNodes" :size="12" /><ChevronRight v-else :size="12" />
          </button>
        </div>
        <div v-show="showNodes" class="space-y-2 pb-1">
          <div v-for="(items, cat) in palette" :key="cat">
            <div class="ins-eyebrow mb-1">{{ cat }}</div>
            <div class="grid grid-cols-2 gap-1">
              <button v-for="item in items" :key="item.type" type="button"
                class="row-item flex items-center gap-1.5 px-1.5 py-1 border-white/10 text-left"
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
        <div class="space-y-px">
          <div v-for="node in layers" :key="node.id"
            class="row-item group flex items-center gap-1.5 px-2 py-1.5 cursor-pointer"
            :class="designStore.selectedNodeId === node.id ? 'is-selected' : ''"
            @click="designStore.toggleNodeSelection(node.id)">
            <span class="w-1.5 h-1.5 rounded-full flex-shrink-0" :style="{ background: getNodeType(node.type)?.color }" />
            <span class="flex-1 min-w-0 text-[11px] text-ink truncate" :class="node.visible === false ? 'opacity-40' : ''" :title="node.label">{{ node.label }}</span>
            <Diamond v-if="hasKeys(node)" :size="9" class="text-signal flex-shrink-0" fill="currentColor" />
            <button type="button" class="ins-icon-btn" :aria-label="`Toggle ${node.label} visibility`" @click.stop="designStore.setNodeVisible(node.id, node.visible === false)">
              <EyeOff v-if="node.visible === false" :size="12" /><Eye v-else :size="12" />
            </button>
            <button type="button" class="ins-icon-btn" :class="node.locked ? 'is-active' : ''" :aria-label="`Lock ${node.label}`" @click.stop="designStore.setNodeLocked(node.id, !node.locked)">
              <Lock v-if="node.locked" :size="12" /><Unlock v-else :size="12" />
            </button>
          </div>
        </div>
      </div>

      <div class="border-t border-white/10 p-2">
        <button type="button" class="row-item w-full flex items-center gap-1.5 px-2 py-2 text-[11px]" :aria-expanded="showLooks" @click="showLooks = !showLooks">
          <Sparkles :size="12" class="text-ink-faint flex-shrink-0" /><span class="flex-1 text-left">Looks</span><span class="ins-eyebrow">{{ LOOK_RECIPES.length }}</span>
        </button>
        <div v-show="showLooks" class="pt-1 space-y-px">
          <div class="ins-hint px-2 pb-1.5">Inserts after the selected node.</div>
          <button v-for="look in looks" :key="look.id" type="button" class="row-item group w-full text-left px-2 py-1.5 flex items-start gap-2" @click="runLook(look)">
            <span class="min-w-0 flex-1">
              <span class="block text-[11px] text-ink truncate" :title="look.name">{{ look.name }}</span>
              <span class="block text-[10px] text-ink-faint truncate" :title="look.blurb">{{ look.blurb }}</span>
            </span>
            <Plus :size="11" class="mt-0.5 text-ink-faint opacity-0 group-hover:opacity-100 transition-opacity flex-shrink-0" />
          </button>
        </div>
      </div>
    </div>

    <div class="p-3 border-t border-white/10">
      <button type="button" class="ins-chip w-full flex items-center justify-center gap-1.5" @click="emit('blank')"><Plus :size="11" /> Blank composition</button>
    </div>
  </div>
</template>
