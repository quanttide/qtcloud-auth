//! 凭据文件：一处放这台机器上所有的令牌，按身份云地址分节。
//!
//! 存的是长期令牌（PAT），不存密码、不存登录态 JWT——JWT 有期限，PAT 可以撤销。

use std::collections::BTreeMap;
use std::path::PathBuf;

use serde::{Deserialize, Serialize};

use crate::Error;

/// 一条凭据。
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Entry {
    /// 令牌明文（`qtpat_` 前缀）。
    pub token: String,
    /// 令牌名，与身份云上的记录对得上。
    #[serde(default)]
    pub name: String,
    /// 写入时间（RFC 3339）。
    #[serde(default)]
    pub created_at: String,
}

/// 全部凭据：身份云地址 → 令牌。
#[derive(Debug, Default, Serialize, Deserialize)]
pub struct Credentials {
    #[serde(flatten)]
    pub entries: BTreeMap<String, Entry>,
}

/// 凭据文件路径：`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`。
pub fn path() -> PathBuf {
    if let Ok(custom) = std::env::var("QTCLOUD_CREDENTIALS") {
        if !custom.is_empty() {
            return PathBuf::from(custom);
        }
    }
    let home = std::env::var("HOME").unwrap_or_else(|_| ".".to_string());
    PathBuf::from(home).join(".config/quanttide/credentials.json")
}

impl Credentials {
    /// 读凭据文件；不存在视为空。
    pub fn load() -> Result<Self, Error> {
        Self::load_from(&path())
    }

    /// 从指定路径读。
    pub fn load_from(file: &std::path::Path) -> Result<Self, Error> {
        match std::fs::read_to_string(file) {
            Ok(text) => serde_json::from_str(&text)
                .map_err(|error| Error::Credential(format!("{}：{error}", file.display()))),
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => Ok(Self::default()),
            Err(error) => Err(Error::Credential(format!("{}：{error}", file.display()))),
        }
    }

    /// 写回凭据文件，目录不存在则建，权限只给本人。
    pub fn save(&self) -> Result<(), Error> {
        self.save_to(&path())
    }

    /// 写到指定路径。
    pub fn save_to(&self, file: &std::path::Path) -> Result<(), Error> {
        if let Some(parent) = file.parent() {
            std::fs::create_dir_all(parent)
                .map_err(|error| Error::Credential(format!("{}：{error}", parent.display())))?;
        }
        let text = serde_json::to_string_pretty(self)
            .map_err(|error| Error::Credential(error.to_string()))?;
        std::fs::write(file, text)
            .map_err(|error| Error::Credential(format!("{}：{error}", file.display())))?;
        restrict(file)?;
        Ok(())
    }

    /// 取某个身份云的凭据。
    pub fn get(&self, issuer: &str) -> Option<&Entry> {
        self.entries.get(issuer)
    }

    /// 写入或覆盖某个身份云的凭据。
    pub fn set(&mut self, issuer: &str, entry: Entry) {
        self.entries.insert(issuer.to_string(), entry);
    }

    /// 删掉某个身份云的凭据，返回删掉的那条。
    pub fn remove(&mut self, issuer: &str) -> Option<Entry> {
        self.entries.remove(issuer)
    }
}

#[cfg(unix)]
fn restrict(file: &std::path::Path) -> Result<(), Error> {
    use std::os::unix::fs::PermissionsExt;
    let permissions = std::fs::Permissions::from_mode(0o600);
    std::fs::set_permissions(file, permissions)
        .map_err(|error| Error::Credential(error.to_string()))
}

#[cfg(not(unix))]
fn restrict(_file: &std::path::Path) -> Result<(), Error> {
    Ok(())
}
