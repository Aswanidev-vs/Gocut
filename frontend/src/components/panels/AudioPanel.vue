<script setup>
import { computed } from 'vue'
import { useProjectStore } from '../../stores/projectStore'
import { useTimelineStore } from '../../stores/timelineStore'
import { OpenFilePicker } from '../../lib/wails'
import { Music, Plus, Volume2, VolumeX, Waves, Sparkles, Repeat, AudioLines, ArrowDownToLine } from 'lucide-vue-next'
import Waveform from '../common/Waveform.vue'

const projectStore = useProjectStore()
const timelineStore = useTimelineStore()

const audioAssets = computed(() =>
  (projectStore.project?.assets || []).filter(a => a.type === 'audio')
)

async function pickAudio() {
  try {
    const paths = await OpenFilePicker([{ name: 'Audio', extensions: ['mp3', 'wav', 'aac', 'flac'] }])
    if (!paths || paths.length === 0) return
    await projectStore.importMedia(paths)
  } catch (e) {
    // ignore
  }
}

function addToTimeline(asset) {
  timelineStore.addClip({
    assetId: asset.id,
    trackType: 'audio',
    startTime: timelineStore.currentTime,
    duration: asset.duration || 30,
  })
}

// ---- Selected audio clip ----
const selectedClip = computed(() => timelineStore.selectedClips[0] || null)
const selectedTrack = computed(() => {
  const c = selectedClip.value
  if (!c) return null
  return timelineStore.tracks.find(t => t.id === c.trackId) || null
})
const selectedAsset = computed(() => {
  const c = selectedClip.value
  if (!c) return null
  return projectStore.getAsset(c.assetId)
})
const isAudioClip = computed(() => selectedTrack.value?.type === 'audio')

function setClip(key, val) {
  if (!selectedClip.value) return
  timelineStore.updateClip(selectedClip.value.id, { [key]: val })
}

const volumePct = computed({
  get: () => Math.round((selectedClip.value?.volume ?? 1) * 100),
  set: (v) => setClip('volume', Math.max(0, Math.min(2, (Number(v) || 0) / 100))),
})

function toggleMute() {
  const t = selectedTrack.value
  if (!t) return
  t.muted = !t.muted
  projectStore.markDirty()
}

const fadeInSeconds = computed({
  get: () => {
    const tr = selectedClip.value?.transition
    if (tr && tr.type && tr.type !== 'none') return tr.duration || 0
    return 0
  },
  set: (v) => {
    if (!selectedClip.value) return
    const d = Math.max(0, Number(v) || 0)
    if (d <= 0) {
      timelineStore.updateClip(selectedClip.value.id, { transition: { type: 'none' } })
    } else {
      timelineStore.updateClip(selectedClip.value.id, { transition: { type: 'fade', duration: d } })
    }
  },
})

function toggleClass(on) {
  return on
    ? 'border-accent text-accent bg-accent/10'
    : 'border-white/10 text-text-secondary hover:border-accent/40'
}
</script>

<template>
  <div class="flex flex-col">
    <div class="flex items-center justify-between gap-2 h-9 px-3 border-b border-white/10 shrink-0">
      <span class="ins-eyebrow">Audio</span>
      <span class="ins-eyebrow">{{ audioAssets.length }}</span>
    </div>

    <div class="p-3 flex flex-col gap-3">
      <!-- Keep existing audio import behavior intact -->
      <button
        class="ins-chip flex items-center justify-center gap-1.5 w-full"
        @click="pickAudio"
      >
        <Plus :size="11" /> Add audio
      </button>

      <div v-if="audioAssets.length === 0" class="ins-hint text-center py-4">
        No audio imported yet
      </div>

      <div v-else class="flex flex-col gap-2">
        <div
          v-for="a in audioAssets"
          :key="a.id"
          class="rounded-md border border-white/10 bg-surface-app p-2 hover:border-white/20 hover:bg-white/[0.03] transition-colors cursor-pointer"
          @dblclick="addToTimeline(a)"
        >
          <div class="flex items-center gap-1.5 mb-1.5">
            <Music :size="11" class="text-ink-faint shrink-0" />
            <span class="text-[10px] text-ink truncate flex-1" :title="a.path">{{ (a.path || '').split(/[\\/]/).pop() }}</span>
          </div>
          <!-- Asset-level waveform (SVG) -->
          <div class="h-6 flex items-center bg-surface-well border border-white/10 rounded p-0.5">
            <Waveform v-if="a.waveform && a.waveform.length" :samples="a.waveform" />
            <div v-else class="text-[9px] text-ink-faint italic w-full text-center">generating…</div>
          </div>
        </div>
      </div>

      <!-- Selected audio clip editing controls -->
      <template v-if="isAudioClip">
        <section class="rounded-md border border-white/10 bg-surface-app p-3 flex flex-col gap-3">
          <div class="flex items-center gap-1.5">
            <AudioLines :size="11" class="text-ink-faint" />
            <span class="ins-eyebrow">Selected audio clip</span>
          </div>

          <!-- Waveform of the clip's asset (500 samples) -->
          <div class="ins-meter h-20 p-1">
            <Waveform v-if="selectedAsset && selectedAsset.waveform && selectedAsset.waveform.length" :samples="selectedAsset.waveform" />
            <div v-else class="w-full h-full flex items-center justify-center text-[10px] text-ink-faint italic">No waveform</div>
          </div>

          <!-- Volume -->
          <div class="ins-field">
            <div class="ins-field-head">
              <span class="ins-label">Volume</span>
              <span class="ins-num text-[10px]">{{ volumePct }}%</span>
            </div>
            <div class="ins-row">
              <Volume2 :size="12" class="text-ink-faint shrink-0" />
              <input type="range" min="0" max="200" step="1" v-model.number="volumePct" class="ins-range flex-1" aria-label="Volume" />
              <input type="number" min="0" max="200" step="1" v-model.number="volumePct"
                class="ins-input w-[64px]" aria-label="Volume percent" />
            </div>
          </div>

          <!-- Mute (track-level) -->
          <button
            class="ins-chip w-full flex items-center justify-center gap-1.5"
            :class="toggleClass(selectedTrack?.muted)"
            :aria-pressed="!!selectedTrack?.muted"
            @click="toggleMute"
          >
            <VolumeX v-if="selectedTrack?.muted" :size="11" />
            <Volume2 v-else :size="11" />
            {{ selectedTrack?.muted ? 'Muted (track)' : 'Mute track' }}
          </button>

          <!-- Toggles -->
          <div class="grid grid-cols-2 gap-2">
            <button
              class="ins-chip flex items-center justify-center gap-1"
              :class="toggleClass(selectedClip?.normalize)"
              :aria-pressed="!!selectedClip?.normalize"
              @click="setClip('normalize', !selectedClip?.normalize)"
            >
              <Waves :size="11" /> Normalize
            </button>
            <button
              class="ins-chip flex items-center justify-center gap-1"
              :class="toggleClass(selectedClip?.noiseReduction)"
              :aria-pressed="!!selectedClip?.noiseReduction"
              @click="setClip('noiseReduction', !selectedClip?.noiseReduction)"
            >
              <Sparkles :size="11" /> Noise red.
            </button>
            <button
              class="ins-chip flex items-center justify-center gap-1"
              :class="toggleClass(selectedClip?.loop)"
              :aria-pressed="!!selectedClip?.loop"
              @click="setClip('loop', !selectedClip?.loop)"
            >
              <Repeat :size="11" /> BGM loop
            </button>
            <button
              class="ins-chip flex items-center justify-center gap-1"
              :class="toggleClass(selectedClip?.duck)"
              :aria-pressed="!!selectedClip?.duck"
              @click="setClip('duck', !selectedClip?.duck)"
            >
              <ArrowDownToLine :size="11" /> Duck
            </button>
          </div>

          <!-- Fade In -->
          <div class="ins-field">
            <div class="ins-field-head">
              <label class="ins-label" for="audio-fade-in">Fade in (s)</label>
            </div>
            <input id="audio-fade-in" type="number" min="0" max="60" step="0.1" v-model.number="fadeInSeconds"
              class="ins-input" />
            <div class="ins-hint">
              0 = none. Sets clip.Transition = { type:'fade', duration }.
            </div>
          </div>
        </section>
      </template>

      <div v-else-if="selectedClip" class="ins-hint text-center py-2">
        Select an audio clip to edit its sound.
      </div>
    </div>
  </div>
</template>
