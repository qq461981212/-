import { publicApi } from './publicApi'

const TOKEN_PREFIX = 'vip_customer_token:'
const PHONE_KEY = 'vip_customer_phone'

export function normalizeCustomerPhone(phone) {
  return String(phone || '').trim()
}

function key(phone) {
  return `${TOKEN_PREFIX}${normalizeCustomerPhone(phone)}`
}

export function getSavedCustomerPhone() {
  return localStorage.getItem(PHONE_KEY) || ''
}

export function setSavedCustomerPhone(phone) {
  const normalized = normalizeCustomerPhone(phone)
  if (normalized) localStorage.setItem(PHONE_KEY, normalized)
  return normalized
}

export function getCustomerToken(phone) {
  return localStorage.getItem(key(phone)) || ''
}

export function clearCustomerToken(phone) {
  localStorage.removeItem(key(phone))
}

export function setCustomerToken(phone, token) {
  const normalized = setSavedCustomerPhone(phone)
  localStorage.setItem(key(normalized), token || '')
}

export async function ensureCustomerToken(phone) {
  const normalized = setSavedCustomerPhone(phone)
  if (!normalized) throw new Error('手机号不能为空')
  const cached = getCustomerToken(normalized)
  if (cached && isTokenFresh(cached)) return cached
  if (cached) clearCustomerToken(normalized)

  const sent = await publicApi.post('/auth_codes', { phone: normalized })
  const code = await requestCustomerAuthCode(normalized, sent)
  if (!code) throw new Error('未输入验证码')
  const verified = await publicApi.post('/auth_verify', { phone: normalized, code: String(code).trim() })
  setCustomerToken(normalized, verified.token)
  return verified.token
}

export function customerAuthHeaders(token) {
  return { Authorization: `Bearer ${token}` }
}

function requestCustomerAuthCode(phone, sent = {}) {
  return new Promise((resolve) => {
    const overlay = document.createElement('div')
    overlay.className = 'customer-auth-overlay'

    const panel = document.createElement('div')
    panel.className = 'customer-auth-dialog'

    const title = document.createElement('strong')
    title.textContent = '手机验证'

    const desc = document.createElement('p')
    desc.textContent = `验证码已发送至 ${maskPhone(phone)}`

    const input = document.createElement('input')
    input.className = 'customer-auth-input'
    input.inputMode = 'numeric'
    input.placeholder = '请输入验证码'
    input.autocomplete = 'one-time-code'
    if (sent?.debug_code) input.value = sent.debug_code

    const hint = document.createElement('span')
    hint.className = 'customer-auth-hint'
    hint.textContent = sent?.debug_code ? `本地调试验证码：${sent.debug_code}` : '验证码 5 分钟内有效'

    const actions = document.createElement('div')
    actions.className = 'customer-auth-actions'

    const cancel = document.createElement('button')
    cancel.type = 'button'
    cancel.className = 'btn'
    cancel.textContent = '取消'

    const ok = document.createElement('button')
    ok.type = 'button'
    ok.className = 'btn primary'
    ok.textContent = '验证'

    function cleanup(value) {
      overlay.remove()
      resolve(value)
    }

    cancel.addEventListener('click', () => cleanup(''))
    ok.addEventListener('click', () => cleanup(input.value.trim()))
    input.addEventListener('keydown', (event) => {
      if (event.key === 'Enter') cleanup(input.value.trim())
      if (event.key === 'Escape') cleanup('')
    })

    actions.append(cancel, ok)
    panel.append(title, desc, input, hint, actions)
    overlay.append(panel)
    document.body.append(overlay)
    setTimeout(() => input.focus(), 0)
  })
}

function maskPhone(phone) {
  const s = normalizeCustomerPhone(phone)
  if (s.length < 7) return s
  return `${s.slice(0, 3)}****${s.slice(-4)}`
}

function isTokenFresh(token) {
  try {
    const payloadPart = String(token || '').split('.')[1]
    if (!payloadPart) return false
    const normalized = payloadPart.replace(/-/g, '+').replace(/_/g, '/')
    const padded = normalized.padEnd(normalized.length + ((4 - (normalized.length % 4)) % 4), '=')
    const payload = JSON.parse(window.atob(padded))
    const exp = Number(payload?.exp || 0)
    return exp > Math.floor(Date.now() / 1000) + 30
  } catch {
    return false
  }
}
