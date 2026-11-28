<script setup>
import { computed, ref } from 'vue'
import { useTimelineStore } from '../../stores/timelineStore'
import { useProjectStore } from '../../stores/projectStore'
import { useUiStore } from '../../stores/uiStore'
import { Plus, ZoomIn, ZoomOut, Maximize2, Link2, Scissors, Trash2, Volume2, VolumeX, Lock, Unlock, Video, Music, Type, Smile, Sparkles, Magnet, Image as ImageIcon, PictureInPicture } from 'lucide-vue-next'
import TimelineRuler from './TimelineRuler.vue'
import Track from './Track.vue'
import Playhead from './Playhead.vue'

const timelineStore = useTimelineStore()
const projectStore = useProjectStore()
const uiStore = useUiStore()

// Pixels of scrollable timeline area. The container is the entire bottom panel
// minus the toolbar (40px) minus the ruler (28px).
const TRACK_HEIGHT = 56
const TRACK_HEADER_WIDTH = 96

const visibleDuration = computed(() => Math.max(timelineStore.duration + 10, 30))
const totalWidth = computed(() => visibleDuration.value * timelineStore.zoom)

// Display order for the timeline rows. The new image track sits in the
// main composition area (between video and audio) and the pip (picture-
// in-picture) track is drawn on top of everything else.
const trackOrder = ['image', 'video', 'audio', 'pip', 'text', 'sticker', 'fx']

const tracksByType = computed(() => {
  const map = {}
  for (const t of timelineStore.tracks) {
    if (!map[t.type]) map[t.type] = []
    map[t.type].push(t)
  }
  return map
})

function rowTrackCount(type) {
  return Math.max(1, tracksByType.value[type]?.length || 0)
}

function rowHeight(type) {
  return TRACK_HEIGHT * rowTrackCount(type)
}

function addTrackOfType(type) {
  timelineStore.addTrack(type)
  projectStore.markDirty()
  uiStore.addToast(`Added ${type} track`, 'success', 1000)
}

function removeTrack(track) {
  timelineStore.removeTrack(track.id)
  projectStore.markDirty()
}

function toggleMute(track) {
  track.muted = !track.muted
  projectStore.markDirty()
}

function toggleLock(track) {
  track.locked = !track.locked
  projectStore.markDirty()
}

// Track headers are grouped by type. These helpers control every track in a
// group at once, so the toggle is always visible even with stacked tracks.
const TYPE_HUES = {
  image: '#8C7A5E', video: '#4F6D8F', audio: '#5E8C73', pip: '#4E8C8C',
  text: '#8E6BA0', sticker: '#A8667A', fx: '#8A8F4E',
}
function tracksOf(type) { return tracksByType.value[type] || [] }
function isTypeMuted(type) { const list = tracksOf(type); return list.length > 0 && list.every(t => t.muted) }
function isTypeLocked(type) { const list = tracksOf(type); return list.length > 0 && list.every(t => t.locked) }
function toggleTypeMute(type) {
  const next = !isTypeMuted(type)
  tracksOf(type).forEach(t => { t.muted = next })
  projectStore.markDirty()
}
function toggleTypeLock(type) {
  const next = !isTypeLocked(type)
  tracksOf(type).forEach(t => { t.locked = next })
  projectStore.markDirty()
}

// Wheel-zoom on the timeline
const timelineBody = ref(null)
function onWheel(e) {
  if (e.ctrlKey || e.metaKey) {
    e.preventDefault()
    const factor = e.deltaY < 0 ? 1.15 : 0.87
    timelineStore.zoomBy(factor)
  }
}

// Drop onto empty track rows (auto-create track + add clip)
const emptyRowDragOver = ref(null) // which track type is hovered

function onEmptyRowDragOver(e, type) {
  if (e.dataTransfer.types.includes('application/x-gocut-asset')) {
    e.preventDefault()
    e.dataTransfer.dropEffect = 'copy'
    emptyRowDragOver.value = type
  }
}

function onEmptyRowDragLeave(type) {
  if (emptyRowDragOver.value === type) emptyRowDragOver.value = null
}

function onEmptyRowDrop(e, type) {
  e.preventDefault()
  emptyRowDragOver.value = null
  const assetId = e.dataTransfer.getData('application/x-gocut-asset')
  if (!assetId) return
  const asset = projectStore.getAsset(assetId)
  if (!asset) return
  // Compute drop time from clientX relative to the scrollable timeline container.
  // e.offsetX can be undefined in Wails WebView2 DragEvent, causing NaN → 0.
  const scrollContainer = document.querySelector('.timeline-content')
  const rect = scrollContainer ? scrollContainer.getBoundingClientRect() : e.currentTarget.getBoundingClientRect()
  const scrollLeft = scrollContainer ? scrollContainer.scrollLeft : 0
  const px = Math.max(0, e.clientX - rect.left + scrollLeft)
  const time = px / timelineStore.zoom
  // Auto-create the track if it doesn't exist
  let track = timelineStore.getTrackByType(type)
  if (!track) track = timelineStore.addTrack(type)
  timelineStore.addClip({
    assetId: asset.id,
    trackId: track.id,
    startTime: time,
    duration: asset.duration || 3,
  })
  if (asset.type === 'video' && type === 'video') {
    timelineStore.addClip({
      assetId: asset.id,
      trackType: 'audio',
      startTime: time,
      duration: asset.duration || 3,
    })
  }
  projectStore.markDirty()
  timelineStore.setCurrentTime(time)
  uiStore.addToast(`Added to ${type} track`, 'success', 1200)
}

function splitSelectedAtPlayhead() {
  if (timelineStore.selectedClips.length === 0) {
    uiStore.addToast('Select a clip to split', 'warn')
    return
  }
  for (const c of timelineStore.selectedClips) {
    timelineStore.splitClipAt(c.id, timelineStore.currentTime)
  }
  uiStore.addToast('Split', 'success', 1000)
}

function deleteSelected() {
  if (timelineStore.selectedClips.length === 0) return
  timelineStore.removeSelected()
}

// Lucide icon components keyed by track type. The new image and pip
// entries use the dedicated Image and PictureInPicture icons.
const typeIcons = {
  video:   Video,
  audio:   Music,
  image:   ImageIcon,
  pip:     PictureInPicture,
  text:    Type,
  sticker: Smile,
  fx:      Sparkles,
}
</script>

<template>
  <div class="bg-panel border-t border-white/10 flex flex-col flex-shrink-0 select-none">
    <!-- Toolbar -->
    <div class="h-10 bg-panel border-b border-white/10 flex items-center px-2 gap-1 flex-shrink-0">
      <div class="flex items-center gap-0.5">
        <button
          v-for="(type, i) in trackOrder"
          :key="type"
          class="flex items-center gap-1 px-1.5 py-1 rounded text-[10px] text-text-secondary hover:text-text-primary hover:bg-white/10 transition-colors"
          :title="`Add ${type} track`" :aria-label="`Add ${type} track`"
          @click="addTrackOfType(type)"
        >
          <component :is="typeIcons[type]" :size="11" />
          <Plus :size="9" />
        </button>
      </div>

      <div class="h-5 w-px bg-white/10 mx-1" />

      <button
        class="flex items-center gap-1 px-2 py-1 rounded text-[10px] text-text-secondary hover:text-text-primary hover:bg-white/10 transition-colors"
        @click="splitSelectedAtPlayhead"
        title="Split at playhead"
      >
        <Scissors :size="11" /> Split
      </button>
      <button
        class="flex items-center gap-1 px-2 py-1 rounded text-[10px] transition-colors"
        :class="timelineStore.activeTool === 'razor' ? 'text-accent bg-accent/10' : 'text-text-secondary hover:text-text-primary hover:bg-white/10'"
        @click="timelineStore.setActiveTool(timelineStore.activeTool === 'razor' ? 'select' : 'razor')"
        title="Razor Tool (C)"
      >
        <Scissors :size="11" /> Razor
      </button>
      <button
        class="flex items-center gap-1 px-2 py-1 rounded text-[10px] text-text-secondary hover:text-text-primary hover:bg-white/10 transition-colors"
        @click="deleteSelected"
        title="Delete (Del)"
      >
        <Trash2 :size="11" /> Delete
      </button>

      <div class="h-5 w-px bg-white/10 mx-1" />

      <button
        class="p-1 rounded text-text-secondary hover:text-text-primary hover:bg-white/10 transition-colors"
        @click="timelineStore.setZoom(timelineStore.zoom - 10)"
        title="Zoom out"
      >
        <ZoomOut :size="12" />
      </button>
      <div class="font-jetbrains-mono text-[10px] tabular-nums text-signal w-14 text-center">{{ Math.round(timelineStore.zoom) }}px/s</div>
      <button
        class="p-1 rounded text-text-secondary hover:text-text-primary hover:bg-white/10 transition-colors"
        @click="timelineStore.setZoom(timelineStore.zoom + 10)"
        title="Zoom in"
      >
        <ZoomIn :size="12" />
      </button>
      <button
        class="p-1 rounded text-text-secondary hover:text-text-primary hover:bg-white/10 transition-colors"
        @click="timelineStore.setZoom(50)"
        title="Zoom to fit"
      >
        <Maximize2 :size="12" />
      </button>

      <div class="h-5 w-px bg-white/10 mx-1" />

      <button
        class="p-1 rounded transition-colors"
        :class="timelineStore.snapEnabled ? 'text-accent bg-accent/10' : 'text-text-secondary hover:text-text-primary hover:bg-white/10'"
        @click="timelineStore.snapEnabled = !timelineStore.snapEnabled"
        title="Snap (S)"
      >
        <Magnet :size="12" />
      </button>
      <button
        class="p-1 rounded transition-colors"
        :class="timelineStore.rippleDelete ? 'text-accent bg-accent/10' : 'text-text-secondary hover:text-text-primary hover:bg-white/10'"
        @click="timelineStore.rippleDelete = !timelineStore.rippleDelete"
        title="Ripple delete"
      >
        <Link2 :size="12" />
      </button>

      <div class="flex-1" />

      <div class="text-[10px] text-ink-faint font-jetbrains-mono tabular-nums">
        {{ timelineStore.clips.length }} clips · {{ timelineStore.tracks.length }} tracks
      </div>
    </div>

    <!-- Timeline body: header column + scrollable content.
         The header column and the body column must render with the
         EXACT same row heights for every track type — otherwise the
         icons on the left drift up/down relative to the timeline rows
         on the right when the panel is narrow.
         We achieve this by:
           * using a CSS grid where every cell is `h-14` (== TRACK_HEIGHT),
           * forcing `flex-shrink-0` so cells never collapse below 56px,
           * keeping the body row as a flex column of `h-14` slots that
             stack vertically when multiple tracks of the same type exist. -->
    <div class="flex-1 flex overflow-hidden">
      <!-- Track headers column -->
      <div class="w-28 bg-bg/40 border-r border-white/10 flex-shrink-0 flex flex-col">
        <div class="h-7 border-b border-white/10 flex-shrink-0 flex items-center px-2">
          <span class="text-[9px] uppercase tracking-[0.14em] text-ink-faint font-jetbrains-mono">Tracks</span>
        </div>
        <div
          v-for="type in trackOrder"
          :key="type"
          class="relative flex items-center gap-1.5 px-2 border-b border-white/10 text-[10px] text-text-secondary whitespace-nowrap overflow-hidden flex-shrink-0"
          :style="{ height: rowHeight(type) + 'px' }"
        >
          <span class="absolute inset-y-0 left-0 w-[2px]" :style="{ background: TYPE_HUES[type] }" />
          <component :is="typeIcons[type]" :size="12" :style="{ color: TYPE_HUES[type] }" class="flex-shrink-0 ml-0.5" />
          <span class="capitalize truncate">{{ type }}</span>
          <span class="ins-kbd text-[8px] px-1 flex-shrink-0">{{ tracksByType[type]?.length || 0 }}</span>
          <div v-if="tracksByType[type]?.length" class="ml-auto flex items-center gap-0.5 flex-shrink-0">
            <button type="button" class="ins-icon-btn !w-5 !h-5" :class="isTypeMuted(type) ? 'text-danger' : ''"
              :title="isTypeMuted(type) ? `Unmute ${type}` : `Mute ${type}`" :aria-label="`Mute ${type} tracks`"
              @click="toggleTypeMute(type)">
              <VolumeX v-if="isTypeMuted(type)" :size="11" />
              <Volume2 v-else :size="11" />
            </button>
            <button type="button" class="ins-icon-btn !w-5 !h-5" :class="isTypeLocked(type) ? 'is-active' : ''"
              :title="isTypeLocked(type) ? `Unlock ${type}` : `Lock ${type}`" :aria-label="`Lock ${type} tracks`"
              @click="toggleTypeLock(type)">
              <Lock v-if="isTypeLocked(type)" :size="11" />
              <Unlock v-else :size="11" />
            </button>
          </div>
        </div>
      </div>

      <!-- Scrollable content: ruler + tracks -->
      <div
        ref="timelineBody"
        class="timeline-content flex-1 overflow-x-auto overflow-y-hidden"
        @wheel="onWheel"
      >
        <div
          class="relative"
          :style="{ width: totalWidth + 'px', minWidth: '100%' }"
        >
          <TimelineRuler :duration="visibleDuration" />

          <div class="relative">
            <div
              v-for="type in trackOrder"
              :key="type"
              class="border-b border-white/10 flex-shrink-0"
              :style="{ height: rowHeight(type) + 'px' }"
            >
              <Track
                v-if="tracksByType[type]?.length"
                v-for="track in tracksByType[type]"
                :key="track.id"
                :track="track"
                :track-meta="timelineStore.TRACK_TYPES[type]"
                :duration="visibleDuration"
                class="h-14"
              />
              <div
                v-if="!tracksByType[type]?.length"
                class="h-full flex items-center justify-center text-[10px] text-text-secondary/40 italic transition-colors"
                :class="emptyRowDragOver === type ? 'bg-accent/10 text-accent' : ''"
                @dragover="(e) => onEmptyRowDragOver(e, type)"
                @dragleave="onEmptyRowDragLeave(type)"
                @drop="(e) => onEmptyRowDrop(e, type)"
              >
                {{ emptyRowDragOver === type ? `Drop here to add to ${type} track` : `${type} track — drag a clip here or use + above` }}
              </div>
            </div>
            <Playhead :duration="visibleDuration" />
            <!-- Snap indicator shown while dragging a clip that snapped -->
            <div
              v-if="timelineStore.snapGuideTime !== null"
              class="absolute top-0 bottom-0 z-30 pointer-events-none w-px bg-signal shadow-[0_0_6px_rgba(240,180,41,0.6)]"
              :style="{ left: timelineStore.snapGuideTime * timelineStore.zoom + 'px' }"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
