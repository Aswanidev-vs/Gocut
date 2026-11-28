<script setup>
import { ref, computed } from 'vue'
import { useDesignStore } from '../../stores/designStore'
import { useUiStore } from '../../stores/uiStore'
import { getNodeType } from '../../stores/designStore'
import { RECIPES, RECIPE_GROUPS, LOOK_RECIPES, applyLook } from '../../lib/designRecipes'
import { Search, Eye, EyeOff, Lock, Unlock, Diamond, Layers3, Sparkles, Plus, X } from 'lucide-vue-next'

const emit = defineEmits(['recipe', 'blank'])
const designStore = useDesignStore()
const uiStore = useUiStore()

const searchRef = ref(null)
const search = ref('')
const openGroups = ref(new Set(['Titles']))
const showLooks = ref(false)
const query = computed(() => search.value.trim().toLowerCase())

function matches(item) {
  if (!query.value) return true
  return `${item.name} ${item.blurb || ''}`.toLowerCase().includes(query.value)
}

const groups = computed(() => RECIPE_GROUPS
  .map(name => ({ name, items: RECIPES.filter(r => r.group === name && matches(r)) }))
  .filter(g => g.items.length))

const looks = computed(() => LOOK_RECIPES.filter(matches))

// Top of the stack is the most recently added layer. Output stays at the
// bottom because it is the destination, not an editable graphic.
const layers = computed(() => [...designStore.nodes]
  .filter(n => n.type !== 'output')
  .reverse())

function toggleGroup(name) {
  const next = new Set(openGroups.value)
  next.has(name) ? next.delete(name) : next.add(name)
  openGroups.value = next
}

function applyLookToSelection(look) {
  const target = designStore.selectedNode
  applyLook(designStore, look)
  uiStore.addToast(
    target && target.type !== 'output' ? `${look.name} → ${target.label}` : `${look.name} added`,
    'success', 1500
  )
}

function selectLayer(id) { designStore.toggleNodeSelection(id) }
function toggleVisible(node) { designStore.setNodeVisible(node.id, node.visible === false) }
function toggleLocked(node) { designStore.setNodeLocked(node.id, !node.locked) }
function hasKeys(node) { return Object.values(node.keyframes || {}).some(k => k.length) }

function focusSearch() { searchRef.value?.focus() }
defineExpose({ focusSearch })
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="p-3 border-b border-white/10">
      <div class="relative">
        <Search :size="13" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-faint pointer-events-none" />
        <input ref="searchRef" v-model="search" type="search" placeholder="Find a move" aria-label="Find a move"
          class="w-full bg-surface-well border border-white/10 rounded-sm pl-8 pr-2.5 py-2 text-[11px] text-ink outline-none focus:border-accent placeholder:text-ink-faint" />
      </div>
      <div class="mt-2 flex items-center gap-1.5 min-h-4">
        <span class="w-1.5 h-1.5 rounded-full flex-shrink-0 bg-accent" v-if="designStore.selectedNode" />
        <span class="w-1.5 h-1.5 rounded-full flex-shrink-0 bg-ink-faint" v-else />
        <span class="text-[10px] text-ink-faint truncate">
          {{ designStore.selectedNode ? `Editing ${designStore.selectedNode.label}` : 'Pick a move to begin' }}
        </span>
        <button v-if="designStore.selectedNode" type="button" class="ins-icon-btn !w-5 !h-5 ml-auto"
          title="Clear selection" aria-label="Clear selection" @click="designStore.clearSelection()">
          <X :size="11" />
        </button>
      </div>
    </div>

    <div class="flex-1 overflow-y-auto">
      <!-- Moves: one click gives a finished, keyframed starting point -->
      <div class="px-3 py-3">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title">Moves</span>
          <span class="ins-eyebrow">{{ RECIPES.length }}</span>
        </div>
        <div v-for="group in groups" :key="group.name" class="mb-1">
          <button type="button" class="w-full flex items-center gap-1.5 px-0.5 py-1.5 text-[11px] text-ink-dim hover:text-ink transition-colors"
            :aria-expanded="openGroups.has(group.name)" @click="toggleGroup(group.name)">
            <span class="text-[9px] w-2">{{ openGroups.has(group.name) ? '▾' : '▸' }}</span>
            <span class="flex-1 text-left">{{ group.name }}</span>
            <span class="ins-kbd">{{ group.items.length }}</span>
          </button>
          <div v-show="openGroups.has(group.name)" class="space-y-px">
            <button v-for="recipe in group.items" :key="recipe.id" type="button"
              class="w-full text-left px-2 py-1.5 rounded-sm border-l-2 border-transparent hover:border-accent hover:bg-white/5 transition-colors group"
              @click="emit('recipe', recipe.id)">
              <span class="block text-[11px] text-ink group-hover:text-accent">{{ recipe.name }}</span>
              <span class="block text-[10px] text-ink-faint leading-snug">{{ recipe.blurb }}</span>
            </button>
          </div>
        </div>
        <div v-if="!groups.length" class="text-[11px] text-ink-faint px-0.5 py-2">No move matches “{{ search }}”.</div>
      </div>

      <!-- Layers -->
      <div class="px-3 py-3 border-t border-white/10">
        <div class="flex items-center justify-between mb-2">
          <span class="ins-card-title flex items-center gap-1.5"><Layers3 :size="12" /> Layers</span>
          <span class="ins-eyebrow">{{ layers.length }}</span>
        </div>
        <div class="space-y-1">
          <div v-for="node in layers" :key="node.id"
            class="group flex items-center gap-2 px-2 py-1.5 rounded-sm border border-transparent transition-colors cursor-pointer"
            :class="designStore.selectedNodeId === node.id ? 'border-accent/30 bg-accent/10' : 'hover:bg-white/5 border-white/10'"
            @click="selectLayer(node.id)">
            <span class="w-2 h-2 rounded-full flex-shrink-0" :style="{ background: getNodeType(node.type)?.color || '#888' }" />
            <span class="flex-1 min-w-0 text-[11px] text-ink truncate" :class="node.visible === false ? 'opacity-40' : ''">{{ node.label }}</span>
            <Diamond v-if="hasKeys(node)" :size="9" class="text-signal flex-shrink-0" fill="currentColor" />
            <button type="button" class="ins-icon-btn !w-5 !h-5 flex-shrink-0" :class="node.visible === false ? 'text-ink-faint' : ''"
              :title="node.visible === false ? 'Show layer' : 'Hide layer'" :aria-label="`Toggle visibility of ${node.label}`"
              @click.stop="toggleVisible(node)">
              <EyeOff v-if="node.visible === false" :size="11" />
              <Eye v-else :size="11" />
            </button>
            <button type="button" class="ins-icon-btn !w-5 !h-5 flex-shrink-0" :class="node.locked ? 'is-active' : ''"
              :title="node.locked ? 'Unlock layer' : 'Lock layer'" :aria-label="`Lock ${node.label}`"
              @click.stop="toggleLocked(node)">
              <Lock v-if="node.locked" :size="11" />
              <Unlock v-else :size="11" />
            </button>
          </div>
          <div v-if="!layers.length" class="text-[10px] text-ink-faint px-1 py-1">No layers yet.</div>
        </div>
      </div>

      <!-- Looks -->
      <div class="border-t border-white/10">
        <button type="button" class="w-full flex items-center gap-1.5 px-3 py-2.5 text-[11px] text-ink-dim hover:text-ink transition-colors"
          :aria-expanded="showLooks" @click="showLooks = !showLooks">
          <Sparkles :size="12" />
          <span class="flex-1 text-left">Looks</span>
          <span class="ins-eyebrow">{{ LOOK_RECIPES.length }}</span>
          <span class="text-[9px] w-2">{{ showLooks ? '▾' : '▸' }}</span>
        </button>
        <div v-show="showLooks" class="px-3 pb-3 space-y-px">
          <div class="ins-hint mb-2">Inserts after the selected layer.</div>
          <button v-for="look in looks" :key="look.id" type="button"
            class="w-full text-left px-2 py-1.5 rounded-sm hover:bg-white/5 group" @click="applyLookToSelection(look)">
            <span class="block text-[11px] text-ink group-hover:text-signal">{{ look.name }}</span>
            <span class="block text-[10px] text-ink-faint">{{ look.blurb }}</span>
          </button>
        </div>
      </div>
    </div>

    <div class="p-3 border-t border-white/10">
      <button type="button" class="ins-chip w-full flex items-center justify-center gap-1.5" @click="emit('blank')">
        <Plus :size="11" /> Blank composition
      </button>
    </div>
  </div>
</template>
