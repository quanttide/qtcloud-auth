"""Integration tests for the OAuth 2.0 token endpoint."""

from __future__ import annotations

import uuid

import httpx
import pytest


class TestTokenEndpoint:
    """/oauth/token — unified authentication endpoint."""

    @pytest.mark.integration
    async def test_password_grant_success(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/token",
            data={
                "grant_type": "password",
                "username": "admin",
                "password": "123456",
            },
        )
        assert resp.status_code == 200
        body = resp.json()
        assert "access_token" in body
        assert body["token_type"] == "Bearer"
        assert body["expires_in"] > 0
        assert "refresh_token" in body

    @pytest.mark.integration
    async def test_password_grant_invalid_credentials(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/token",
            data={
                "grant_type": "password",
                "username": "admin",
                "password": "wrongpass",
            },
        )
        assert resp.status_code == 400
        assert resp.json()["error"] == "invalid_grant"

    @pytest.mark.integration
    async def test_sms_code_grant(self, client: httpx.AsyncClient):
        # 先发验证码（SMS_TEST_CODE=123456 时验证码固定）
        resp_send = await client.post("/oauth/sms/send", json={"phone": "13900139000"})
        assert resp_send.status_code == 200

        resp = await client.post(
            "/oauth/token",
            data={
                "grant_type": "sms_code",
                "phone": "13900139000",
                "code": "123456",
            },
        )
        assert resp.status_code == 200
        body = resp.json()
        assert "access_token" in body

    @pytest.mark.integration
    async def test_refresh_token_grant(self, client: httpx.AsyncClient, token: str):
        resp = await client.post(
            "/oauth/token",
            data={
                "grant_type": "refresh_token",
                "refresh_token": token,
            },
        )
        assert resp.status_code == 200
        body = resp.json()
        assert "access_token" in body

    @pytest.mark.integration
    async def test_unsupported_grant_type(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/token",
            data={"grant_type": "client_credentials"},
        )
        assert resp.status_code == 400


class TestSmsEndpoint:
    """/oauth/sms/send — send verification code."""

    @pytest.mark.integration
    async def test_send_sms_success(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/sms/send",
            json={"phone": "13800138000"},
        )
        assert resp.status_code == 200
        assert resp.json() == {"message": "code sent"}

    @pytest.mark.integration
    async def test_send_sms_missing_phone(self, client: httpx.AsyncClient):
        resp = await client.post("/oauth/sms/send", json={})
        assert resp.status_code == 400

    @pytest.mark.integration
    async def test_send_sms_invalid_phone(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/sms/send",
            json={"phone": "invalid"},
        )
        assert resp.status_code == 400


class TestUserInfoEndpoint:
    """/userinfo — OIDC user info."""

    @pytest.mark.integration
    async def test_userinfo_success(self, client: httpx.AsyncClient, access_token: str):
        resp = await client.get(
            "/userinfo",
            headers={"Authorization": f"Bearer {access_token}"},
        )
        assert resp.status_code == 200
        body = resp.json()
        assert "sub" in body
        assert "phone" in body

    @pytest.mark.integration
    async def test_userinfo_no_token(self, client: httpx.AsyncClient):
        resp = await client.get("/userinfo")
        assert resp.status_code == 401

    @pytest.mark.integration
    async def test_userinfo_invalid_token(self, client: httpx.AsyncClient):
        resp = await client.get(
            "/userinfo",
            headers={"Authorization": "Bearer invalid-token"},
        )
        assert resp.status_code == 401


# ── Register（用户名/密码注册） ──

class TestRegisterEndpoint:
    @pytest.mark.integration
    async def test_register_success_and_login(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/register",
            json={"username": "e2e_user", "password": "secret1", "email": "e2e@example.com"},
        )
        assert resp.status_code == 200
        assert "access_token" in resp.json()

        # 注册后即可用密码登录（用户名）
        login = await client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": "e2e_user", "password": "secret1"},
        )
        assert login.status_code == 200
        assert "access_token" in login.json()

        # 也可用邮箱登录
        login_email = await client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": "e2e@example.com", "password": "secret1"},
        )
        assert login_email.status_code == 200

    @pytest.mark.integration
    async def test_register_duplicate(self, client: httpx.AsyncClient):
        payload = {"username": "dup_user", "password": "secret1"}
        first = await client.post("/oauth/register", json=payload)
        assert first.status_code == 200
        second = await client.post("/oauth/register", json=payload)
        assert second.status_code == 409

    @pytest.mark.integration
    async def test_register_validation(self, client: httpx.AsyncClient):
        cases = [
            ({"username": "x", "password": "secret1"}, 400),          # username 太短
            ({"username": "valid_name", "password": "123"}, 400),     # password 太短
            ({"username": "bad_email", "password": "secret1", "email": "nope"}, 400),
            ({"username": "bad_phone", "password": "secret1", "phone": "123"}, 400),
        ]
        for payload, want in cases:
            resp = await client.post("/oauth/register", json=payload)
            assert resp.status_code == want, f"{payload}: {resp.status_code} != {want}"


async def _register_user(
    client: httpx.AsyncClient, *, email: str | None = None, phone: str | None = None
) -> tuple[str, dict[str, str], httpx.Response]:
    """注册一个唯一账号，返回 (username, 请求头, 注册响应)。"""
    username = f"oauth_{uuid.uuid4().hex[:8]}"
    payload: dict[str, str] = {"username": username, "password": "secret1"}
    if email:
        payload["email"] = email
    if phone:
        payload["phone"] = phone
    resp = await client.post("/oauth/register", json=payload)
    assert resp.status_code == 200, resp.text
    token = resp.json()["access_token"]
    return username, {"Authorization": f"Bearer {token}"}, resp


class TestEmailVerificationEndpoint:
    """/oauth/email/send 与 /oauth/email/verify——只认登录态，收件地址取自账号。"""

    @pytest.mark.integration
    async def test_email_send_requires_login(self, client: httpx.AsyncClient):
        resp = await client.post("/oauth/email/send")
        assert resp.status_code == 401
        verify = await client.post("/oauth/email/verify", json={"code": "123456"})
        assert verify.status_code == 401

    @pytest.mark.integration
    async def test_email_verify_flow_updates_userinfo(self, client: httpx.AsyncClient):
        email = f"e2e_{uuid.uuid4().hex[:8]}@example.com"
        _, headers, _ = await _register_user(client, email=email)

        send = await client.post("/oauth/email/send", headers=headers)
        assert send.status_code == 200, send.text

        wrong = await client.post("/oauth/email/verify", json={"code": "000000"}, headers=headers)
        assert wrong.status_code == 400
        assert wrong.json()["error"] == "invalid_grant"

        ok = await client.post("/oauth/email/verify", json={"code": "123456"}, headers=headers)
        assert ok.status_code == 200, ok.text
        assert ok.json() == {"email_verified": True}

        info = await client.get("/userinfo", headers=headers)
        assert info.status_code == 200
        assert info.json()["email_verified"] is True
        assert info.json()["is_active"] is True

        again = await client.post("/oauth/email/send", headers=headers)
        assert again.status_code == 409

    @pytest.mark.integration
    async def test_email_wrong_code_keeps_unverified(self, client: httpx.AsyncClient):
        email = f"e2e_{uuid.uuid4().hex[:8]}@example.com"
        _, headers, _ = await _register_user(client, email=email)
        send = await client.post("/oauth/email/send", headers=headers)
        assert send.status_code == 200

        wrong = await client.post("/oauth/email/verify", json={"code": "000000"}, headers=headers)
        assert wrong.status_code == 400

        info = await client.get("/userinfo", headers=headers)
        assert info.status_code == 200
        assert info.json()["email_verified"] is False


class TestEmailChangeEndpoint:
    """/oauth/email/change 与 /oauth/email/change/verify——换邮箱。"""

    @pytest.mark.integration
    async def test_email_change_requires_login(self, client: httpx.AsyncClient):
        resp = await client.post("/oauth/email/change", json={"email": "x@example.com"})
        assert resp.status_code == 401
        verify = await client.post(
            "/oauth/email/change/verify", json={"email": "x@example.com", "code": "123456"}
        )
        assert verify.status_code == 401

    @pytest.mark.integration
    async def test_email_change_flow(self, client: httpx.AsyncClient):
        old_email = f"old_{uuid.uuid4().hex[:8]}@example.com"
        new_email = f"new_{uuid.uuid4().hex[:8]}@example.com"
        username, headers, _ = await _register_user(client, email=old_email)

        send = await client.post(
            "/oauth/email/change", json={"email": new_email}, headers=headers
        )
        assert send.status_code == 200, send.text

        wrong = await client.post(
            "/oauth/email/change/verify",
            json={"email": new_email, "code": "000000"},
            headers=headers,
        )
        assert wrong.status_code == 400
        assert wrong.json()["error"] == "invalid_grant"

        ok = await client.post(
            "/oauth/email/change/verify",
            json={"email": new_email, "code": "123456"},
            headers=headers,
        )
        assert ok.status_code == 200, ok.text
        assert ok.json()["email"] == new_email
        assert ok.json()["email_verified"] is True

        info = await client.get("/userinfo", headers=headers)
        assert info.status_code == 200
        assert info.json()["email"] == new_email
        assert info.json()["email_verified"] is True

        # 登录凭证随之切换：新邮箱能登录，旧邮箱不能
        new_login = await client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": new_email, "password": "secret1"},
        )
        assert new_login.status_code == 200, new_login.text
        old_login = await client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": old_email, "password": "secret1"},
        )
        assert old_login.status_code == 400
        # 用户名仍可登录
        user_login = await client.post(
            "/oauth/token",
            data={"grant_type": "password", "username": username, "password": "secret1"},
        )
        assert user_login.status_code == 200

    @pytest.mark.integration
    async def test_email_change_conflict_and_unchanged(self, client: httpx.AsyncClient):
        taken_email = f"taken_{uuid.uuid4().hex[:8]}@example.com"
        await _register_user(client, email=taken_email)
        old_email = f"old_{uuid.uuid4().hex[:8]}@example.com"
        _, headers, _ = await _register_user(client, email=old_email)

        taken = await client.post(
            "/oauth/email/change", json={"email": taken_email}, headers=headers
        )
        assert taken.status_code == 409, taken.text
        assert taken.json()["error"] == "email_taken"

        same = await client.post(
            "/oauth/email/change", json={"email": old_email}, headers=headers
        )
        assert same.status_code == 400


class TestPhoneBindEndpoint:
    """/oauth/phone/bind——登录态专用，验证码一次性，手机号被占用 409。"""

    @pytest.mark.integration
    async def test_phone_bind_requires_login(self, client: httpx.AsyncClient):
        resp = await client.post(
            "/oauth/phone/bind", json={"phone": "13900139021", "code": "123456"}
        )
        assert resp.status_code == 401

    @pytest.mark.integration
    async def test_phone_bind_flow(self, client: httpx.AsyncClient):
        phone = f"139{uuid.uuid4().int % 100000000:08d}"
        _, headers, _ = await _register_user(client)

        send = await client.post("/oauth/sms/send", json={"phone": phone})
        assert send.status_code == 200, send.text

        bound = await client.post(
            "/oauth/phone/bind", json={"phone": phone, "code": "123456"}, headers=headers
        )
        assert bound.status_code == 204, bound.text

        info = await client.get("/userinfo", headers=headers)
        assert info.status_code == 200
        assert info.json()["phone"] == phone
        assert info.json()["phone_verified"] is True

        # 手机号已被占用：另一账号绑定同一号码 409
        _, other_headers, _ = await _register_user(client)
        # 同一手机号 60s 限流不影响绑定校验（绑定用已有码或先占用）
        taken = await client.post(
            "/oauth/phone/bind", json={"phone": phone, "code": "123456"}, headers=other_headers
        )
        assert taken.status_code == 409, taken.text
        assert taken.json()["error"] == "phone_taken"

    @pytest.mark.integration
    async def test_phone_rebind_changes_phone(self, client: httpx.AsyncClient):
        phone1 = f"139{uuid.uuid4().int % 100000000:08d}"
        phone2 = f"138{uuid.uuid4().int % 100000000:08d}"
        _, headers, _ = await _register_user(client)

        for phone in (phone1, phone2):
            send = await client.post("/oauth/sms/send", json={"phone": phone})
            assert send.status_code == 200, send.text
            bound = await client.post(
                "/oauth/phone/bind", json={"phone": phone, "code": "123456"}, headers=headers
            )
            assert bound.status_code == 204, bound.text

        info = await client.get("/userinfo", headers=headers)
        assert info.status_code == 200
        assert info.json()["phone"] == phone2
        assert info.json()["phone_verified"] is True

    @pytest.mark.integration
    async def test_phone_bind_wrong_code(self, client: httpx.AsyncClient):
        phone = f"139{uuid.uuid4().int % 100000000:08d}"
        _, headers, _ = await _register_user(client)
        send = await client.post("/oauth/sms/send", json={"phone": phone})
        assert send.status_code == 200

        bad = await client.post(
            "/oauth/phone/bind", json={"phone": phone, "code": "000000"}, headers=headers
        )
        assert bad.status_code == 400
        assert bad.json()["error"] == "invalid_grant"
        info = await client.get("/userinfo", headers=headers)
        assert info.json()["phone"] == ""
