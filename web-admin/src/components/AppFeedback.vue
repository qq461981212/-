<template>
  <Teleport to="body">
    <div class="toastStack" aria-live="polite" aria-atomic="false">
      <button
        v-for="toast in feedbackState.toasts"
        :key="toast.id"
        class="toast"
        :class="`toast--${toast.type}`"
        type="button"
        @click="dismissToast(toast.id)"
      >
        <span class="toastDot"></span>
        <span>{{ toast.message }}</span>
      </button>
    </div>
  </Teleport>
</template>

<script setup>
import { dismissToast, feedbackState } from '../services/feedback'
</script>

<style scoped>
.toastStack {
  position: fixed;
  right: 18px;
  bottom: 18px;
  z-index: 4000;
  width: min(360px, calc(100vw - 28px));
  display: grid;
  gap: 10px;
  pointer-events: none;
}

.toast {
  min-height: 46px;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 10px;
  align-items: center;
  padding: 11px 13px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: 8px;
  background: rgba(255, 251, 252, 0.96);
  color: var(--ink);
  box-shadow: 0 18px 44px rgba(64, 36, 46, 0.18);
  font-weight: 820;
  line-height: 1.35;
  text-align: left;
  pointer-events: auto;
  cursor: pointer;
  animation: toastIn 180ms ease-out;
}

.toastDot {
  width: 9px;
  height: 9px;
  border-radius: 999px;
  background: var(--rose);
  box-shadow: 0 0 0 4px rgba(191, 82, 109, 0.12);
}

.toast--success .toastDot {
  background: var(--sage);
  box-shadow: 0 0 0 4px rgba(107, 143, 130, 0.14);
}

.toast--error .toastDot {
  background: #b53242;
  box-shadow: 0 0 0 4px rgba(181, 50, 66, 0.13);
}

@keyframes toastIn {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 640px) {
  .toastStack {
    right: 14px;
    bottom: 14px;
  }
}
</style>
