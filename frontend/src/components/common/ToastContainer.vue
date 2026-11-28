<script setup>
import { useUiStore } from '../../stores/uiStore'
import { X, Info, CheckCircle2, AlertCircle, AlertTriangle } from 'lucide-vue-next'

const uiStore = useUiStore()

const iconMap = {
  info: Info,
  success: CheckCircle2,
  error: AlertCircle,
  warning: AlertTriangle,
  warn: AlertTriangle,
}
</script>

<template>
  <div class="fixed top-3 right-3 z-50 flex flex-col gap-2 pointer-events-none" role="status" aria-live="polite">
    <TransitionGroup name="toast">
      <div
        v-for="toast in uiStore.toasts"
        :key="toast.id"
        class="bg-panel border border-white/10 rounded px-3 py-2 text-xs text-text-primary shadow-lg flex items-center gap-2 min-w-[220px] pointer-events-auto"
        :class="{
          'border-accent/30': toast.type === 'success',
          'border-danger/30': toast.type === 'error',
          'border-signal/30': toast.type === 'warning' || toast.type === 'warn',
        }"
      >
        <component
          :is="iconMap[toast.type] || Info"
          :size="14"
          :class="{
            'text-accent': toast.type === 'success',
            'text-danger': toast.type === 'error',
            'text-signal': toast.type === 'warning' || toast.type === 'warn',
          }"
        />
        <span class="flex-1">{{ toast.message }}</span>
        <button type="button" aria-label="Dismiss notification" class="p-0.5 rounded hover:bg-white/10 text-text-secondary" @click="uiStore.removeToast(toast.id)">
          <X :size="10" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}
.toast-enter-from {
  opacity: 0;
  transform: translateX(16px);
}
.toast-leave-to {
  opacity: 0;
  transform: translateX(16px);
}
</style>
