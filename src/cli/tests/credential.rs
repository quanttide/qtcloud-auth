//! 凭据文件：按身份云地址分节，覆盖写，删掉即退出。

use qtcloud_auth_cli::credential::{Credentials, Entry};
use qtcloud_auth_cli::token_prefix;

fn entry(token: &str) -> Entry {
    Entry {
        token: token.to_string(),
        name: "测试机".to_string(),
        created_at: "0".to_string(),
    }
}

#[test]
fn saves_and_reads_back_by_issuer() {
    let dir = std::env::temp_dir().join(format!("qtcloud-auth-test-{}", std::process::id()));
    let file = dir.join("credentials.json");

    let mut credentials = Credentials::load_from(&file).unwrap();
    assert!(credentials.get("https://a.example").is_none());

    credentials.set("https://a.example", entry("qtpat_aaa"));
    credentials.set("https://b.example", entry("qtpat_bbb"));
    credentials.save_to(&file).unwrap();

    let read = Credentials::load_from(&file).unwrap();
    assert_eq!(read.get("https://a.example").unwrap().token, "qtpat_aaa");
    assert_eq!(read.get("https://b.example").unwrap().token, "qtpat_bbb");

    let _ = std::fs::remove_dir_all(&dir);
}

#[test]
fn remove_drops_only_that_issuer() {
    let dir = std::env::temp_dir().join(format!("qtcloud-auth-test2-{}", std::process::id()));
    let file = dir.join("credentials.json");

    let mut credentials = Credentials::default();
    credentials.set("https://a.example", entry("qtpat_aaa"));
    credentials.set("https://b.example", entry("qtpat_bbb"));
    credentials.save_to(&file).unwrap();

    let removed = credentials.remove("https://a.example");
    assert_eq!(removed.unwrap().token, "qtpat_aaa");
    assert!(credentials.get("https://a.example").is_none());
    assert!(credentials.get("https://b.example").is_some());

    let _ = std::fs::remove_dir_all(&dir);
}

#[test]
fn missing_file_is_empty_not_error() {
    let file = std::env::temp_dir().join("qtcloud-auth-不存在/credentials.json");
    let credentials = Credentials::load_from(&file).unwrap();
    assert!(credentials.entries.is_empty());
}

#[test]
fn token_prefix_matches_server_prefix() {
    // 身份云 /tokens 返回的 prefix 形如 qtpat_ZIKUFOqA：取同样长度才对得上，撤销时才找得到那条。
    let token = "qtpat_ZIKUFOqAxyz123";
    assert_eq!(token_prefix(token), "qtpat_ZIKUFOqA");
    assert_eq!(token_prefix("short"), "short");
}
