import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useDesignStore } from './designStore'
import { useUiStore } from './uiStore'

export const useDesignHistoryStore = defineStore('designHistory', () => {
  const undoStack = ref([])
  const redoStack = ref([])
  const isExecuting = ref(false)
  const MAX_HISTORY = 50

  const canUndo = computed(() => undoStack.value.length > 1)
  const canRedo = computed(() => redoStack.value.length > 0)

  function pushSnapshot() {
    if (isExecuting.value) return

    const snapshot = useDesignStore().serialize()
    if (undoStack.value.length > 0) {
      const lastSnapshot = undoStack.value[undoStack.value.length - 1]
      if (JSON.stringify(lastSnapshot) === JSON.stringify(snapshot)) return
    }

    undoStack.value.push(snapshot)
    if (undoStack.value.length > MAX_HISTORY) undoStack.value.shift()
    redoStack.value = []
  }

  // Batch compound operations (applying a recipe, rewiring a node) into one
  // undo step instead of one per internal mutation.
  function beginBatch() {
    isExecuting.value = true
  }

  function endBatch() {
    isExecuting.value = false
    pushSnapshot()
  }

  function undo() {
    if (!canUndo.value || isExecuting.value) return
    isExecuting.value = true
    redoStack.value.push(undoStack.value.pop())
    useDesignStore().deserialize(undoStack.value[undoStack.value.length - 1])
    useUiStore().addToast('Undo', 'info', 900)
    isExecuting.value = false
  }

  function redo() {
    if (!canRedo.value || isExecuting.value) return
    isExecuting.value = true
    const nextState = redoStack.value.pop()
    undoStack.value.push(nextState)
    useDesignStore().deserialize(nextState)
    useUiStore().addToast('Redo', 'info', 900)
    isExecuting.value = false
  }

  function clearHistory() {
    undoStack.value = []
    redoStack.value = []
    isExecuting.value = false
  }

  return {
    undoStack,
    redoStack,
    canUndo,
    canRedo,
    pushSnapshot,
    beginBatch,
    endBatch,
    undo,
    redo,
    clearHistory,
  }
})
