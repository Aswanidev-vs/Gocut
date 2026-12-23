import { watch, onMounted, onUnmounted, nextTick } from 'vue'

const FOCUSABLE_SELECTOR = 'button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])'

export function useFocusTrap(containerRef, isOpenRef, { onEscape } = {}) {
  let savedFocus = null

  function getFocusable() {
    const el = containerRef?.value
    if (!el) return []
    return Array.from(el.querySelectorAll(FOCUSABLE_SELECTOR)).filter((n) => {
      if (n.disabled) return false
      if (n.getAttribute('aria-hidden') === 'true') return false
      return true
    })
  }

  function handleKeydown(e) {
    if (!isOpenRef?.value) return
    const container = containerRef?.value
    if (!container) return

    if (e.key === 'Escape') {
      if (typeof onEscape === 'function') onEscape(e)
      return
    }

    if (e.key !== 'Tab') return

    const focusable = getFocusable()
    if (focusable.length === 0) {
      e.preventDefault()
      return
    }
    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    const active = document.activeElement

    if (e.shiftKey) {
      if (active === first || !container.contains(active)) {
        e.preventDefault()
        last.focus()
      }
    } else {
      if (active === last || !container.contains(active)) {
        e.preventDefault()
        first.focus()
      }
    }
  }

  watch(
    isOpenRef,
    async (open) => {
      if (open) {
        savedFocus = document.activeElement
        await nextTick()
        const focusable = getFocusable()
        if (focusable.length) focusable[0].focus()
      } else {
        if (savedFocus && typeof savedFocus.focus === 'function') {
          try { savedFocus.focus() } catch (_) {}
        }
        savedFocus = null
      }
    },
    { flush: 'post' }
  )

  onMounted(() => {
    window.addEventListener('keydown', handleKeydown)
  })
  onUnmounted(() => {
    window.removeEventListener('keydown', handleKeydown)
  })
}