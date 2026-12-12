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
        let response = self
            .agent
            .post(&format!("{}/oauth/device_authorization", self.base))
            .send_form(&[("client_id", client_id), ("scope", scope)]);
        parse(response)
    }

    /// 轮询一次令牌端点。
    pub fn poll_token(&self, device_code: &str) -> Result<Poll, Error> {
        let response = self
            .agent
            .post(&format!("{}/oauth/token", self.base))
            .send_form(&[
                ("grant_type", "urn:ietf:params:oauth:grant-type:device_code"),
                ("device_code", device_code),
            ]);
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
        let response = self
            .agent
            .post(&format!("{}/tokens", self.base))
            .set("Authorization", &format!("Bearer {access_token}"))
            .send_json(serde_json::json!({ "name": name, "expires_in_days": 0 }));
        let body: CreatedToken = parse(response)?;
        Ok(body.token)
    }

    /// 当前令牌对应的账号。
    pub fn userinfo(&self, token: &str) -> Result<UserInfo, Error> {
        let response = self
            .agent
            .get(&format!("{}/userinfo", self.base))
            .set("Authorization", &format!("Bearer {token}"))
            .call();
        parse(response)
    }

    /// 列本人的长期令牌。
    pub fn list_tokens(&self, token: &str) -> Result<Vec<TokenSummary>, Error> {
        let response = self
            .agent
            .get(&format!("{}/tokens", self.base))
            .set("Authorization", &format!("Bearer {token}"))
            .call();
        let body: TokenList = parse(response)?;
        Ok(body.tokens)
    }

    /// 撤销一个长期令牌。
    pub fn revoke_token(&self, token: &str, id: &str) -> Result<(), Error> {
        let response = self
            .agent
            .delete(&format!("{}/tokens/{id}", self.base))
            .set("Authorization", &format!("Bearer {token}"))
            .call();
        parse_empty(response)
    }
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
    /// 邮箱是否已验证；未验证时 whoami 给出提示。
    #[serde(default)]
    pub email_verified: bool,
    /// 账号是否可用；false 表示已停用（此时 /userinfo 已被服务端拒绝）。
    #[serde(default = "default_active")]
    pub is_active: bool,
}

fn default_active() -> bool {
    true
}

fn parse<T: serde::de::DeserializeOwned>(
    response: Result<ureq::Response, ureq::Error>,
) -> Result<T, Error> {
    let response = response.map_err(map_http)?;
    response
        .into_json::<T>()
        .map_err(|error| Error::Http(error.to_string()))
}

fn parse_token_response(response: Result<ureq::Response, ureq::Error>) -> Result<String, Error> {
    #[derive(Deserialize)]
    struct Token {
        access_token: String,
    }
    let body: Token = parse(response)?;
    Ok(body.access_token)
}

fn parse_empty(response: Result<ureq::Response, ureq::Error>) -> Result<(), Error> {
    response.map_err(map_http)?;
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
                Ok(failure) => Error::Remote {
                    code: if failure.error.is_empty() {
                        "unknown".to_string()
                    } else {
                        failure.error
                    },
                    description: if failure.error_description.is_empty() {
                        failure.message
                    } else {
                        failure.error_description
                    },
                },
                Err(_) => Error::Http("身份云返回了无法解析的错误".to_string()),
            }
        }
        other => Error::Http(other.to_string()),
    }
}
