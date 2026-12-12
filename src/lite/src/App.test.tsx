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

  it('已登录渲染账号信息页', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubFetch()
    render(<App />)
    expect(await screen.findByText('量潮同学')).toBeInTheDocument()
    expect(screen.getByText('alice')).toBeInTheDocument()
    expect(screen.getByText('13800000000')).toBeInTheDocument()
    expect(screen.getByText('alice@example.com')).toBeInTheDocument()
  })

  it('未知路径回账号信息页', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubFetch()
    window.history.pushState({}, '', '/whatever')
    render(<App />)
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: '账号信息' })).toBeInTheDocument(),
    )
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

  it('新密码不足 6 位给提示', async () => {
    await openChangePassword()
    fill('原密码', 'old-pass')
    fill('新密码（至少 6 位）', '123')
    fill('确认新密码', '123')
    fireEvent.click(screen.getByRole('button', { name: '确认修改' }))
    expect(await screen.findByText('新密码至少 6 位')).toBeInTheDocument()
  })

  it('两次新密码不一致给提示', async () => {
    await openChangePassword()
    fill('原密码', 'old-pass')
    fill('新密码（至少 6 位）', 'new-pass-1')
    fill('确认新密码', 'new-pass-2')
    fireEvent.click(screen.getByRole('button', { name: '确认修改' }))
    expect(await screen.findByText('两次输入的新密码不一致')).toBeInTheDocument()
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
