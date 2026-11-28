<script setup>
import { computed } from 'vue'
import { RECIPES, RECIPE_GROUPS } from '../../lib/designRecipes'
import { ArrowUpRight, Layers3 } from 'lucide-vue-next'

const emit = defineEmits(['recipe', 'blank'])
const starters = computed(() => {
  const perGroup = Math.ceil(8 / RECIPE_GROUPS.length)
  return RECIPE_GROUPS
    .flatMap(g => RECIPES.filter(r => r.group === g).slice(0, perGroup))
    .slice(0, 8)
})
</script>

<template>
  <div class="w-full h-full overflow-y-auto flex items-start justify-center px-6 py-8">
    <div class="w-full max-w-2xl">
      <div class="mb-4">
        <div class="ins-eyebrow mb-2">Empty composition</div>
        <h2 class="text-xl font-semibold text-ink tracking-tight">Start with a move.</h2>
        <p class="text-[11px] text-ink-dim mt-1.5 max-w-lg leading-relaxed">
          Pick a ready-made animation and it lands on the stage with its layers and keyframes already built.
        </p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <button v-for="r in starters" :key="r.id" type="button"
          class="text-left px-3 py-2.5 rounded-md bg-surface-panel border border-white/10 hover:border-accent/40 hover:bg-surface-raised transition-colors group"
          @click="emit('recipe', r.id)">
          <div class="flex items-center justify-between gap-2">
            <span class="text-[12px] text-ink group-hover:text-accent">{{ r.name }}</span>
            <ArrowUpRight :size="12" class="text-ink-faint group-hover:text-accent" />
          </div>
          <div class="text-[10px] text-ink-faint mt-0.5 leading-snug">{{ r.blurb }}</div>
          <div class="ins-eyebrow mt-2">{{ r.group }}</div>
        </button>
      </div>

      <div class="mt-5 flex items-center justify-between gap-3 border-t border-white/10 pt-4">
        <span class="text-[11px] text-ink-faint">Want to build it yourself?</span>
        <button type="button" class="ins-chip flex items-center gap-1.5" @click="emit('blank')">
          <Layers3 :size="12" /> Blank composition
        </button>
      </div>
    </div>
  </div>
</template>
