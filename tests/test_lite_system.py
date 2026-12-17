"""lite 系统测试：真实浏览器 + 真实 lite Web + 真实 Provider + 独立测试库。

验证码旅程的短信、邮件与手机侧为模拟流程：provider 以 SMS_TEST_CODE 固定验证码、
短信与邮件驱动为 console（验证码打日志，不真发），收码这一步由测试代为输入。

旅程：
- 登录：正确凭证进入个人资料页；错误凭证留在登录页并提示。
- 个人资料：昵称修改并持久化；手机号绑定；邮箱验证（含错误码保持未验证）。
- 账号安全：修改密码（旧密码立即失效）；访问令牌创建、使用、撤销。
- 设备授权：确认与拒绝两条路径，分别换取令牌与 access_denied。
- 退出登录：清登录态并回到登录页。
由 scripts/run-lite-system-tests.sh 启动完整测试环境；未设置 LITE_URL 时跳过。
"""

from __future__ import annotations

import os
import re
import shutil
import uuid

import httpx
import pytest
from playwright.sync_api import Page, expect, sync_playwright

pytestmark = [
    pytest.mark.system,
    pytest.mark.skipif(
        not os.environ.get("LITE_URL"),
        reason="需要通过 scripts/run-lite-system-tests.sh 启动完整测试环境",
    ),
]

SMS_TEST_CODE = os.environ.get("SMS_TEST_CODE", "123456")


@pytest.fixture(scope="session")
def browser():
    executable = os.environ.get("PLAYWRIGHT_CHROMIUM_EXECUTABLE")
    if not executable:
        executable = (
            shutil.which("google-chrome")
            or shutil.which("chromium")
            or shutil.which("chromium-browser")
        )
    with sync_playwright() as p:
        launch_kwargs = {"headless": True, "args": ["--no-sandbox"]}
        if executable:
            launch_kwargs["executable_path"] = executable
        browser = p.chromium.launch(**launch_kwargs)
        yield browser
        browser.close()


@pytest.fixture
def page(browser):
    page = browser.new_page()
    page.goto(os.environ["LITE_URL"])
    page.locator("#login-username").wait_for(state="visible", timeout=15000)
    yield page
    page.close()


def _register(base_url: str, email: str | None = None) -> str:
    """经 API 注册一个新账号（测试数据准备，不走短信验证码），返回用户名。"""
    username = f"lite_e2e_{uuid.uuid4().hex[:8]}"
    payload: dict[str, str] = {"username": username, "password": "secret1"}
    if email:
        payload["email"] = email
    with httpx.Client(base_url=base_url) as client:
        response = client.post("/oauth/register", json=payload)
        assert response.status_code == 200, response.text
    return username


def _login(page: Page, username: str, password: str = "secret1") -> None:
    page.locator("#login-username").click()
    page.keyboard.insert_text(username)
    page.locator("#login-password").click()
    page.keyboard.insert_text(password)
    page.get_by_role("button", name="登录", exact=True).click()
    expect(page.get_by_role("heading", name="个人资料")).to_be_visible(timeout=10000)


def _goto(page: Page, path: str) -> None:
    page.goto(os.environ["LITE_URL"].rstrip("/") + path)


def _device_authorize(base_url: str) -> dict:
    with httpx.Client(base_url=base_url) as client:
        response = client.post(
            "/oauth/device_authorization",
            data={"client_id": "lite-e2e", "scope": "openid"},
        )
        assert response.status_code == 200, response.text
        return response.json()


def _poll_device_token(base_url: str, device_code: str) -> httpx.Response:
    with httpx.Client(base_url=base_url) as client:
        return client.post(
            "/oauth/token",
            data={
                "grant_type": "urn:ietf:params:oauth:grant-type:device_code",
                "device_code": device_code,
                "client_id": "lite-e2e",
            },
        )


def _contact_row(page: Page, label: str):
    """个人资料页联系方式里的某一行（手机号 / 邮箱），行内都有“未绑定”字样须限定范围。"""
    return page.locator(".contactRow").filter(has_text=label)


def _bind_phone(page: Page, phone: str, code: str) -> None:
    """在账号页走绑定手机号表单：输入手机号 → 发验证码 → 输入验证码 → 确认绑定。"""
    page.get_by_role("button", name="绑定", exact=True).click()
    page.locator("#phone-input").fill(phone)
    page.get_by_role("button", name="发验证码").click()
    expect(page.get_by_text("验证码已发送")).to_be_visible(timeout=10000)
    page.locator("#sms-code-input").fill(code)
    page.get_by_role("button", name="确认绑定").click()


def test_phone_verification_journey(page: Page, base_url: str):
    """完整旅程：lite 发码请求 → provider 发码（模拟）→ 手机收码（模拟）→
    输入 lite → 服务端验证并绑定手机号。验证码一次性，绑定即消耗；
    验证码登录（grant_type=sms_code）的 API 语义由 tests/test_oauth.py 覆盖。"""
    username = _register(base_url)
    phone = "13900139000"
    _login(page, username)
    phone_row = _contact_row(page, "手机号")
    expect(phone_row).to_contain_text("未绑定")

    _bind_phone(page, phone, SMS_TEST_CODE)
    expect(page.get_by_text("手机号已绑定")).to_be_visible(timeout=10000)
    # 服务端验证通过后：账号页展示脱敏手机号与已验证标记，绑定入口消失
    expect(phone_row).to_contain_text("139****9000", timeout=10000)
    expect(phone_row).to_contain_text("已验证", timeout=10000)
    expect(phone_row.get_by_role("button", name="绑定")).to_have_count(0)


def test_wrong_code_rejected(page: Page, base_url: str):
    """验证码错误时服务端拒绝：绑定失败，手机号保持未绑定。"""
    username = _register(base_url)
    phone = "13900139001"
    _login(page, username)
    phone_row = _contact_row(page, "手机号")
    expect(phone_row).to_contain_text("未绑定")

    _bind_phone(page, phone, "000000")
    expect(page.get_by_text("验证码无效或已过期")).to_be_visible(timeout=10000)
    expect(phone_row).to_contain_text("未绑定")
    page.get_by_role("button", name="取消").click()
    expect(phone_row.get_by_role("button", name="绑定")).to_be_visible()


def test_email_verification_journey(page: Page, base_url: str):
    """邮箱验证旅程：点验证发码（console 模拟发信）→ 输入固定验证码 →
    服务端验证通过并刷新账号信息，页面状态从“未验证”变为“已验证”。"""
    local = f"lite_email_{uuid.uuid4().hex[:8]}"
    email = f"{local}@example.com"
    username = _register(base_url, email=email)

    _login(page, username)
    email_row = _contact_row(page, "邮箱")
    expect(email_row).to_contain_text(email)
    expect(email_row).to_contain_text("未验证")

    email_row.get_by_role("button", name="验证").click()
    expect(page.get_by_text("验证码已发到你的邮箱")).to_be_visible(timeout=10000)
    page.get_by_label("邮箱验证码").fill(SMS_TEST_CODE)
    page.get_by_role("button", name="确认").click()

    expect(page.get_by_text("邮箱已验证")).to_be_visible(timeout=10000)
    expect(email_row).to_contain_text("已验证", timeout=10000)
    expect(email_row.get_by_role("button", name="验证")).to_have_count(0)


def test_email_wrong_code_keeps_unverified(page: Page, base_url: str):
    """邮箱验证码错误：服务端拒绝，邮箱保持未验证。"""
    local = f"lite_email_wrong_{uuid.uuid4().hex[:8]}"
    email = f"{local}@example.com"
    username = _register(base_url, email=email)
    _login(page, username)
    email_row = _contact_row(page, "邮箱")
    email_row.get_by_role("button", name="验证").click()
    expect(page.get_by_text("验证码已发到你的邮箱")).to_be_visible(timeout=10000)
    page.get_by_label("邮箱验证码").fill("000000")
    page.get_by_role("button", name="确认").click()

    expect(page.get_by_text("验证码无效或已过期")).to_be_visible(timeout=10000)
    expect(email_row).to_contain_text("未验证")

def test_login_wrong_password_rejected(page: Page, base_url: str):
    """密码错误：留在登录页并给统一提示，不透露账号是否存在。"""
    username = _register(base_url)
    page.locator("#login-username").fill(username)
    page.locator("#login-password").fill("wrong-password")
    page.get_by_role("button", name="登录", exact=True).click()

    expect(page.get_by_role("alert")).to_have_text("账号或密码错误", timeout=10000)
    expect(page.get_by_role("button", name="登录", exact=True)).to_be_visible()
    expect(page.get_by_role("heading", name="个人资料")).to_have_count(0)


def test_nickname_update_persists(page: Page, base_url: str):
    """修改昵称：提示已更新，页面显示新昵称，刷新后仍持久。"""
    username = _register(base_url)
    _login(page, username)

    page.get_by_role("button", name="编辑昵称").click()
    page.locator("#nickname-input").fill("新昵称")
    page.get_by_role("button", name="保存").click()

    expect(page.get_by_text("昵称已更新")).to_be_visible(timeout=10000)
    expect(page.locator(".profileName")).to_have_text("新昵称", timeout=10000)

    page.reload()
    expect(page.get_by_role("heading", name="个人资料")).to_be_visible(timeout=10000)
    expect(page.locator(".profileName")).to_have_text("新昵称", timeout=10000)


def test_password_change_journey(page: Page, base_url: str):
    """修改密码：成功页提示，旧密码立即失效、新密码可登录。"""
    username = _register(base_url)
    _login(page, username)
    _goto(page, "/password")
    expect(page.get_by_role("heading", name="修改密码")).to_be_visible(timeout=10000)

    page.locator("#old-password").fill("secret1")
    page.locator("#new-password").fill("newpass1")
    page.locator("#confirm-password").fill("newpass1")
    page.get_by_role("button", name="确认修改").click()

    expect(page.get_by_role("heading", name="密码修改成功")).to_be_visible(timeout=10000)
    expect(page.get_by_text("下次登录请使用新密码。")).to_be_visible()

    with httpx.Client(base_url=base_url) as client:
        old = client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": username, "password": "secret1"},
        )
        assert old.status_code == 400, old.text
        new = client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": username, "password": "newpass1"},
        )
        assert new.status_code == 200, new.text


def test_access_token_create_use_and_revoke(page: Page, base_url: str):
    """访问令牌：创建后明文只展示一次，可用于 /userinfo；撤销后立即失效。"""
    username = _register(base_url)
    _login(page, username)
    _goto(page, "/security")
    expect(page.get_by_role("heading", name="账号安全")).to_be_visible(timeout=10000)
    expect(page.get_by_text("还没有令牌。")).to_be_visible(timeout=10000)

    page.get_by_role("button", name="创建访问令牌").click()
    page.locator("#tokenName").fill("e2e 连接器")
    page.locator("#tokenDays").select_option("365")
    page.get_by_role("button", name="创建令牌").click()

    expect(page.get_by_text("访问令牌已创建")).to_be_visible(timeout=10000)
    token = page.locator(".tokenPlain").inner_text().strip()
    assert token.startswith("qtpat_"), token
    page.get_by_role("button", name="我已保存令牌").click()
    expect(page.locator(".tokenCard")).to_contain_text("e2e 连接器", timeout=10000)

    with httpx.Client(base_url=base_url) as client:
        info = client.get("/userinfo", headers={"Authorization": f"Bearer {token}"})
        assert info.status_code == 200, info.text

    page.get_by_role("button", name="撤销令牌").click()
    expect(page.get_by_role("alertdialog", name="确认撤销令牌")).to_be_visible()
    page.get_by_role("button", name="确认撤销").click()
    expect(page.get_by_text("已撤销“e2e 连接器”")).to_be_visible(timeout=10000)

    with httpx.Client(base_url=base_url) as client:
        after = client.get("/userinfo", headers={"Authorization": f"Bearer {token}"})
        assert after.status_code == 401, after.text


def test_device_authorization_approve_journey(page: Page, base_url: str):
    """设备授权确认：登录后在确认页确认短码，设备可用 device_code 换到令牌。"""
    username = _register(base_url)
    _login(page, username)
    device = _device_authorize(base_url)

    page.goto(device["verification_uri_complete"])
    expect(page.get_by_role("heading", name="确认外部设备登录")).to_be_visible(timeout=10000)
    page.get_by_role("button", name="确认设备登录").click()
    expect(page.get_by_text("已确认。回到那台设备，它会在几秒内拿到令牌。")).to_be_visible(
        timeout=10000
    )

    token_resp = _poll_device_token(base_url, device["device_code"])
    assert token_resp.status_code == 200, token_resp.text
    assert token_resp.json()["access_token"]


def test_device_authorization_deny_journey(page: Page, base_url: str):
    """设备授权拒绝：确认页拒绝后，设备轮询得到 access_denied。"""
    username = _register(base_url)
    _login(page, username)
    device = _device_authorize(base_url)

    page.goto(device["verification_uri_complete"])
    expect(page.get_by_role("heading", name="确认外部设备登录")).to_be_visible(timeout=10000)
    page.get_by_role("button", name="拒绝此次请求").click()
    expect(page.get_by_text("已拒绝。那台设备这次拿不到令牌。")).to_be_visible(timeout=10000)

    token_resp = _poll_device_token(base_url, device["device_code"])
    assert token_resp.status_code == 400, token_resp.text
    assert token_resp.json()["error"] == "access_denied"


def test_email_change_journey(page: Page, base_url: str):
    """换邮箱：发码到新邮箱 → 输入验证码 → 邮箱切换并置已验证；新邮箱可登录、旧邮箱失效。"""
    local = f"lite_email_old_{uuid.uuid4().hex[:8]}"
    old_email = f"{local}@example.com"
    new_email = f"lite_email_new_{uuid.uuid4().hex[:8]}@example.com"
    username = _register(base_url, email=old_email)
    _login(page, username)
    email_row = _contact_row(page, "邮箱")

    email_row.get_by_role("button", name="更换").click()
    page.locator("#new-email-input").fill(new_email)
    page.get_by_role("button", name="发验证码").click()
    expect(page.get_by_text("验证码已发到新邮箱")).to_be_visible(timeout=10000)

    page.locator("#email-change-code-input").fill(SMS_TEST_CODE)
    page.get_by_role("button", name="确认更换").click()
    expect(page.get_by_text("邮箱已更换")).to_be_visible(timeout=10000)
    expect(email_row).to_contain_text(new_email, timeout=10000)
    expect(email_row).to_contain_text("已验证", timeout=10000)

    with httpx.Client(base_url=base_url) as client:
        old_login = client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": old_email, "password": "secret1"},
        )
        assert old_login.status_code == 400, old_login.text
        new_login = client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": new_email, "password": "secret1"},
        )
        assert new_login.status_code == 200, new_login.text


def test_phone_rebind_journey(page: Page, base_url: str):
    """换绑手机：已绑定后换新号码，发码到新号码并确认，页面展示新脱敏号码。"""
    username = _register(base_url)
    phone1 = "13900139012"
    phone2 = "13900139013"
    _login(page, username)
    phone_row = _contact_row(page, "手机号")

    _bind_phone(page, phone1, SMS_TEST_CODE)
    expect(phone_row).to_contain_text("139****9012", timeout=10000)

    phone_row.get_by_role("button", name="换绑").click()
    page.locator("#phone-input").fill(phone2)
    page.get_by_role("button", name="发验证码").click()
    expect(page.get_by_text("验证码已发送，请查收短信")).to_be_visible(timeout=10000)
    page.locator("#sms-code-input").fill(SMS_TEST_CODE)
    page.get_by_role("button", name="确认绑定").click()

    expect(page.get_by_text("手机号已更换")).to_be_visible(timeout=10000)
    expect(phone_row).to_contain_text("139****9013", timeout=10000)
    expect(phone_row).to_contain_text("已验证", timeout=10000)


def test_logout_returns_to_login(page: Page, base_url: str):
    """退出登录：清本地登录态并回到登录页，刷新后仍为未登录。"""
    username = _register(base_url)
    _login(page, username)

    page.get_by_role("button", name="账号菜单").click()
    page.get_by_role("menuitem", name="退出登录").click()
    expect(page.get_by_role("button", name="登录", exact=True)).to_be_visible(timeout=10000)

    page.reload()
    expect(page.get_by_role("button", name="登录", exact=True)).to_be_visible(timeout=10000)
    expect(page.get_by_role("heading", name="个人资料")).to_have_count(0)
