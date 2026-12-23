<script setup>
import { computed, ref } from 'vue'
import { useProjectStore } from '../../stores/projectStore'
import { useTimelineStore } from '../../stores/timelineStore'
import { useUiStore } from '../../stores/uiStore'
import { OpenFilePicker } from '../../lib/wails'
import { Plus, Upload, Video, Music, Image as ImageIcon, FileText, X } from 'lucide-vue-next'

const projectStore = useProjectStore()
const timelineStore = useTimelineStore()
const uiStore = useUiStore()

const isImporting = ref(false)
const filter = ref('all')
const search = ref('')

const extensions = {
  video: { name: 'Video', extensions: ['mp4', 'mov', 'avi', 'mkv', 'webm', 'ts', 'm4v'] },
  audio: { name: 'Audio', extensions: ['mp3', 'wav', 'aac', 'flac', 'ogg', 'm4a', 'wma'] },
  image: { name: 'Image', extensions: ['png', 'jpg', 'jpeg', 'gif', 'webp', 'bmp'] },
}

const assets = computed(() => projectStore.project?.assets || [])

const filteredAssets = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = filter.value === 'all' ? assets.value : assets.value.filter(a => a.type === filter.value)
  if (q) list = list.filter(a => (a.path || '').toLowerCase().includes(q))
  return list
})

const filters = [
  { id: 'all',   label: 'All' },
  { id: 'video', label: 'Video' },
  { id: 'audio', label: 'Audio' },
  { id: 'image', label: 'Image' },
]

const draggingAssetId = ref(null)

function startDragAsset(e, asset) {
  draggingAssetId.value = asset.id
  e.dataTransfer.effectAllowed = 'copy'
  e.dataTransfer.setData('application/x-gocut-asset', asset.id)
  e.dataTransfer.setData('text/plain', asset.path)
}

function endDragAsset() {
  draggingAssetId.value = null
}

// Pick the track that should receive a freshly-imported asset.
// Images go to the dedicated 'image' track (not the main video track)
// so they can be composited independently of the background video.
function trackTypeForAsset(asset) {
  if (asset.type === 'audio') return 'audio'
  if (asset.type === 'image') return 'image'
  return 'video'
}

function placeAssetOnTimeline(asset) {
  timelineStore.addClip({
    assetId: asset.id,
    trackType: trackTypeForAsset(asset),
    startTime: timelineStore.currentTime,
    duration: asset.duration || 3,
  })
  // Video assets always get a paired audio clip so the imported clip
  // plays its sound. Image / audio assets do not get this treatment.
  if (asset.type === 'video') {
    timelineStore.addClip({
      assetId: asset.id,
      trackType: 'audio',
      startTime: timelineStore.currentTime,
      duration: asset.duration || 3,
    })
  }
}

/**
 * Run the actual import + add-to-timeline pipeline once we have a list of
 * absolute file paths. Used by both the picker and drag-and-drop handlers.
 */
async function importPaths(paths) {
  if (!paths || paths.length === 0) return
  isImporting.value = true
  try {
    const imported = await projectStore.importMedia(paths)
    if (imported.length === 0) {
      uiStore.addToast('No files could be imported. Check that ffmpeg can read them.', 'error', 4000)
      return
    }
    for (const asset of imported) {
      placeAssetOnTimeline(asset)
    }
    uiStore.addToast(`Imported ${imported.length} file${imported.length > 1 ? 's' : ''}`, 'success', 2000)
  } catch (err) {
    uiStore.addToast(err?.message || 'Failed to import', 'error', 4000)
  } finally {
    isImporting.value = false
  }
}

async function handleFileDrop(e) {
  e.preventDefault()
  const files = Array.from(e.dataTransfer.files || [])
  // Wails v2 WebView does not always expose absolute paths via
  // dataTransfer.files[i].path. If we got only names, fall back to the
  // picker so the user can still select the files.
  const paths = files
    .map(f => f.path)
    .filter(p => p && (p.includes('\\') || p.includes('/')))
  if (paths.length === 0) {
    uiStore.addToast('Drag-and-drop cannot resolve file paths in this build. Use the Import button.', 'warn', 4000)
    await pickAndImport()
    return
  }
  await importPaths(paths)
}

function onDragOver(e) { e.preventDefault() }
function onDragLeave() {}

async function pickAndImport() {
  isImporting.value = true
  try {
    const allExtensions = [
      ...extensions.video.extensions,
      ...extensions.audio.extensions,
      ...extensions.image.extensions
    ]
    const result = await OpenFilePicker([
      { name: 'All Media', extensions: allExtensions },
      extensions.video,
      extensions.audio,
      extensions.image,
    ])
    // Normalize: the Wails binding returns []string. Be defensive in case
    // a future build returns a single string.
    let paths = []
    if (Array.isArray(result)) paths = result
    else if (typeof result === 'string' && result) paths = [result]
    if (paths.length === 0) return
    await importPaths(paths)
  } catch (err) {
    uiStore.addToast(err?.message || 'Failed to open file picker', 'error')
  } finally {
    isImporting.value = false
  }
}

function addToTimeline(asset) {
  placeAssetOnTimeline(asset)
  uiStore.addToast('Added to timeline', 'success', 1200)
}

function removeAsset(assetId) {
  const ts = useTimelineStore()
  const orphans = ts.clips.filter(c => c.assetId === assetId)
  for (const c of orphans) ts.removeClip(c.id)
  projectStore.removeAsset(assetId)
  uiStore.addToast('Asset removed', 'info', 1200)
}

function assetIcon(type) {
  return { video: Video, audio: Music, image: ImageIcon }[type] || FileText
}

function fileName(path) {
  if (!path) return 'Untitled'
  const sep = path.includes('\\') ? '\\' : '/'
  const last = path.split(sep).pop() || path
  return last
}

function fmtDur(seconds) {
  if (!seconds || isNaN(seconds)) return ''
  const m = Math.floor(seconds / 60)
  const s = Math.floor(seconds % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}
</script>

<template>
  <div
    class="h-full flex flex-col"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="handleFileDrop"
  >
    <div class="flex items-center justify-between gap-2 h-9 px-3 border-b border-white/10 shrink-0">
      <span class="ins-eyebrow">Media</span>
      <div class="flex items-center gap-2">
        <span class="ins-eyebrow">{{ filteredAssets.length }}</span>
        <button
          class="h-7 px-2 rounded-[6px] bg-accent text-surface-app text-[11px] font-medium hover:bg-accent-hover transition-colors flex items-center gap-1"
          @click="pickAndImport"
          :disabled="isImporting"
          title="Import media" aria-label="Import media"
        >
          <Plus :size="11" /> Import
        </button>
      </div>
    </div>

    <div class="px-3 pt-2 pb-1 shrink-0">
      <input v-model="search" type="search" placeholder="Search assets…" aria-label="Search assets"
        class="ins-input font-sans !h-7" />
    </div>

    <div class="flex items-center gap-1 px-3 pt-1 pb-2 flex-wrap shrink-0">
      <button
        v-for="f in filters"
        :key="f.id"
        class="ins-chip"
        :class="filter === f.id ? 'is-active' : ''"
        :aria-pressed="filter === f.id"
        @click="filter = f.id"
      >
        {{ f.label }}
      </button>
    </div>

    <div
      v-if="assets.length === 0"
      class="flex-1 flex flex-col items-center justify-center gap-3 px-6 py-6 text-center"
    >
      <div class="p-3 rounded-md border border-white/10 bg-surface-well flex items-center justify-center">
        <Upload :size="16" class="text-ink-faint" />
      </div>
      <div>
        <div class="text-[11px] text-ink mb-1">Import media to get started</div>
        <div class="ins-sub">MP4, MOV, MKV, WebM, MP3, WAV, PNG, JPG</div>
      </div>
      <button
        class="h-7 px-3 rounded-[6px] bg-accent text-surface-app text-[11px] font-medium hover:bg-accent-hover transition-colors"
        @click="pickAndImport"
        :disabled="isImporting"
      >
        {{ isImporting ? 'Importing…' : 'Choose Files' }}
      </button>
      <div class="flex items-center gap-2">
        <span class="ins-kbd">Double-click</span><span class="ins-hint">a card to add it</span>
      </div>
    </div>

    <div v-else class="flex-1 overflow-y-auto px-3 pb-3">
      <div v-if="filteredAssets.length === 0" class="text-[10px] text-ink-faint text-center py-6">No assets match your search.</div>
      <div class="grid grid-cols-2 gap-2">
        <div
          v-for="asset in filteredAssets"
          :key="asset.id"
          class="group rounded-md bg-surface-app border border-white/10 overflow-hidden hover:border-white/20 hover:bg-white/[0.03] transition-colors cursor-grab active:cursor-grabbing"
          :class="{ 'opacity-50 border-accent/50': draggingAssetId === asset.id }"
          style="content-visibility: auto; contain-intrinsic-size: 0 140px"
          draggable="true"
          @dragstart="(e) => startDragAsset(e, asset)"
          @dragend="endDragAsset"
          @dblclick="addToTimeline(asset)"
        >
          <div class="aspect-video bg-surface-well relative flex items-center justify-center overflow-hidden">
            <img
              v-if="asset.thumbnail"
              :src="`data:image/jpeg;base64,${asset.thumbnail}`"
              class="w-full h-full object-cover"
              :alt="fileName(asset.path)"
            />
            <component v-else :is="assetIcon(asset.type)" :size="20" class="text-ink-faint" />
            <div v-if="asset.duration" class="ins-kbd absolute bottom-1 right-1 bg-surface-app/85">
              {{ fmtDur(asset.duration) }}
            </div>
            <div class="ins-kbd absolute top-1 left-1 uppercase bg-surface-app/85">
              {{ asset.type }}
            </div>
          </div>
          <div class="px-1.5 py-1 flex items-center gap-1">
            <span class="text-[10px] text-ink truncate flex-1" :title="fileName(asset.path)">{{ fileName(asset.path) }}</span>
            <button
              class="ins-icon-btn w-5 h-5 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 hover:!text-danger"
              @click.stop="removeAsset(asset.id)"
              title="Remove" aria-label="Remove asset"
            >
              <X :size="9" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
