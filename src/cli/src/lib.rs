//! 量潮身份云命令行：用设备码登录（RFC 8628），本地只留长期令牌。

pub mod client;
pub mod credential;

use thiserror::Error;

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
}
