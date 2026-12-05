<script setup>
import { computed } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { usePlayerStore } from '../../stores/playerStore'
import { Film, Music, Type } from 'lucide-vue-next'

const timeline = useTimelineStore()
const project = useProjectStore()
const player = usePlayerStore()

const clips = computed(() => [...timeline.clips].sort((a, b) => a.startTime - b.startTime).slice(0, 24))
const span = computed(() => Math.max(...clips.value.map(c => c.startTime + c.duration), 1))
const total = computed(() => timeline.duration || span.value)
function color(clip) {
  if (clip.textProps) return '142,107,160'
  const asset = project.getAsset(clip.assetId)
  return asset?.type === 'audio' ? '94,140,115' : '79,109,143'
}
function select(clip) {
  timeline.selectClip(clip.id)
  timeline.setCurrentTime(clip.startTime)
  player.seek(clip.startTime)
}
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden">
    <div class="h-7 flex-shrink-0 flex items-center gap-2 px-3 bg-surface-raised border-b border-white/10">
      <span class="ins-card-title">Grade clips</span>
      <span class="ins-eyebrow">{{ clips.length }} clips</span>
      <div class="flex-1" />
      <span class="ins-kbd">click clip to grade</span>
    </div>
    <div class="flex-1 overflow-x-auto overflow-y-hidden p-2">
      <div class="flex gap-2 h-full min-w-max">
        <button v-for="clip in clips" :key="clip.id" type="button"
          class="relative h-full min-w-28 rounded-sm border px-2 py-1.5 text-left overflow-hidden transition-colors"
          :style="{
            width: Math.max(112, ((clip.duration / total) * 900)) + 'px',
            background: `rgba(${color(clip)},0.28)`,
            borderColor: timeline.selectedClips.some(c => c.id === clip.id) ? '#00D4FF' : 'rgba(255,255,255,0.12)',
          }"
          :title="`Grade clip at ${clip.startTime.toFixed(1)}s`" @click="select(clip)">
          <span class="relative z-10 flex items-center gap-1.5">
            <Type v-if="clip.textProps" :size="10" />
            <Music v-else-if="project.getAsset(clip.assetId)?.type === 'audio'" :size="10" />
            <Film v-else :size="10" />
            <span class="text-[10px] text-white truncate">{{ (project.getAsset(clip.assetId)?.path || clip.textProps?.text || 'Clip').split(/[\\/]/).pop() }}</span>
          </span>
          <span class="relative z-10 text-[9px] font-jetbrains-mono text-white/60">{{ clip.startTime.toFixed(1) }}s · {{ clip.duration.toFixed(1) }}s</span>
        </button>
        <div v-if="!clips.length" class="h-full grid place-items-center text-[10px] text-ink-faint px-4">No clips on the timeline.</div>
      </div>
    </div>
  </div>
</template>
