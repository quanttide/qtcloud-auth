import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter } from 'react-router-dom'
import { AuthClient } from 'quanttide-auth'
import Security from './Security'

const BASE = 'https://api.example.com'

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

// 令牌接口替身：按「方法 + 路径」分发，记录调用便于断言
type Handler = (url: string, init?: RequestInit) => Response

function stubFetch(handler: Handler) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => handler(String(input), init)),
  )
}

function renderSecurity() {
  return render(
    <MemoryRouter>
      <Security />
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

describe('账号安全页 · 访问令牌', () => {
  it('列出令牌：有效令牌为主体，历史令牌折叠在次要区域', async () => {
    stubFetch((url) => {
      if (url.endsWith('/tokens')) {
        return jsonResponse(200, {
          tokens: [
            {
              id: 'p1',
              name: 'workbuddy 连接器',
              prefix: 'qtpat_AAAAAAA',
              created_at: '2026-12-08T10:00:00Z',
            },
            {
              id: 'p2',
              name: '旧的 CI 令牌',
              prefix: 'qtpat_BBBBBBB',
              created_at: '2026-12-01T10:00:00Z',
              revoked_at: '2026-12-02T10:00:00Z',
            },
          ],
        })
      }
      throw new Error(`unexpected fetch: ${url}`)
    })

    renderSecurity()

    expect(await screen.findByText('workbuddy 连接器')).toBeInTheDocument()
    expect(screen.getByText('生效中')).toBeInTheDocument()
    expect(screen.getByText('有效令牌：1')).toBeInTheDocument()
    // 历史令牌默认折叠，展开后可见
    expect(screen.queryByText('旧的 CI 令牌')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /历史令牌（1）/ }))
    expect(screen.getByText('旧的 CI 令牌')).toBeInTheDocument()
    expect(screen.getByText(/已撤销/)).toBeInTheDocument()
    // 只有生效中的那条有撤销入口
    expect(screen.getAllByRole('button', { name: '撤销令牌' })).toHaveLength(1)
  })

  it('没有令牌：给空态提示', async () => {
    stubFetch(() => jsonResponse(200, { tokens: [] }))

    renderSecurity()

    expect(await screen.findByText('还没有令牌。')).toBeInTheDocument()
  })

  it('创建令牌：弹窗内从创建表单切换到凭证交付状态，并刷新列表', async () => {
    let created = false
    stubFetch((url, init) => {
      if (url.endsWith('/tokens') && init?.method === 'POST') {
        created = true
        return jsonResponse(201, {
          id: 'p9',
          name: 'workbuddy 连接器',
          prefix: 'qtpat_NEWNEWN',
          token: 'qtpat_NEWNEWNEWNEWNEWNEW',
          created_at: '2026-12-08T11:00:00Z',
        })
      }
      if (url.endsWith('/tokens')) {
        return jsonResponse(200, {
          tokens: created
            ? [
                {
                  id: 'p9',
                  name: 'workbuddy 连接器',
                  prefix: 'qtpat_NEWNEWN',
                  created_at: '2026-12-08T11:00:00Z',
                },
              ]
            : [],
        })
      }
      throw new Error(`unexpected fetch: ${url}`)
    })

    renderSecurity()
    await screen.findByText('还没有令牌。')

    fireEvent.click(screen.getByRole('button', { name: '创建访问令牌' }))
    fireEvent.change(screen.getByLabelText('令牌名'), { target: { value: 'workbuddy 连接器' } })
    fireEvent.change(screen.getByLabelText('有效期'), { target: { value: '365' } })
    fireEvent.click(screen.getByRole('button', { name: '创建令牌' }))

    // 同一弹窗切换到凭证交付状态
    expect(await screen.findByText('访问令牌已创建')).toBeInTheDocument()
    expect(screen.getByText('qtpat_NEWNEWNEWNEWNEWNEW')).toBeInTheDocument()
    expect(screen.getByText(/关闭此窗口后将无法再次查看完整令牌/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '复制完整令牌' })).toBeInTheDocument()
    // 创建后列表刷新，令牌出现在列表里
    await waitFor(() => expect(screen.getByText('qtpat_NEWNEWN…')).toBeInTheDocument())

    const post = vi
      .mocked(fetch)
      .mock.calls.find(([, init]) => (init as RequestInit | undefined)?.method === 'POST')
    expect(JSON.parse(String((post?.[1] as RequestInit).body))).toEqual({
      name: 'workbuddy 连接器',
      expires_in_days: 365,
    })

    // 点“我已保存令牌”关闭弹窗
    fireEvent.click(screen.getByRole('button', { name: '我已保存令牌' }))
    expect(screen.queryByText('访问令牌已创建')).not.toBeInTheDocument()
  })

  it('创建失败：给中文提示，不进入交付状态', async () => {
    stubFetch((url, init) => {
      if (url.endsWith('/tokens') && init?.method === 'POST') {
        return jsonResponse(500, { error: 'server_error', error_description: '保存令牌失败' })
      }
      return jsonResponse(200, { tokens: [] })
    })

    renderSecurity()
    await screen.findByText('还没有令牌。')
    fireEvent.click(screen.getByRole('button', { name: '创建访问令牌' }))
    fireEvent.click(screen.getByRole('button', { name: '创建令牌' }))

    expect(await screen.findByText('保存令牌失败')).toBeInTheDocument()
    expect(screen.queryByText('访问令牌已创建')).not.toBeInTheDocument()
  })

  it('撤销：确认框二次确认后才 DELETE，并提示撤销成功', async () => {
    let revoked = false
    stubFetch((url, init) => {
      if (url.includes('/tokens/p1') && init?.method === 'DELETE') {
        revoked = true
        return new Response(null, { status: 204 })
      }
      if (url.endsWith('/tokens')) {
        return jsonResponse(200, {
          tokens: [
            {
              id: 'p1',
              name: 'workbuddy 连接器',
              prefix: 'qtpat_AAAAAAA',
              created_at: '2026-12-08T10:00:00Z',
              revoked_at: revoked ? '2026-12-08T11:00:00Z' : undefined,
            },
          ],
        })
      }
      throw new Error(`unexpected fetch: ${url}`)
    })

    renderSecurity()
    fireEvent.click(await screen.findByRole('button', { name: '撤销令牌' }))

    // 危险操作二次确认：展示令牌名，确认前不发 DELETE
    expect(screen.getByText(/确认撤销“workbuddy 连接器”/)).toBeInTheDocument()
    const deleteBefore = vi
      .mocked(fetch)
      .mock.calls.filter(([, init]) => (init as RequestInit | undefined)?.method === 'DELETE')
    expect(deleteBefore).toHaveLength(0)
    fireEvent.click(screen.getByRole('button', { name: '确认撤销' }))

    expect(await screen.findByText('已撤销“workbuddy 连接器”')).toBeInTheDocument()
    // 撤销后令牌进入折叠的历史区，展开后可见
    fireEvent.click(screen.getByRole('button', { name: /历史令牌（1）/ }))
    await waitFor(() => expect(screen.getByText(/已撤销 ·/)).toBeInTheDocument())
    expect(screen.queryByRole('button', { name: '撤销令牌' })).not.toBeInTheDocument()
  })

  it('撤销前可以取消：不发起 DELETE，恢复撤销入口', async () => {
    stubFetch((url, init) => {
      if (url.endsWith('/tokens') && init?.method === 'DELETE') {
        throw new Error('should not delete')
      }
      if (url.endsWith('/tokens')) {
        return jsonResponse(200, {
          tokens: [
            {
              id: 'p1',
              name: 'workbuddy 连接器',
              prefix: 'qtpat_AAAAAAA',
              created_at: '2026-12-08T10:00:00Z',
            },
          ],
        })
      }
      throw new Error(`unexpected fetch: ${url}`)
    })

    renderSecurity()
    fireEvent.click(await screen.findByRole('button', { name: '撤销令牌' }))
    expect(screen.getByRole('button', { name: '确认撤销' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '取消' }))

    expect(screen.queryByRole('button', { name: '确认撤销' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: '撤销令牌' })).toBeInTheDocument()
  })

  it('列表接口失败：给错误与重试按钮', async () => {
    stubFetch(() => jsonResponse(500, { error: 'server_error', error_description: '读取令牌失败' }))

    renderSecurity()

    expect(await screen.findByText('读取令牌失败')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '重试' })).toBeInTheDocument()
  })

  // 令牌接口要带 Bearer：客户端实例是页面里唯一发请求的地方
  it('请求带 Bearer 登录态', async () => {
    const client = new AuthClient({ baseUrl: BASE })
    stubFetch(() => jsonResponse(200, { tokens: [] }))

    await client.listTokens()

    const [, init] = vi.mocked(fetch).mock.calls[0]
    expect((init?.headers as Record<string, string>)['Authorization']).toBe('Bearer jwt-1')
  })
})
