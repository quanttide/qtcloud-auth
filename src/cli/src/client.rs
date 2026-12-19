//! 身份云的四个调用：领设备码、轮询令牌、查身份、建与撤销长期令牌。

use std::thread::sleep;
use std::time::{Duration, Instant};

use serde::{Deserialize, Serialize};

use crate::Error;

/// 设备授权申请的响应（RFC 8628 §3.2）。
#[derive(Debug, Clone, Deserialize)]
pub struct DeviceAuthorization {
    pub device_code: String,
    pub user_code: String,
    pub verification_uri: String,
    #[serde(default)]
    pub verification_uri_complete: String,
    #[serde(default = "default_expires_in")]
    pub expires_in: u64,
    #[serde(default = "default_interval")]
    pub interval: u64,
}

fn default_expires_in() -> u64 {
    600
}

fn default_interval() -> u64 {
    5
}

/// 轮询的三种结局。
#[derive(Debug)]
pub enum Poll {
    /// 人还没确认，接着等。
    Pending { interval: u64 },
    /// 人确认了，给回登录态令牌。
    Granted { access_token: String },
}

/// 网关 502/503/504 属于认证服务冷启动（RDS 空闲唤醒约 1 分钟），按接入约定自动重试 3 次 × 3 秒。
const WAKE_RETRY_ATTEMPTS: u32 = 3;
const WAKE_RETRY_DELAY: Duration = Duration::from_secs(3);

/// 身份云客户端。
pub struct Client {
    base: String,
    agent: ureq::Agent,
}

impl Client {
    /// 按身份云地址建客户端。
    pub fn new(base: &str) -> Self {
        Self {
            base: base.trim_end_matches('/').to_string(),
            agent: ureq::AgentBuilder::new()
                .timeout(Duration::from_secs(20))
                .build(),
        }
    }

    /// 身份云地址（凭据按它分节）。
    pub fn base(&self) -> &str {
        &self.base
    }

    /// 领一组设备码。
    pub fn device_authorization(
        &self,
        client_id: &str,
        scope: &str,
    ) -> Result<DeviceAuthorization, Error> {
        let response = request_with_retry(|| {
            self.agent
                .post(&format!("{}/oauth/device_authorization", self.base))
                .send_form(&[("client_id", client_id), ("scope", scope)])
                .map_err(Box::new)
        });
        parse(response)
    }

    /// 轮询一次令牌端点。
    pub fn poll_token(&self, device_code: &str) -> Result<Poll, Error> {
        let response = request_with_retry(|| {
            self.agent
                .post(&format!("{}/oauth/token", self.base))
                .send_form(&[
                    ("grant_type", "urn:ietf:params:oauth:grant-type:device_code"),
                    ("device_code", device_code),
                ])
                .map_err(Box::new)
        });
        match parse_token_response(response) {
            Ok(token) => Ok(Poll::Granted {
                access_token: token,
            }),
            Err(Error::Remote { code, description }) if code == "authorization_pending" => {
                let _ = description;
                Ok(Poll::Pending {
                    interval: default_interval(),
                })
            }
            Err(Error::Remote { code, description }) if code == "slow_down" => {
                let _ = description;
                Ok(Poll::Pending {
                    interval: default_interval() + 5,
                })
            }
            Err(error) => Err(error),
        }
    }

    /// 一直等到人确认为止，或超时退出。
    pub fn wait_for_token(&self, authorization: &DeviceAuthorization) -> Result<String, Error> {
        let deadline = Instant::now() + Duration::from_secs(authorization.expires_in);
        let mut interval = authorization.interval.max(1);
        while Instant::now() < deadline {
            sleep(Duration::from_secs(interval));
            match self.poll_token(&authorization.device_code)? {
                Poll::Granted { access_token } => return Ok(access_token),
                Poll::Pending { interval: next } => interval = next,
            }
        }
        Err(Error::Login("短码已过期，重新跑一次 login".to_string()))
    }

    /// 用登录态令牌建一个长期令牌，返回明文（只此一次）。
    pub fn create_personal_token(&self, access_token: &str, name: &str) -> Result<String, Error> {
        let response = request_with_retry(|| {
            self.agent
                .post(&format!("{}/tokens", self.base))
                .set("Authorization", &format!("Bearer {access_token}"))
                .send_json(serde_json::json!({ "name": name, "expires_in_days": 0 }))
                .map_err(Box::new)
        });
        let body: CreatedToken = parse(response)?;
        Ok(body.token)
    }

    /// 当前令牌对应的账号。
    pub fn userinfo(&self, token: &str) -> Result<UserInfo, Error> {
        let response = request_with_retry(|| {
            self.agent
                .get(&format!("{}/userinfo", self.base))
                .set("Authorization", &format!("Bearer {token}"))
                .call()
                .map_err(Box::new)
        });
        parse(response)
    }

    /// 列本人的长期令牌。
    pub fn list_tokens(&self, token: &str) -> Result<Vec<TokenSummary>, Error> {
        let response = request_with_retry(|| {
            self.agent
                .get(&format!("{}/tokens", self.base))
                .set("Authorization", &format!("Bearer {token}"))
                .call()
                .map_err(Box::new)
        });
        let body: TokenList = parse(response)?;
        Ok(body.tokens)
    }

    /// 撤销一个长期令牌。
    pub fn revoke_token(&self, token: &str, id: &str) -> Result<(), Error> {
        let response = request_with_retry(|| {
            self.agent
                .delete(&format!("{}/tokens/{id}", self.base))
                .set("Authorization", &format!("Bearer {token}"))
                .call()
                .map_err(Box::new)
        });
        parse_empty(response)
    }

    /// 列出 OAuth 客户端（服务账号），永不返回 secret。
    pub fn list_clients(&self, token: &str) -> Result<Vec<ServiceClient>, Error> {
        let response = request_with_retry(|| {
            self.agent
                .get(&format!("{}/admin/clients", self.base))
                .set("Authorization", &format!("Bearer {token}"))
                .call()
                .map_err(Box::new)
        });
        let body: ClientList = parse(response)?;
        Ok(body.clients)
    }

    /// 登记服务账号 / OAuth 客户端，返回一次性明文 secret（若有）。
    pub fn create_client(
        &self,
        token: &str,
        req: &CreateClientRequest,
    ) -> Result<CreatedClient, Error> {
        let response = request_with_retry(|| {
            self.agent
                .post(&format!("{}/admin/clients", self.base))
                .set("Authorization", &format!("Bearer {token}"))
                .send_json(req)
                .map_err(Box::new)
        });
        parse(response)
    }

    /// 启用 / 停用客户端。
    pub fn set_client_disabled(
        &self,
        token: &str,
        client_id: &str,
        disabled: bool,
    ) -> Result<(), Error> {
        let response = request_with_retry(|| {
            self.agent
                .request("PATCH", &format!("{}/admin/clients/{client_id}", self.base))
                .set("Authorization", &format!("Bearer {token}"))
                .send_json(serde_json::json!({ "disabled": disabled }))
                .map_err(Box::new)
        });
        parse_empty(response)
    }

    /// 轮换机密客户端 secret，返回一次性新明文。
    pub fn rotate_client_secret(
        &self,
        token: &str,
        client_id: &str,
    ) -> Result<RotatedSecret, Error> {
        let response = request_with_retry(|| {
            self.agent
                .post(&format!(
                    "{}/admin/clients/{client_id}/rotate-secret",
                    self.base
                ))
                .set("Authorization", &format!("Bearer {token}"))
                .call()
                .map_err(Box::new)
        });
        parse(response)
    }
}


/// OAuth 客户端（服务账号）视图，字段与 provider OAuthClientView 对齐。
#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct ServiceClient {
    pub client_id: String,
    #[serde(default)]
    pub name: String,
    #[serde(default)]
    pub redirect_uris: Vec<String>,
    #[serde(default)]
    pub scopes: Vec<String>,
    #[serde(default)]
    pub audiences: Vec<String>,
    #[serde(default)]
    pub grant_types: Vec<String>,
    #[serde(default)]
    pub public: bool,
    #[serde(default)]
    pub disabled: bool,
    #[serde(default)]
    pub created_at: String,
}

#[derive(Debug, Clone, Deserialize)]
pub struct ClientList {
    #[serde(default)]
    pub clients: Vec<ServiceClient>,
}

#[derive(Debug, Clone, Serialize)]
pub struct CreateClientRequest {
    pub name: String,
    pub grant_types: Vec<String>,
    pub scopes: Vec<String>,
    pub audiences: Vec<String>,
    pub public: bool,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub redirect_uris: Vec<String>,
}

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct CreatedClient {
    #[serde(flatten)]
    pub client: ServiceClient,
    #[serde(default)]
    pub client_secret: String,
}

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct RotatedSecret {
    pub client_id: String,
    pub client_secret: String,
}

#[derive(Debug, Clone, Deserialize)]
pub struct CreatedToken {
    pub token: String,
}

#[derive(Debug, Clone, Deserialize)]
pub struct TokenList {
    #[serde(default)]
    pub tokens: Vec<TokenSummary>,
}

#[derive(Debug, Clone, Deserialize)]
pub struct TokenSummary {
    pub id: String,
    #[serde(default)]
    pub prefix: String,
    #[serde(default)]
    pub revoked_at: Option<String>,
}

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct UserInfo {
    #[serde(rename = "sub", default)]
    pub subject: String,
    #[serde(default)]
    pub username: String,
    #[serde(default)]
    pub nickname: String,
    #[serde(default)]
    pub email: String,
    /// 邮箱是否已验证；服务端返回该字段时才显示。
    #[serde(default)]
    pub email_verified: Option<bool>,
    /// 账号是否可用；服务端返回该字段时才显示（停用账号在 /userinfo 已被拒绝）。
    #[serde(default)]
    pub is_active: Option<bool>,
}

/// 网关 502/503/504 属于认证服务冷启动：按接入约定重试 3 次 × 3 秒。
/// 重试耗尽后给出明确提示，不把冷启动当成登录失败。
fn request_with_retry(
    mut send: impl FnMut() -> Result<ureq::Response, Box<ureq::Error>>,
) -> Result<ureq::Response, Error> {
    let mut attempt = 0;
    loop {
        match send() {
            Ok(response) => return Ok(response),
            Err(error) => match *error {
                ureq::Error::Status(status, _response) if is_waking(status) => {
                    if attempt >= WAKE_RETRY_ATTEMPTS {
                        return Err(Error::Http(format!(
                            "认证服务正在唤醒（HTTP {status}），已重试 {WAKE_RETRY_ATTEMPTS} 次，请稍后再试"
                        )));
                    }
                    attempt += 1;
                    eprintln!(
                        "认证服务正在唤醒（HTTP {status}），第 {attempt}/{WAKE_RETRY_ATTEMPTS} 次重试…"
                    );
                    sleep(WAKE_RETRY_DELAY);
                }
                error => return Err(map_http(error)),
            },
        }
    }
}

fn is_waking(status: u16) -> bool {
    matches!(status, 502..=504)
}

fn parse<T: serde::de::DeserializeOwned>(
    response: Result<ureq::Response, Error>,
) -> Result<T, Error> {
    let response = response?;
    response
        .into_json::<T>()
        .map_err(|error| Error::Http(error.to_string()))
}

fn parse_token_response(response: Result<ureq::Response, Error>) -> Result<String, Error> {
    #[derive(Deserialize)]
    struct Token {
        access_token: String,
    }
    let body: Token = parse(response)?;
    Ok(body.access_token)
}

fn parse_empty(response: Result<ureq::Response, Error>) -> Result<(), Error> {
    response?;
    Ok(())
}

/// 把 HTTP 失败翻译成身份云的错误码与说明。
fn map_http(error: ureq::Error) -> Error {
    match error {
        ureq::Error::Status(_, response) => {
            #[derive(Deserialize)]
            struct Failure {
                #[serde(default)]
                error: String,
                #[serde(default)]
                error_description: String,
                #[serde(default)]
                message: String,
            }
            match response.into_json::<Failure>() {
                Ok(failure) => {
                    let code = if failure.error.is_empty() {
                        "unknown".to_string()
                    } else {
                        failure.error
                    };
                    let mut description = if failure.error_description.is_empty() {
                        failure.message
                    } else {
                        failure.error_description
                    };
                    if code == "forbidden" && description.is_empty() {
                        description = "需要管理员权限".to_string();
                    }
                    Error::Remote { code, description }
                }
                Err(_) => Error::Http("身份云返回了无法解析的错误".to_string()),
            }
        }
        other => Error::Http(other.to_string()),
    }
}

#[cfg(test)]
mod tests {
    use super::{is_waking, UserInfo};

    #[test]
    fn userinfo_missing_status_fields_stay_none() {
        let user: UserInfo =
            serde_json::from_str(r#"{"sub":"u1","username":"alice","email":"alice@example.com"}"#)
                .unwrap();
        assert_eq!(user.email_verified, None);
        assert_eq!(user.is_active, None);
    }

    #[test]
    fn userinfo_present_status_fields_are_read() {
        let user: UserInfo =
            serde_json::from_str(r#"{"sub":"u1","email_verified":true,"is_active":false}"#)
                .unwrap();
        assert_eq!(user.email_verified, Some(true));
        assert_eq!(user.is_active, Some(false));
    }

    #[test]
    fn wake_statuses_are_502_to_504() {
        assert!(is_waking(502));
        assert!(is_waking(503));
        assert!(is_waking(504));
        assert!(!is_waking(500));
        assert!(!is_waking(400));
    }
}
