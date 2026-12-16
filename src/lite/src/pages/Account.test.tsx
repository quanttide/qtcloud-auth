import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter } from 'react-router-dom'
import { AuthProvider } from 'react-quanttide-auth'
import Account from './Account'

// 手机绑定流程（docs/dev-guide/legacy-accounts.md）：软引导不拦截，验证码是人机门。
// Account 页直接渲染并 stub fetch；用 MemoryRouter 提供路由上下文（页内有 Link）。

const BASE_USERINFO = {
  sub: 'u-1',
  username: 'alice',
  email: '',
  email_verified: false,
  is_active: true,
  phone: '',
  nickname: '量潮同学',
}

let userinfo: Record<string, unknown>

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

// 接口替身：按「方法 + 路径」分发；userinfo 随 userinfo 变量走，绑定后由用例自己改
function stubFetch(calls: Array<{ url: string; body?: unknown }> = []) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      calls.push({ url, body: init?.body ? JSON.parse(String(init.body)) : undefined })
      if (url.endsWith('/userinfo')) {
        return jsonResponse(200, userinfo)
      }
      if (url.endsWith('/oauth/sms/send')) {
        return jsonResponse(200, { message: 'code sent' })
      }
      if (url.endsWith('/oauth/phone/bind')) {
        return new Response(null, { status: 204 })
      }
      if (url.endsWith('/oauth/email/send')) {
        return jsonResponse(200, { message: 'code sent' })
      }
      if (url.endsWith('/oauth/email/verify')) {
        return jsonResponse(200, { email_verified: true })
      }
      throw new Error(`unexpected fetch: ${url}`)
    }),
  )
}

beforeEach(() => {
  localStorage.clear()
  localStorage.setItem('quanttide-auth-jwt', 'jwt-1')
  userinfo = { ...BASE_USERINFO }
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function renderAccount() {
  return render(
    <AuthProvider>
      <MemoryRouter>
        <Account />
      </MemoryRouter>
    </AuthProvider>,
  )
}

describe('个人资料页 · 绑定手机', () => {
  it('未绑定手机：显示软提示与绑定入口，不拦截其他功能', async () => {
    stubFetch()
    renderAccount()

    await waitFor(() => expect(screen.getByText('量潮同学')).toBeInTheDocument())
    expect(screen.getByText(/绑定手机号后可用于登录/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '绑定' })).toBeInTheDocument()
  })

  it('绑定流程：输手机号发码、输验证码确认，成功后显示已验证与脱敏号码', async () => {
    const calls: Array<{ url: string; body?: unknown }> = []
    stubFetch(calls)
    renderAccount()

    await waitFor(() => expect(screen.getByRole('button', { name: '绑定' })).toBeInTheDocument())
    fireEvent.click(screen.getByRole('button', { name: '绑定' }))

    // 第一步：手机号默认空，填入并发码
    const phoneInput = screen.getByLabelText('手机号') as HTMLInputElement
    fireEvent.change(phoneInput, { target: { value: '13900139000' } })
    fireEvent.click(screen.getByRole('button', { name: '发验证码' }))

    await waitFor(() => expect(screen.getByLabelText('短信验证码')).toBeInTheDocument())
    const sent = calls.find((c) => c.url.endsWith('/oauth/sms/send'))
    expect(sent?.body).toEqual({ phone: '13900139000' })

    // 第二步：填验证码确认
    fireEvent.change(screen.getByLabelText('短信验证码'), { target: { value: '123456' } })
    // 绑定后 reload 会拿到 phone_verified=true 的新 userinfo
    userinfo = { ...BASE_USERINFO, phone: '13900139000', phone_verified: true }
    fireEvent.click(screen.getByRole('button', { name: '确认绑定' }))

    const bind = calls.find((c) => c.url.endsWith('/oauth/phone/bind'))
    expect(bind?.body).toEqual({ phone: '13900139000', code: '123456' })
    await waitFor(() => expect(screen.getByText('已验证')).toBeInTheDocument())
    expect(screen.getByText('139****9000')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '绑定' })).not.toBeInTheDocument()
  })

  it('邮箱未验证：点验证发码，输入验证码后状态变为已验证', async () => {
    const calls: Array<{ url: string; body?: unknown }> = []
    stubFetch(calls)
    userinfo = { ...BASE_USERINFO, email: 'alice@example.com', email_verified: false }
    renderAccount()

    await waitFor(() => expect(screen.getByText('未验证')).toBeInTheDocument())
    expect(screen.getByText('alice@example.com')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '验证' }))

    await waitFor(() => expect(screen.getByLabelText('邮箱验证码')).toBeInTheDocument())
    expect(calls.some((c) => c.url.endsWith('/oauth/email/send'))).toBe(true)

    // 验证通过后 reload 会拿到 email_verified=true 的新 userinfo
    userinfo = { ...BASE_USERINFO, email: 'alice@example.com', email_verified: true }
    fireEvent.change(screen.getByLabelText('邮箱验证码'), { target: { value: '123456' } })
    fireEvent.click(screen.getByRole('button', { name: '确认' }))

    const verified = calls.find((c) => c.url.endsWith('/oauth/email/verify'))
    expect(verified?.body).toEqual({ code: '123456' })
    await waitFor(() => expect(screen.getByText('邮箱已验证')).toBeInTheDocument())
    expect(screen.getByText('已验证')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '验证' })).not.toBeInTheDocument()
  })

  it('已绑定但未验证：显示验证入口，验证流程发码到既有手机号', async () => {
    const calls: Array<{ url: string; body?: unknown }> = []
    stubFetch(calls)
    userinfo = { ...BASE_USERINFO, phone: '13900139001', phone_verified: false }
    renderAccount()

    await waitFor(() => expect(screen.getByText('未验证')).toBeInTheDocument())
    expect(screen.getByText('139****9001')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '验证' }))

    // 验证流程的手机号默认带出已绑定的号
    const phoneInput = (await screen.findByLabelText('手机号')) as HTMLInputElement
    expect(phoneInput.value).toBe('13900139001')
    fireEvent.click(screen.getByRole('button', { name: '发验证码' }))

    await waitFor(() => {
      const sent = calls.find((c) => c.url.endsWith('/oauth/sms/send'))
      expect(sent?.body).toEqual({ phone: '13900139001' })
    })
  })
})
