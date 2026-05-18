const BASE = '/api'

export interface SubscribeRequest {
  userId: string
  msisdn: string
  provider: string
  plan: string
}

export interface SubscribeResponse {
  code: string
  message: string
  provider: string
  plan: string
  status: string
}

export interface ActivateResponse {
  provider: string
  userId: string
  activationStatus: string
  subscriptionStatus: string
  plan: string
  externalReferenceId: string
  activatedAt: string
  message: string
}

export interface StatusResponse {
  code: string
  subscriptionRequestId: string
  userId: string
  msisdn: string
  provider: string
  plan: string
  subscriptionStatus: string
  activatedAt: string
  tokenExpiresAt: string
  externalReferenceId: string
  message: string
}

export interface ApiError {
  error: string
  message: string
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  const body = await res.json()
  if (!res.ok) {
    const err = body as ApiError
    throw new Error(err.message || err.error || `HTTP ${res.status}`)
  }
  return body as T
}

export const api = {
  subscribe: (data: SubscribeRequest) =>
    request<SubscribeResponse>('/subscribe', { method: 'POST', body: JSON.stringify(data) }),

  activate: (code: string) =>
    request<ActivateResponse>('/activate', { method: 'POST', body: JSON.stringify({ code }) }),

  getStatus: (code: string) =>
    request<StatusResponse>(`/subscription-status?code=${encodeURIComponent(code)}`),
}
