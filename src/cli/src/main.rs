//! 量潮身份云命令行：设备码登录、查身份、退出，以及管理员的服务账号管理。

use std::io::{self, Write};

use clap::{Parser, Subcommand};
use qtcloud_auth_cli::client::{Client, CreateClientRequest, ServiceClient};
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
    about = "量潮身份云命令行：设备码登录、查身份、退出、服务账号管理",
    version
)]
struct Cli {
    /// 身份云地址，默认走网关
    #[arg(long, global = true, env = "QTCLOUD_AUTH_BASE_URL", default_value = DEFAULT_BASE)]
    base: String,

    /// JSON 输出（服务账号管理命令）
    #[arg(long, global = true)]
    json: bool,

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
    /// 管理 OAuth 客户端 / 服务账号（需管理员令牌）
    Clients {
        #[command(subcommand)]
        action: ClientsAction,
    },
}

#[derive(Subcommand)]
enum ClientsAction {
    /// 列出服务账号（不显示 secret）
    List,
    /// 查询单个服务账号
    Get {
        /// client_id
        client_id: String,
    },
    /// 登记服务账号（client_credentials）
    Create {
        /// 名称
        #[arg(long)]
        name: String,
        /// 授权类型，逗号分隔（默认 client_credentials）
        #[arg(long, default_value = "client_credentials")]
        grant_types: String,
        /// 授权范围，逗号分隔（如 pay:provider）
        #[arg(long)]
        scopes: String,
        /// 目标服务 audience，逗号分隔（如 qtcloud-pay）
        #[arg(long)]
        audiences: String,
        /// 登记为公共客户端（公共客户端不能使用 client_credentials）
        #[arg(long)]
        public: bool,
    },
    /// 停用服务账号
    Disable {
        /// client_id
        client_id: String,
        /// 跳过确认
        #[arg(short, long)]
        yes: bool,
    },
    /// 启用服务账号
    Enable {
        /// client_id
        client_id: String,
    },
    /// 轮换服务账号 secret（旧 secret 立即失效）
    RotateSecret {
        /// client_id
        client_id: String,
        /// 跳过确认
        #[arg(short, long)]
        yes: bool,
    },
}

fn main() {
    let cli = Cli::parse();
    if let Err(error) = run(&cli.base, cli.command, cli.json) {
        eprintln!("{error}");
        std::process::exit(1);
    }
}

fn run(base: &str, command: Command, json: bool) -> Result<(), Error> {
    let client = Client::new(base);
    match command {
        Command::Login { name } => login(&client, name),
        Command::Whoami => whoami(&client),
        Command::Logout => logout(&client),
        Command::Clients { action } => clients(&client, action, json),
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

fn clients(client: &Client, action: ClientsAction, json: bool) -> Result<(), Error> {
    let entry = local_entry(client)?;
    match action {
        ClientsAction::List => {
            let clients = client.list_clients(&entry.token)?;
            if json {
                println!("{}", serde_json::to_string_pretty(&clients).unwrap());
            } else if clients.is_empty() {
                println!("暂无服务账号");
            } else {
                for c in &clients {
                    print_client(c);
                }
            }
        }
        ClientsAction::Get { client_id } => {
            let clients = client.list_clients(&entry.token)?;
            let client = clients
                .iter()
                .find(|c| c.client_id == client_id)
                .ok_or_else(|| Error::Http(format!("客户端不存在：{client_id}")))?;
            if json {
                println!("{}", serde_json::to_string_pretty(client).unwrap());
            } else {
                print_client(client);
            }
        }
        ClientsAction::Create {
            name,
            grant_types,
            scopes,
            audiences,
            public,
        } => {
            let req = CreateClientRequest {
                name: name.trim().to_string(),
                grant_types: split_csv(&grant_types),
                scopes: split_csv(&scopes),
                audiences: split_csv(&audiences),
                public,
                redirect_uris: Vec::new(),
            };
            if req.name.is_empty() {
                return Err(Error::Login("名称不能为空".to_string()));
            }
            if req.scopes.is_empty() {
                return Err(Error::Login("--scopes 不能为空".to_string()));
            }
            if req.grant_types.iter().any(|g| g == "client_credentials")
                && req.audiences.is_empty()
            {
                return Err(Error::Login(
                    "client_credentials 客户端必须提供 --audiences".to_string(),
                ));
            }
            let created = client.create_client(&entry.token, &req)?;
            if json {
                println!("{}", serde_json::to_string_pretty(&created).unwrap());
            } else {
                println!("✔ 服务账号已创建");
                print_client(&created.client);
                if !created.client_secret.is_empty() {
                    println!("client_secret\t{}", created.client_secret);
                    println!("注意\tclient_secret 只显示这一次，请立即保存");
                }
            }
        }
        ClientsAction::Disable { client_id, yes } => {
            confirm(&format!("停用服务账号 {client_id}？停用后不能换取新 token。"), yes)?;
            client.set_client_disabled(&entry.token, &client_id, true)?;
            println!("✔ 已停用 {client_id}");
        }
        ClientsAction::Enable { client_id } => {
            client.set_client_disabled(&entry.token, &client_id, false)?;
            println!("✔ 已启用 {client_id}");
        }
        ClientsAction::RotateSecret { client_id, yes } => {
            confirm(
                &format!("轮换服务账号 {client_id} 的 secret？旧 secret 将立即失效。"),
                yes,
            )?;
            let rotated = client.rotate_client_secret(&entry.token, &client_id)?;
            if json {
                println!("{}", serde_json::to_string_pretty(&rotated).unwrap());
            } else {
                println!("✔ secret 已轮换");
                println!("client_id\t{}", rotated.client_id);
                println!("client_secret\t{}", rotated.client_secret);
                println!("注意\t新 secret 只显示这一次，请立即更新消费方配置");
            }
        }
    }
    Ok(())
}

fn print_client(c: &ServiceClient) {
    println!("client_id\t{}", c.client_id);
    println!("名称\t{}", c.name);
    println!(
        "类型\t{}",
        if c.public { "公共客户端" } else { "机密客户端" }
    );
    println!(
        "状态\t{}",
        if c.disabled { "已停用" } else { "启用" }
    );
    println!("授权类型\t{}", c.grant_types.join(", "));
    println!("scopes\t{}", c.scopes.join(", "));
    println!("audiences\t{}", c.audiences.join(", "));
    if !c.created_at.is_empty() {
        println!("创建时间\t{}", c.created_at);
    }
    println!();
}

fn split_csv(raw: &str) -> Vec<String> {
    raw.split(',')
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(str::to_string)
        .collect()
}

fn confirm(prompt: &str, yes: bool) -> Result<(), Error> {
    if yes {
        return Ok(());
    }
    print!("{prompt} [y/N] ");
    let _ = io::stdout().flush();
    let mut line = String::new();
    io::stdin()
        .read_line(&mut line)
        .map_err(|error| Error::Http(error.to_string()))?;
    if matches!(line.trim(), "y" | "Y" | "yes" | "YES") {
        Ok(())
    } else {
        Err(Error::Cancelled)
    }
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
