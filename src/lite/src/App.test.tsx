import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { act, render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from './App'

const USERINFO = {
  sub: 'u-1',
  username: 'alice',
  email: 'alice@example.com',
  email_verified: false,
  is_active: true,
  phone: '13800000000',
  nickname: '量潮同学',
}

// 接口替身：当前用例只读账号信息，统一返回同一份 userinfo
function stubFetch() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => ({
      ok: true,
      status: 200,
      json: async () => USERINFO,
    })),
  )
}

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('登录闸门', () => {
  it('未登录渲染登录页', () => {
    render(<App />)
    expect(screen.getByText('量潮账号中心')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '登录' })).toBeInTheDocument()
  })

  it('已登录渲染个人资料页，手机号默认脱敏', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubFetch()
    render(<App />)
    expect(await screen.findByText('量潮同学')).toBeInTheDocument()
    expect(screen.getAllByText('alice').length).toBeGreaterThan(0)
    expect(screen.getByText('138****0000')).toBeInTheDocument()
    expect(screen.queryByText('13800000000')).not.toBeInTheDocument()
    expect(screen.getByText('alice@example.com')).toBeInTheDocument()
  })

  it('未知路径回个人资料页', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubFetch()
    window.history.pushState({}, '', '/whatever')
    render(<App />)
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: '个人资料' })).toBeInTheDocument(),
    )
  })

  it('旧令牌路由重定向到账号安全页', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubFetch()
    window.history.pushState({}, '', '/tokens')
    render(<App />)
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: '账号安全' })).toBeInTheDocument(),
    )
  })

  it('未登录打开设备授权页，登录后回到该页并预填短码', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (String(url).endsWith('/oauth/token')) {
          return {
            ok: true,
            status: 200,
            json: async () => ({ access_token: 'jwt-1', token_type: 'bearer' }),
          }
        }
        return { ok: true, status: 200, json: async () => USERINFO }
      }),
    )
    window.history.pushState({}, '', '/activate?user_code=WDJBMJHT')
    render(<App />)

    // 未登录先见登录页，地址保持原始目标
    expect(screen.getByRole('button', { name: '登录' })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('账号（手机号/邮箱/用户名）'), {
      target: { value: 'alice' },
    })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))

    // 登录成功回到 /activate，短码预填
    expect(await screen.findByDisplayValue('WDJB-MJHT')).toBeInTheDocument()
    expect(window.location.pathname).toBe('/activate')
  })
})

describe('注册页', () => {
  it('登录页可切到独立注册页，手机号验证后建号并登录', async () => {
    window.history.pushState({}, '', '/')
    const calls: Array<{ url: string; init?: RequestInit }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push({ url: String(url), init })
        if (String(url).endsWith('/oauth/sms/send')) {
          return { ok: true, status: 200, json: async () => ({ message: 'code sent' }) }
        }
        if (String(url).endsWith('/oauth/sms/register')) {
          return {
            ok: true,
            status: 200,
            json: async () => ({ access_token: 'jwt-sms', token_type: 'Bearer' }),
          }
        }
        return { ok: true, status: 200, json: async () => USERINFO }
      }),
    )
    render(<App />)

    // 登录页只有登录，注册是独立入口
    expect(screen.queryByRole('heading', { name: '注册量潮账号' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '注册' }))
    expect(screen.getByRole('heading', { name: '注册量潮账号' })).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('手机号'), { target: { value: '13800138000' } })
    fireEvent.click(screen.getByRole('button', { name: '发送验证码' }))
    expect(await screen.findByText('验证码已发送，请查收短信')).toBeInTheDocument()
    expect(calls.some((c) => c.url.endsWith('/oauth/sms/send'))).toBe(true)

    fireEvent.change(screen.getByLabelText('验证码'), { target: { value: '123456' } })
    fireEvent.change(screen.getByLabelText('设置密码'), { target: { value: 'secret1' } })
    fireEvent.change(screen.getByLabelText('确认密码'), { target: { value: 'secret1' } })
    fireEvent.click(screen.getByRole('button', { name: '注册' }))

    // 验证码注册成功：token 落到本地存储，进入个人资料页
    expect(await screen.findByText('量潮同学')).toBeInTheDocument()
    expect(localStorage.getItem('quanttide-auth-jwt')).toBe('jwt-sms')
    const registerCall = calls.find((c) => c.url.endsWith('/oauth/sms/register'))
    expect(String(registerCall?.init?.body)).toContain('"password":"secret1"')
  })

  it('验证码错误提示中文且停留在注册页', async () => {
    window.history.pushState({}, '', '/')
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (String(url).endsWith('/oauth/sms/register')) {
          return {
            ok: false,
            status: 400,
            json: async () => ({
              error: 'invalid_grant',
              error_description: 'invalid or expired verification code',
            }),
          }
        }
        return { ok: true, status: 200, json: async () => ({ message: 'code sent' }) }
      }),
    )
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: '注册' }))
    fireEvent.change(screen.getByLabelText('手机号'), { target: { value: '13800138000' } })
    fireEvent.change(screen.getByLabelText('验证码'), { target: { value: '000000' } })
    fireEvent.change(screen.getByLabelText('设置密码'), { target: { value: 'secret1' } })
    fireEvent.change(screen.getByLabelText('确认密码'), { target: { value: 'secret1' } })
    fireEvent.click(screen.getByRole('button', { name: '注册' }))

    expect(await screen.findByText('验证码无效或已过期')).toBeInTheDocument()
    expect(localStorage.getItem('quanttide-auth-jwt')).toBeNull()
    expect(screen.getByRole('heading', { name: '注册量潮账号' })).toBeInTheDocument()
  })

  it('注册页密码校验即时反馈', async () => {
    window.history.pushState({}, '', '/')
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: '注册' }))
    fireEvent.change(screen.getByLabelText('设置密码'), { target: { value: '123' } })
    expect(await screen.findByText('设置密码至少 6 位')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('设置密码'), { target: { value: 'secret1' } })
    fireEvent.change(screen.getByLabelText('确认密码'), { target: { value: 'secret2' } })
    expect(await screen.findByText('两次输入的密码不一致')).toBeInTheDocument()
  })

  it('注册页可以切回登录页', async () => {
    window.history.pushState({}, '', '/')
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: '注册' }))
    expect(screen.getByRole('heading', { name: '注册量潮账号' })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '登录' }))
    expect(screen.getByRole('heading', { name: '量潮账号中心' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '登录' })).toBeInTheDocument()
  })
})

describe('冷启动唤醒', () => {
  // 唤醒重试已收进 quanttide-auth 包内（502/503/504 自动重试 3 次 × 3 秒），
  // 页面通过 onRetry 拿到进度——重试期间不是一句干等的「登录中…」
  it('网关 504 时包内自动重试并提示第 n/N 次，耗尽后提示稍后重试', async () => {
    vi.useFakeTimers()
    const fetchMock = vi.fn(async () => ({
      ok: false,
      status: 504,
      json: async () => ({}),
    }))
    vi.stubGlobal('fetch', fetchMock)

    render(<App />)
    fireEvent.change(screen.getByLabelText('账号（手机号/邮箱/用户名）'), {
      target: { value: 'alice' },
    })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))

    await act(async () => {})
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: '登录中…' })).toBeDisabled()
    // onRetry 在等待前回调：首次失败后即提示下一次
    expect(screen.getByText(/第 2\/3 次重试/)).toBeInTheDocument()

    // 第二次仍 504，提示推进到第 3/3
    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000)
    })
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expect(screen.getByText(/第 3\/3 次重试/)).toBeInTheDocument()

    // 第三次仍 504：重试耗尽，提示唤醒而不是登录失败
    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000)
    })
    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(screen.getByText(/正在唤醒/)).toBeInTheDocument()
  })
})

describe('修改密码页', () => {
  async function openChangePassword() {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubFetch()
    window.history.pushState({}, '', '/password')
    render(<App />)
    return screen.findByRole('heading', { name: '修改密码' })
  }

  function fill(label: string, value: string) {
    fireEvent.change(screen.getByLabelText(label), { target: { value } })
  }

  it('新密码不足 6 位即时提示，不等提交', async () => {
    await openChangePassword()
    fill('新密码', '123')
    expect(await screen.findByText('新密码至少 6 位')).toBeInTheDocument()
  })

  it('两次新密码不一致即时提示', async () => {
    await openChangePassword()
    fill('新密码', 'new-pass-1')
    fill('确认新密码', 'new-pass-2')
    expect(await screen.findByText('两次输入的密码不一致')).toBeInTheDocument()
  })

  it('提交成功后显示页内成功反馈', async () => {
    await openChangePassword()
    fill('原密码', 'old-pass')
    fill('新密码', 'new-pass-1')
    fill('确认新密码', 'new-pass-1')
    fireEvent.click(screen.getByRole('button', { name: '确认修改' }))
    expect(await screen.findByText('密码修改成功')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '返回账号安全' })).toBeInTheDocument()
  })
})

describe('邮箱验证', () => {
  it('未验证邮箱时给出验证入口，发码走登录态接口', async () => {
    const calls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push(`${init?.method ?? 'GET'} ${url}`)
        if (String(url).endsWith('/oauth/email/send')) {
          return { ok: true, status: 200, json: async () => ({ message: 'code sent' }) }
        }
        return { ok: true, status: 200, json: async () => USERINFO }
      }),
    )
    window.history.pushState({}, '', '/')
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')

    render(<App />)
    await screen.findByText('量潮同学')
    const verifyButton = await screen.findByRole('button', { name: '验证' })
    fireEvent.click(verifyButton)

    await waitFor(() => {
      expect(screen.getByLabelText('邮箱验证码')).toBeInTheDocument()
    })
    expect(calls.some((c) => c.includes('POST') && c.includes('/oauth/email/send'))).toBe(true)
  })
})
