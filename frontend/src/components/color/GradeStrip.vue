<script setup>
import { computed } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { usePlayerStore } from '../../stores/playerStore'
import { Film, Music, Type } from 'lucide-vue-next'

const timeline = useTimelineStore()
const project = useProjectStore()
const player = usePlayerStore()

const visualTrackIds = computed(() => new Set(timeline.tracks.filter(t => t.type !== 'audio').map(t => t.id)))
const clips = computed(() => [...timeline.clips]
  .filter(c => visualTrackIds.value.has(c.trackId))
  .sort((a, b) => a.startTime - b.startTime)
  .slice(0, 24))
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
    <div class="h-7 flex-shrink-0 flex items-center gap-2 px-3 border-b border-white/10">
      <span class="text-[9px] font-jetbrains-mono uppercase tracking-[0.1em] text-ink-faint">Grade clips</span>
      <span class="ins-kbd">{{ clips.length }} clips</span>
      <span class="ins-kbd ml-auto whitespace-nowrap">click clip to grade</span>
    </div>
    <div class="flex-1 overflow-x-auto overflow-y-hidden p-2">
      <div class="flex gap-2 h-full min-w-max">
        <button v-for="clip in clips" :key="clip.id" type="button"
          class="group relative h-full min-w-28 rounded-[6px] border px-2 py-1.5 text-left overflow-hidden transition-colors"
          :style="{
            width: Math.max(112, ((clip.duration / total) * 900)) + 'px',
            background: timeline.selectedClips.some(c => c.id === clip.id) ? 'rgb(var(--accent) / 0.1)' : `rgba(${color(clip)},0.14)`,
            borderColor: timeline.selectedClips.some(c => c.id === clip.id) ? 'rgb(var(--accent) / 0.4)' : `rgba(${color(clip)},0.32)`,
          }"
          :title="`Grade clip at ${clip.startTime.toFixed(1)}s`" @click="select(clip)">
          <span class="absolute inset-0 bg-white/[0.06] opacity-0 group-hover:opacity-100 transition-opacity" />
          <span class="relative z-10 flex items-center gap-1.5">
            <Type v-if="clip.textProps" :size="10" class="text-ink-dim flex-shrink-0" />
            <Music v-else-if="project.getAsset(clip.assetId)?.type === 'audio'" :size="10" class="text-ink-dim flex-shrink-0" />
            <Film v-else :size="10" class="text-ink-dim flex-shrink-0" />
            <span class="min-w-0 text-[10px] text-ink truncate">{{ (project.getAsset(clip.assetId)?.path || clip.textProps?.text || 'Clip').split(/[\\/]/).pop() }}</span>
          </span>
          <span class="relative z-10 block mt-1 text-[9px] font-jetbrains-mono text-ink-dim truncate">{{ clip.startTime.toFixed(1) }}s · {{ clip.duration.toFixed(1) }}s</span>
        </button>
        <div v-if="!clips.length" class="h-full grid place-items-center px-4">
          <span class="ins-sub">No clips on the timeline.</span>
        </div>
      </div>
    </div>
  </div>
</template>
