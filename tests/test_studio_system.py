"""Studio 系统测试：真实浏览器 + 真实 Studio Web + 真实 Provider + 独立测试库。

由 scripts/run-studio-system-tests.sh 启动完整测试环境；未设置 STUDIO_URL 时跳过。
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
        not os.environ.get("STUDIO_URL"),
        reason="需要通过 scripts/run-studio-system-tests.sh 启动完整测试环境",
    ),
]


@pytest.fixture(scope="session")
def api_url() -> str:
    return os.environ.get("TEST_BASE_URL", "http://localhost:8080")


@pytest.fixture(scope="session")
def admin_password() -> str:
    return os.environ.get("STUDIO_ADMIN_PASSWORD", "123456")


@pytest.fixture(scope="session")
def admin_token(api_url: str, admin_password: str) -> str:
    with httpx.Client(base_url=api_url) as client:
        response = client.post(
            "/oauth/token",
            data={
                "grant_type": "password",
                "username": "admin",
                "password": admin_password,
            },
        )
        response.raise_for_status()
        return response.json()["access_token"]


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


def _enable_semantics(page: Page) -> None:
    placeholder = page.locator("flt-semantics-placeholder")
    placeholder.wait_for(state="attached", timeout=30000)
    placeholder.evaluate("e => e.click()")
    page.locator('input[aria-label="账号（手机号/邮箱/用户名）"]').wait_for(
        state="visible", timeout=30000
    )


@pytest.fixture
def page(browser):
    page = browser.new_page()
    page.goto(os.environ["STUDIO_URL"])
    _enable_semantics(page)
    yield page
    page.close()


@pytest.fixture
def users(api_url: str, admin_token: str):
    prefix = f"e2e_{uuid.uuid4().hex[:8]}"

    def create(base: str, **kwargs) -> str:
        username = f"{prefix}_{base}"
        payload = {"username": username, "password": "secret1", **kwargs}
        with httpx.Client(base_url=api_url) as client:
            response = client.post("/oauth/register", json=payload)
            assert response.status_code == 200, response.text
        return username

    yield create

    with httpx.Client(base_url=api_url) as client:
        response = client.get(
            "/admin/users",
            headers={"Authorization": f"Bearer {admin_token}"},
        )
        if response.status_code == 200:
            for row in response.json():
                if row["username"].startswith(prefix):
                    client.delete(
                        f"/admin/users/{row['username']}",
                        headers={"Authorization": f"Bearer {admin_token}"},
                    )


def _login(page: Page, username: str, password: str) -> None:
    account = page.locator('input[aria-label="账号（手机号/邮箱/用户名）"]')
    account.click()
    page.keyboard.insert_text(username)
    password_input = page.locator('input[aria-label="密码"]')
    password_input.click()
    page.keyboard.insert_text(password)
    page.get_by_role("button", name="登录").click()


def _login_admin(page: Page, admin_password: str) -> None:
    _login(page, "admin", admin_password)
    expect(page.get_by_text("系统账号")).to_be_visible(timeout=10000)


def _search(page: Page, text: str) -> None:
    box = page.locator('input[data-semantics-role="text-field"]').last
    box.click()
    page.keyboard.press("Control+A")
    if text:
        page.keyboard.insert_text(text)
    else:
        page.keyboard.press("Backspace")
    page.wait_for_timeout(300)


def _replace_input(page: Page, label: str, text: str) -> None:
    field = page.get_by_label(label)
    field.click()
    page.keyboard.press("Control+A")
    page.keyboard.insert_text(text)


def _open_row_menu(page: Page, username: str) -> None:
    row = page.get_by_role("row").filter(has_text=username)
    row.get_by_role("button", name="账号操作").click()
    page.wait_for_timeout(300)


def _drawer_button(page: Page, label: str) -> None:
    page.get_by_role("button", name=label).click()
    page.wait_for_timeout(300)


def _close_drawer(page: Page) -> None:
    page.get_by_role("button", name="关闭").click()
    page.wait_for_timeout(300)


def _click_menu_item(page: Page, label: str) -> None:
    page.locator(f'flt-semantics[aria-label="{label}"]').last.click()
    page.wait_for_timeout(300)


def _get_user(api_url: str, admin_token: str, username: str) -> dict:
    with httpx.Client(base_url=api_url) as client:
        response = client.get(
            "/admin/users",
            headers={"Authorization": f"Bearer {admin_token}"},
        )
        response.raise_for_status()
        for row in response.json():
            if row["username"] == username:
                return row
    raise AssertionError(f"账号不存在: {username}")


def test_admin_login_list_reload_logout(page: Page, users, admin_password: str):
    alice = users("alice", nickname="Alice", email="alice@test.local")
    _login_admin(page, admin_password)
    expect(page.get_by_role("row").filter(has_text=alice)).to_be_visible()

    page.reload()
    _enable_semantics(page)
    expect(page.get_by_text("管理员登录")).to_be_visible()

    _login_admin(page, admin_password)
    page.get_by_role("button", name="退出").click()
    expect(page.get_by_text("管理员登录")).to_be_visible()


def test_non_admin_login_denied(page: Page, users):
    normal = users("normal")
    _login(page, normal, "secret1")
    expect(page.get_by_text("需要管理员权限")).to_be_visible(timeout=10000)


def test_search_and_combined_filters(page: Page, users, admin_password: str):
    alice = users("alice", email="alice@test.local")
    charlie = users("charlie")
    _login_admin(page, admin_password)

    _search(page, alice)
    expect(page.get_by_role("row").filter(has_text=alice)).to_be_visible()
    expect(page.get_by_role("row").filter(has_text=charlie)).to_have_count(0)

    _search(page, "")
    page.get_by_role("button", name="角色：全部").first.click()
    _click_menu_item(page, "角色：普通用户")
    expect(page.get_by_role("row").filter(has_text=alice)).to_be_visible()
    expect(page.get_by_role("row").filter(has_text=charlie)).to_be_visible()
    expect(page.get_by_role("row").filter(has_text="admin")).to_have_count(0)

    page.get_by_role("button", name="邮箱验证：全部").click()
    _click_menu_item(page, "邮箱验证：未验证")
    expect(page.get_by_role("row").filter(has_text=alice)).to_be_visible()
    expect(page.get_by_role("row").filter(has_text=charlie)).to_have_count(0)

    page.get_by_role("button", name="邮箱验证：未验证").first.click()
    _click_menu_item(page, "邮箱验证：已验证")
    expect(page.get_by_text("没有匹配的账号")).to_be_visible()

    page.get_by_role("button", name="清除筛选").first.click()
    expect(page.get_by_role("row").filter(has_text=alice)).to_be_visible()
    expect(page.get_by_role("row").filter(has_text=charlie)).to_be_visible()


def test_promote_user_to_admin(page: Page, users, api_url: str, admin_token: str, admin_password: str):
    alice = users("alice")
    _login_admin(page, admin_password)
    _search(page, alice)
    _open_row_menu(page, alice)
    _drawer_button(page, "设为管理员")
    expect(
        page.get_by_text(re.compile(rf"将“{re.escape(alice)}”设为管理员"))
    ).to_be_visible()
    page.get_by_role("button", name="设为管理员").last.click()
    _close_drawer(page)
    expect(page.get_by_role("row").filter(has_text=alice)).to_contain_text("管理员")
    assert _get_user(api_url, admin_token, alice)["role_id"] == "admin"


def test_edit_username_and_email(page: Page, users, api_url: str, admin_token: str, admin_password: str):
    alice = users("alice", email="alice@test.local")
    before = _get_user(api_url, admin_token, alice)
    _login_admin(page, admin_password)
    _search(page, alice)

    _open_row_menu(page, alice)
    _drawer_button(page, "修改用户名")
    _replace_input(page, "用户名", f"{alice}_new")
    page.get_by_role("button", name="保存").click()
    _close_drawer(page)
    expect(page.get_by_role("row").filter(has_text=f"{alice}_new")).to_be_visible()
    after = _get_user(api_url, admin_token, f"{alice}_new")
    assert after["id"] == before["id"]

    _open_row_menu(page, f"{alice}_new")
    _drawer_button(page, "修改邮箱")
    _replace_input(page, "邮箱", "new-alice@test.local")
    page.get_by_role("button", name="保存").click()
    _close_drawer(page)
    expect(page.get_by_role("row").filter(has_text="new-alice@test.local")).to_be_visible()
    updated = _get_user(api_url, admin_token, f"{alice}_new")
    assert updated["email"] == "new-alice@test.local"
    assert updated["email_verified"] is False


def test_delete_account(page: Page, users, api_url: str, admin_token: str, admin_password: str):
    bob = users("bob")
    _login_admin(page, admin_password)
    _search(page, bob)
    _open_row_menu(page, bob)
    _drawer_button(page, "删除账号")
    expect(page.get_by_text(f"删除账号“{bob}”？")).to_be_visible()
    page.get_by_role("button", name="删除账号").last.click()
    expect(page.get_by_role("row").filter(has_text=bob)).to_have_count(0)

    with httpx.Client(base_url=api_url) as client:
        response = client.get(
            "/admin/users",
            headers={"Authorization": f"Bearer {admin_token}"},
        )
        assert all(row["username"] != bob for row in response.json())
        login = client.post(
            "/oauth/token",
            data={
                "grant_type": "password",
                "username": bob,
                "password": "secret1",
            },
        )
        assert login.status_code == 400


def test_self_protection_ui(page: Page, admin_password: str):
    _login_admin(page, admin_password)
    _open_row_menu(page, "admin")
    expect(page.get_by_text("不能修改自己的角色")).to_be_visible()
    expect(page.get_by_text("不能删除当前账号")).to_be_visible()
