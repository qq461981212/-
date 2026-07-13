import { reactive } from 'vue'

let seq = 0

export const feedbackState = reactive({
  toasts: [],
})

export function notify(message, type = 'info', options = {}) {
  const text = String(message || '').trim()
  if (!text) return 0
  const id = ++seq
  const toast = {
    id,
    message: text,
    type,
  }
  feedbackState.toasts.push(toast)
  const duration = Number(options.duration || 3200)
  window.setTimeout(() => dismissToast(id), duration)
  return id
}

export function dismissToast(id) {
  const idx = feedbackState.toasts.findIndex((item) => item.id === id)
  if (idx >= 0) feedbackState.toasts.splice(idx, 1)
}

export function installFeedbackBridge() {
  if (typeof window === 'undefined' || window.__hmFeedbackBridgeInstalled) return
  window.__hmFeedbackBridgeInstalled = true
  window.alert = (message) => {
    notify(message, 'info')
  }
}
