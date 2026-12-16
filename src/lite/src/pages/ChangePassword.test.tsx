import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter } from 'react-router-dom'
import ChangePassword from './ChangePassword'

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderPage() {
  return render(
    <MemoryRouter>
      <ChangePassword />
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

describe('修改密码页', () => {
  it('空表单提交：三项校验提示一起出现，不发请求', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    renderPage()

    fireEvent.click(screen.getByRole('button', { name: '确认修改' }))

    await waitFor(() => expect(screen.getByText('请输入当前密码')).toBeInTheDocument())
    expect(screen.getByText('新密码至少 6 位')).toBeInTheDocument()
    expect(screen.queryByText('两次输入的密码不一致')).not.toBeInTheDocument()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('输入过程中即时反馈：新密码过短、两次不一致', async () => {
    vi.stubGlobal('fetch', vi.fn())
    renderPage()

    fireEvent.change(screen.getByLabelText('新密码'), { target: { value: '123' } })
    expect(screen.getByText('新密码至少 6 位')).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('新密码'), { target: { value: 'newpass1' } })
    fireEvent.change(screen.getByLabelText('确认新密码'), { target: { value: 'newpass2' } })
    expect(screen.getByText('两次输入的密码不一致')).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('确认新密码'), { target: { value: 'newpass1' } })
    expect(screen.queryByText('两次输入的密码不一致')).not.toBeInTheDocument()
  })

  it('提交成功：带 Bearer 调改密接口，进入成功页', async () => {
    const calls: Array<{ url: string; init?: RequestInit }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        calls.push({ url: String(input), init })
        return jsonResponse(200, { message: 'password changed' })
      }),
    )
    renderPage()

    fireEvent.change(screen.getByLabelText('原密码'), { target: { value: 'secret1' } })
    fireEvent.change(screen.getByLabelText('新密码'), { target: { value: 'newpass1' } })
    fireEvent.change(screen.getByLabelText('确认新密码'), { target: { value: 'newpass1' } })
    fireEvent.click(screen.getByRole('button', { name: '确认修改' }))

    expect(await screen.findByRole('heading', { name: '密码修改成功' })).toBeInTheDocument()
    expect(screen.getByText('下次登录请使用新密码。')).toBeInTheDocument()
    expect(calls).toHaveLength(1)
    expect(calls[0].url).toContain('/oauth/password/change')
    expect(calls[0].init?.method).toBe('POST')
    expect(
      (calls[0].init?.headers as Record<string, string>).Authorization,
    ).toBe('Bearer jwt-1')
    expect(JSON.parse(String(calls[0].init?.body))).toEqual({
      old_password: 'secret1',
      new_password: 'newpass1',
    })
  })

  it('原密码不正确：显示失败提示，停留在表单', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        jsonResponse(400, { error: 'invalid_grant', error_description: 'invalid credentials' }),
      ),
    )
    renderPage()

    fireEvent.change(screen.getByLabelText('原密码'), { target: { value: 'wrong' } })
    fireEvent.change(screen.getByLabelText('新密码'), { target: { value: 'newpass1' } })
    fireEvent.change(screen.getByLabelText('确认新密码'), { target: { value: 'newpass1' } })
    fireEvent.click(screen.getByRole('button', { name: '确认修改' }))

    expect(
      await screen.findByText('修改失败，请检查原密码是否正确'),
    ).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: '密码修改成功' })).not.toBeInTheDocument()
  })

  it('密码可见切换：切换后 input 类型变化', () => {
    vi.stubGlobal('fetch', vi.fn())
    renderPage()

    const oldInput = screen.getByLabelText('原密码') as HTMLInputElement
    expect(oldInput.type).toBe('password')
    fireEvent.click(screen.getByRole('button', { name: '显示原密码' }))
    expect(oldInput.type).toBe('text')
    fireEvent.click(screen.getByRole('button', { name: '隐藏原密码' }))
    expect(oldInput.type).toBe('password')
  })
})
