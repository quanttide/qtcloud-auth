//! 量潮身份云命令行：设备码登录、查身份、退出。

use clap::{Parser, Subcommand};
use qtcloud_auth_cli::client::Client;
use qtcloud_auth_cli::credential::{Credentials, Entry};
use qtcloud_auth_cli::Error;

/// 默认身份云地址：走 API 网关的身份云前缀。
const DEFAULT_BASE: &str = "https://api.quanttide.com/qtcloud-auth";

/// 设备授权的客户端标识。
const CLIENT_ID: &str = "qtcloud-auth-cli";

/// 令牌申请的范围：命令行只需要认人和读写自己的记录。
const SCOPE: &str = "openid records:write";

#[derive(Parser)]
#[command(
    name = "qtcloud-auth",
    about = "量潮身份云命令行：设备码登录、查身份、退出",
    version
)]
struct Cli {
    /// 身份云地址，默认走网关
    #[arg(long, global = true, env = "QTCLOUD_AUTH_BASE_URL", default_value = DEFAULT_BASE)]
    base: String,

    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// 用设备码登录，把长期令牌存到本地
    Login {
        /// 令牌名，用来在身份云上认出这台机器
        #[arg(long)]
        name: Option<String>,
    },
    /// 打印当前登录的账号
    Whoami,
    /// 撤销本地令牌并退出
    Logout,
}

fn main() {
    let cli = Cli::parse();
    if let Err(error) = run(&cli.base, cli.command) {
        eprintln!("{error}");
        std::process::exit(1);
    }
}

fn run(base: &str, command: Command) -> Result<(), Error> {
    let client = Client::new(base);
    match command {
        Command::Login { name } => login(&client, name),
        Command::Whoami => whoami(&client),
        Command::Logout => logout(&client),
    }
}

/// 登录：领码 → 打印短码与网址 → 轮询 → 换长期令牌 → 落盘。
fn login(client: &Client, name: Option<String>) -> Result<(), Error> {
    let authorization = client.device_authorization(CLIENT_ID, SCOPE)?;
    println!("在浏览器打开：{}", authorization.verification_uri);
    println!("输入短码：{}", authorization.user_code);
    println!();
    println!(
        "短码 {} 分钟内有效；确认后这里会自动继续。",
        authorization.expires_in / 60
    );

    let access_token = client.wait_for_token(&authorization)?;

    let name = name.unwrap_or_else(|| format!("qtcloud-auth cli @ {}", hostname()));
    let token = client.create_personal_token(&access_token, &name)?;

    let mut credentials = Credentials::load()?;
    credentials.set(
        client.base(),
        Entry {
            token: token.clone(),
            name,
            created_at: now(),
        },
    );
    credentials.save()?;

    println!(
        "已登录，令牌存在 {}",
        qtcloud_auth_cli::credential::path().display()
    );
    println!("令牌前缀：{}", qtcloud_auth_cli::token_prefix(&token));
    Ok(())
}

/// 查身份：拿本地令牌问身份云这是谁。
fn whoami(client: &Client) -> Result<(), Error> {
    let entry = local_entry(client)?;
    let user = client.userinfo(&entry.token)?;
    let display = if !user.nickname.is_empty() {
        user.nickname.clone()
    } else if !user.username.is_empty() {
        user.username.clone()
    } else {
        user.subject.clone()
    };
    println!("{display}");
    if !user.username.is_empty() {
        println!("用户名：{}", user.username);
    }
    if !user.email.is_empty() {
        match user.email_verified {
            Some(true) => println!("邮箱：{}（已验证）", user.email),
            Some(false) => println!("邮箱：{}（未验证）", user.email),
            None => println!("邮箱：{}", user.email),
        }
    }
    if let Some(is_active) = user.is_active {
        println!("状态：{}", if is_active { "启用" } else { "已停用" });
    }
    println!("地址：{}", client.base());
    Ok(())
}

/// 退出：先在身份云上撤销，再删本地那条；撤销失败也删本地，不留死令牌。
fn logout(client: &Client) -> Result<(), Error> {
    let mut credentials = Credentials::load()?;
    let Some(entry) = credentials.get(client.base()).cloned() else {
        println!("这台机器上没有 {} 的登录记录", client.base());
        return Ok(());
    };

    let prefix = qtcloud_auth_cli::token_prefix(&entry.token);
    match client.list_tokens(&entry.token) {
        Ok(tokens) => {
            for token in tokens
                .iter()
                .filter(|token| token.prefix == prefix && token.revoked_at.is_none())
            {
                client.revoke_token(&entry.token, &token.id)?;
            }
        }
        Err(error) => eprintln!("撤销令牌时没问到身份云：{error}；本地记录照删"),
    }

    credentials.remove(client.base());
    credentials.save()?;
    println!("已退出，本地记录已删");
    Ok(())
}

fn local_entry(client: &Client) -> Result<Entry, Error> {
    Credentials::load()?
        .get(client.base())
        .cloned()
        .ok_or(Error::NotLoggedIn)
}

fn now() -> String {
    // 只用秒级时间戳，避免为格式化引入依赖；本地记的是什么时候写的。
    let seconds = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map(|duration| duration.as_secs())
        .unwrap_or(0);
    seconds.to_string()
}

fn hostname() -> String {
    std::env::var("HOSTNAME")
        .or_else(|_| std::env::var("COMPUTERNAME"))
        .unwrap_or_else(|_| "unknown".to_string())
}
