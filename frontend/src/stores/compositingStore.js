import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useCompositingStore = defineStore('compositing', () => {
  const isRendering = ref(false)
  const lastError = ref(null)
  const renderTime = ref(0) // ms per frame
  const nodeOutputs = ref(new Map())

  function setRendering(val) {
    isRendering.value = val
  }

  function setError(err) {
    lastError.value = err
  }

  function clearError() {
    lastError.value = null
  }

  function setRenderTime(ms) {
    renderTime.value = ms
  }

  function setNodeOutputs(outputs) {
    nodeOutputs.value = outputs
  }

  return {
    isRendering,
    lastError,
    renderTime,
    nodeOutputs,
    setRendering,
    setError,
    clearError,
    setRenderTime,
    setNodeOutputs,
  }
})
