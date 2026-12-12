import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter } from 'react-router-dom'
import Activate from './Activate'

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Activate />
    </MemoryRouter>,
  )
}

beforeEach(() => {
  localStorage.clear()
  localStorage.setItem('quanttide-auth-jwt', 'jwt-1')
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('设备授权确认页', () => {
  it('从地址取短码并确认：带 Bearer 调 approve，成功后提示回设备', async () => {
    const calls: Array<{ url: string; body?: string; auth?: string }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        calls.push({
          url: String(input),
          body: init?.body as string,
          auth: (init?.headers as Record<string, string> | undefined)?.Authorization,
        })
        return jsonResponse(200, { status: 'approved' })
      }),
    )

    renderAt('/activate?user_code=wdjbmjht')
    expect(screen.getByDisplayValue('WDJB-MJHT')).toBeInTheDocument()
    fireEvent.click(screen.getByText('确认这台设备'))

    await waitFor(() => expect(screen.getByText(/已确认/)).toBeInTheDocument())
    expect(calls[0].url).toContain('/oauth/device/approve')
    expect(calls[0].auth).toBe('Bearer jwt-1')
    expect(JSON.parse(calls[0].body ?? '{}')).toEqual({ user_code: 'WDJB-MJHT', deny: false })
  })

  it('拒绝时发 deny=true，并提示设备拿不到令牌', async () => {
    let body: string | undefined
    vi.stubGlobal(
      'fetch',
      vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
        body = init?.body as string
        return jsonResponse(200, { status: 'denied' })
      }),
    )

    renderAt('/activate')
    fireEvent.change(screen.getByPlaceholderText('WDJB-MJHT'), { target: { value: 'WDJB MJHT' } })
    fireEvent.click(screen.getByText('不是我发起的，拒绝'))

    await waitFor(() => expect(screen.getByText(/已拒绝/)).toBeInTheDocument())
    expect(JSON.parse(body ?? '{}')).toEqual({ user_code: 'WDJB-MJHT', deny: true })
  })

  it('短码位数不对就不发请求', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)

    renderAt('/activate')
    fireEvent.change(screen.getByPlaceholderText('WDJB-MJHT'), { target: { value: 'ABC' } })
    fireEvent.click(screen.getByText('确认这台设备'))

    await waitFor(() => expect(screen.getByText(/四位一组/)).toBeInTheDocument())
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('后端拒绝时把原因显示出来', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => jsonResponse(400, { error: 'expired_token', error_description: '短码已过期' })),
    )

    renderAt('/activate?user_code=WDJBMJHT')
    fireEvent.click(screen.getByText('确认这台设备'))

    await waitFor(() => expect(screen.getByText('短码已过期')).toBeInTheDocument())
  })
})
