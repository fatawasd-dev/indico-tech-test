import { useEffect, useState, useCallback } from 'react'
import { useParams } from 'react-router-dom'
import { api, ActivateResponse, StatusResponse } from '../api/client'

type PageState =
  | { kind: 'loading' }
  | { kind: 'pending'; status: StatusResponse }
  | { kind: 'activating'; msisdn: string }
  | { kind: 'success'; result: ActivateResponse; msisdn: string }
  | { kind: 'already_active'; status: StatusResponse }
  | { kind: 'error'; message: string }
  | { kind: 'invalid' }

const TC_ITEMS = [
  'Pelanggan otomatis berlangganan NETPLAY PREMIUM BULANAN selama 24 bulan terhitung sejak pembelian paket Netplay Premium Indico x Netplay.',
  'Pelanggan otomatis berlangganan NETPLAY PREMIUM BULANAN selama 24 bulan terhitung sejak berlangganan paket Netplay Premium.',
  'Pelanggan dapat berhenti kapan saja dengan mengakses: netplay.com/account, kemudian pilih "Kelola Langganan" untuk selanjutnya pilih "Batalkan langganan"',
]

function maskMsisdn(msisdn: string): string {
  if (!msisdn) return '08XXXXXX'
  // show first 4 + last 2 chars, mask the rest
  if (msisdn.length <= 6) return msisdn
  const start = msisdn.slice(0, 4)
  const end = msisdn.slice(-2)
  const masked = 'X'.repeat(Math.max(0, msisdn.length - 6))
  return `${start}${masked}${end}`
}

export default function ActivationPage() {
  const { code } = useParams<{ code: string }>()
  const [state, setState] = useState<PageState>({ kind: 'loading' })
  const [agreed, setAgreed] = useState(false)

  const loadStatus = useCallback(async () => {
    if (!code) {
      setState({ kind: 'invalid' })
      return
    }
    try {
      const status = await api.getStatus(code)
      if (status.subscriptionStatus === 'active') {
        setState({ kind: 'already_active', status })
      } else {
        setState({ kind: 'pending', status })
      }
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Terjadi kesalahan'
      if (msg.toLowerCase().includes('not found')) {
        setState({ kind: 'invalid' })
      } else {
        setState({ kind: 'error', message: msg })
      }
    }
  }, [code])

  useEffect(() => {
    loadStatus()
  }, [loadStatus])

  const handleActivate = async () => {
    if (!code || !agreed) return
    const msisdn = state.kind === 'pending' ? state.status.msisdn : ''
    setState({ kind: 'activating', msisdn })
    try {
      const result = await api.activate(code)
      setState({ kind: 'success', result, msisdn })
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal mengaktifkan layanan'
      if (msg.toLowerCase().includes('already')) {
        loadStatus()
      } else {
        setState({ kind: 'error', message: msg })
      }
    }
  }

  // ── Loading spinner ──────────────────────────────────────────
  if (state.kind === 'loading') {
    return (
      <div className="app-shell">
        <NetplayHeader />
        <div className="content-card">
          <div className="center-state">
            <div className="spinner" />
            <p className="center-subtitle">Memuat informasi...</p>
          </div>
        </div>
      </div>
    )
  }

  // ── Invalid code ─────────────────────────────────────────────
  if (state.kind === 'invalid') {
    return (
      <div className="app-shell">
        <NetplayHeader />
        <div className="content-card">
          <div className="center-state">
            <div className="error-icon">!</div>
            <h2 className="center-title">Link Tidak Valid</h2>
            <p className="center-subtitle">
              Link aktivasi ini tidak ditemukan atau sudah kedaluwarsa.
              Pastikan kamu membuka link yang benar dari SMS aktivasi.
            </p>
          </div>
        </div>
      </div>
    )
  }

  // ── Network/API error ────────────────────────────────────────
  if (state.kind === 'error') {
    return (
      <div className="app-shell">
        <NetplayHeader />
        <div className="content-card">
          <div className="center-state">
            <div className="error-icon">!</div>
            <h2 className="center-title">Terjadi Kesalahan</h2>
            <p className="center-subtitle">{state.message}</p>
            <button className="btn btn-primary" onClick={loadStatus}>
              Coba Lagi
            </button>
          </div>
        </div>
      </div>
    )
  }

  // ── Activating (loading after button click) ──────────────────
  if (state.kind === 'activating') {
    return (
      <div className="app-shell">
        <NetplayHeader />
        <div className="content-card">
          <div className="center-state">
            <h2 className="center-title">Loading. . .</h2>
            <p className="center-subtitle">
              Langganan Netplay Premium bulanan Anda akan diaktifkan pada{' '}
              <strong>{maskMsisdn(state.msisdn)}</strong>
            </p>
          </div>
          <div className="bottom-action">
            <button className="btn btn-disabled" disabled>
              Buka Netplay
            </button>
          </div>
        </div>
      </div>
    )
  }

  // ── Success ──────────────────────────────────────────────────
  if (state.kind === 'success') {
    return (
      <div className="app-shell">
        <NetplayHeader />
        <div className="content-card">
          <div className="center-state">
            <h2 className="center-title success-title">Aktivasi Sukses!</h2>
            <p className="center-subtitle">
              Langganan Netplay Premium bulanan Anda telah aktif pada{' '}
              <strong>{maskMsisdn(state.msisdn)}</strong>
            </p>
          </div>
          <div className="bottom-action">
            <a
              href="https://netplay.id"
              target="_blank"
              rel="noopener noreferrer"
              className="btn btn-primary"
            >
              Buka Netplay
            </a>
          </div>
        </div>
      </div>
    )
  }

  // ── Already active ───────────────────────────────────────────
  if (state.kind === 'already_active') {
    return (
      <div className="app-shell">
        <NetplayHeader />
        <div className="content-card">
          <div className="center-state">
            <h2 className="center-title success-title">Aktivasi Sukses!</h2>
            <p className="center-subtitle">
              Langganan Netplay Premium bulanan Anda telah aktif pada{' '}
              <strong>{maskMsisdn(state.status.msisdn)}</strong>
            </p>
          </div>
          <div className="bottom-action">
            <a
              href="https://netplay.id"
              target="_blank"
              rel="noopener noreferrer"
              className="btn btn-primary"
            >
              Buka Netplay
            </a>
          </div>
        </div>
      </div>
    )
  }

  // ── Pending: T&C landing page ────────────────────────────────
  // state.kind === 'pending'
  return (
    <div className="app-shell">
      <NetplayHeader />
      <div className="content-card">
        <div className="tc-body">
          <h2 className="tc-heading">Indico x Netplay</h2>

          <p className="tc-warning">
            Benefit Netplay Anda hanya dapat digunakan setelah langganan
            Netplay di luar Indico Anda dihentikan.
          </p>

          <h3 className="tc-section-title">Syarat &amp; Ketentuan</h3>
          <ol className="tc-list">
            {TC_ITEMS.map((item, i) => (
              <li key={i} className="tc-item">
                {item}
              </li>
            ))}
          </ol>

          <div className="pemberitahuan">
            <h4 className="pemberitahuan-title">PEMBERITAHUAN</h4>
            <div className="pemberitahuan-body">
              <p className="pemberitahuan-text">
                Dengan membeli paket ini, Anda menyetujui untuk berlangganan
                Netplay Premium sesuai dengan syarat dan ketentuan yang berlaku.
              </p>
              <input
                type="checkbox"
                className="tc-checkbox"
                checked={agreed}
                onChange={(e) => setAgreed(e.target.checked)}
                aria-label="Saya menyetujui syarat dan ketentuan"
              />
            </div>
          </div>
        </div>

        <div className="bottom-action">
          <button
            className={`btn ${agreed ? 'btn-primary' : 'btn-disabled'}`}
            onClick={handleActivate}
            disabled={!agreed}
          >
            Aktivasi Sekarang
          </button>
        </div>
      </div>
    </div>
  )
}

function NetplayHeader() {
  return (
    <header className="netplay-header">
      <div className="netplay-logo">
        <span className="logo-netplay">NETPLAY</span>
        <span className="logo-originals">ORIGINALS</span>
      </div>
    </header>
  )
}
