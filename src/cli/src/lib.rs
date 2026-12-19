//! 量潮身份云命令行：用设备码登录（RFC 8628），本地只留长期令牌。

pub mod client;
pub mod credential;

use thiserror::Error;

/// 令牌前缀的长度：身份云按 `qtpat_` 加 8 位存前缀，命令行按同样长度取，才对得上。
pub const PREFIX_LEN: usize = 14;

/// 取令牌前缀（服务端列表里就是这一段）。
pub fn token_prefix(token: &str) -> String {
    token.chars().take(PREFIX_LEN).collect()
}

#[derive(Debug, Error)]
pub enum Error {
    #[error("请求失败：{0}")]
    Http(String),

    #[error("身份云返回错误：{code}：{description}")]
    Remote { code: String, description: String },

    #[error("还没登录，先跑 qtcloud-auth login")]
    NotLoggedIn,

    #[error("读写凭据失败：{0}")]
    Credential(String),

    #[error("登录没完成：{0}")]
    Login(String),

    #[error("已取消")]
    Cancelled,
}
