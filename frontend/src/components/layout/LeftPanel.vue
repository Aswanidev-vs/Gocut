<script setup>
import { computed } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import { Video, Music, Type, Smile, Sparkles, ArrowRightLeft } from 'lucide-vue-next'
import AssetPool from '../panels/AssetPool.vue'
import TextPanel from '../panels/TextPanel.vue'
import StickerPanel from '../panels/StickerPanel.vue'
import TransitionsPanel from '../panels/TransitionsPanel.vue'
import FiltersPanel from '../panels/FiltersPanel.vue'
import AudioPanel from '../panels/AudioPanel.vue'
import DesignPanel from '../panels/DesignPanel.vue'

const uiStore = useUiStore()

const tabs = [
  { id: 'media',       label: 'Media',       icon: Video },
  { id: 'audio',       label: 'Audio',       icon: Music },
  { id: 'text',        label: 'Text',        icon: Type },
  { id: 'stickers',    label: 'Stickers',    icon: Smile },
  { id: 'fx',          label: 'Effects',     icon: Sparkles },
  // { id: 'design',      label: 'Design',      icon: Palette },
  { id: 'transitions', label: 'Transitions', icon: ArrowRightLeft },
]

const activeComponent = computed(() => {
  switch (uiStore.activePanelTab) {
    case 'media':       return AssetPool
    case 'audio':       return AudioPanel
    case 'text':        return TextPanel
    case 'stickers':    return StickerPanel
    case 'fx':          return FiltersPanel
    case 'design':      return DesignPanel
    case 'transitions': return TransitionsPanel
    default:            return AssetPool
  }
})
</script>

<template>
  <div class="bg-panel border-r border-white/10 flex flex-col overflow-hidden flex-shrink-0">
    <!-- Tab bar: three columns × two rows, so no label truncates at 260px -->
    <div class="grid grid-cols-3 gap-1 p-1.5 border-b border-white/10 flex-shrink-0">
      <button
        v-for="t in tabs"
        :key="t.id"
        class="flex min-w-0 flex-col items-center justify-center gap-1 rounded-[6px] border border-transparent px-1 py-1.5 text-[10px] font-medium leading-none transition-colors"
        :class="uiStore.activePanelTab === t.id
          ? 'bg-accent/10 border-accent/30 text-accent'
          : 'text-ink-faint hover:text-ink hover:bg-white/[0.06]'"
        :title="t.label"
        @click="uiStore.setActivePanelTab(t.id)"
      >
        <component :is="t.icon" :size="14" class="flex-shrink-0" />
        <span class="w-full truncate text-center leading-none">{{ t.label }}</span>
      </button>
    </div>

    <!-- Active panel content (each panel owns its own search where needed) -->
    <div class="flex-1 overflow-y-auto">
      <component :is="activeComponent" />
    </div>
  </div>
</template>
