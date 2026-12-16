"""lite 系统测试：真实浏览器 + 真实 lite Web + 真实 Provider + 独立测试库。

验证码旅程的短信与手机侧为模拟流程：provider 以 SMS_TEST_CODE 固定验证码、
短信驱动为 console（验证码打日志，不真发短信），手机收到验证码这一步由测试代为输入。

旅程：lite 密码登录 → 绑定手机号（发码 → 手机收码（模拟）→ 输入 → 服务端验证绑定）。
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


def _register(base_url: str) -> str:
    """经 API 注册一个新账号（lite 无注册页），返回用户名。"""
    username = f"lite_e2e_{uuid.uuid4().hex[:8]}"
    with httpx.Client(base_url=base_url) as client:
        response = client.post(
            "/oauth/register",
            json={"username": username, "password": "secret1"},
        )
        assert response.status_code == 200, response.text
    return username


def _login(page: Page, username: str) -> None:
    page.locator("#login-username").click()
    page.keyboard.insert_text(username)
    page.locator("#login-password").click()
    page.keyboard.insert_text("secret1")
    page.get_by_role("button", name="登录").click()
    expect(page.get_by_role("heading", name="账号信息")).to_be_visible(timeout=10000)


def _phone_row(page: Page):
    """账号页基础信息里的手机号行（邮箱行也含“未绑定”，须限定范围）。"""
    return page.locator(".detailRow").filter(has_text="手机号")


def _bind_phone(page: Page, phone: str, code: str) -> None:
    """在账号页走绑定手机号表单：输入手机号 → 发验证码 → 输入验证码 → 确认绑定。"""
    page.get_by_role("button", name="绑定").click()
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
    expect(_phone_row(page)).to_contain_text("未绑定")

    _bind_phone(page, phone, SMS_TEST_CODE)
    expect(page.get_by_text("手机号已绑定")).to_be_visible(timeout=10000)
    # 服务端验证通过后：账号页展示手机号与已验证标记，绑定入口消失
    expect(page.get_by_text(phone)).to_be_visible(timeout=10000)
    expect(page.get_by_text("（已验证）")).to_be_visible(timeout=10000)
    expect(page.get_by_role("button", name="绑定")).to_have_count(0)


def test_wrong_code_rejected(page: Page, base_url: str):
    """验证码错误时服务端拒绝：绑定失败，手机号保持未绑定。"""
    username = _register(base_url)
    phone = "13900139001"
    _login(page, username)
    expect(_phone_row(page)).to_contain_text("未绑定")

    _bind_phone(page, phone, "000000")
    expect(page.get_by_text("验证码无效或已过期")).to_be_visible(timeout=10000)
    expect(_phone_row(page)).to_contain_text("未绑定")
    expect(page.get_by_role("button", name="绑定")).to_be_visible()
