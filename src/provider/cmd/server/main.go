package main

import (
	"encoding/base64"
	"log/slog"
	"net/http"
	"os"

	"github.com/quanttide/qtcloud-auth/internal/api"
	"github.com/quanttide/qtcloud-auth/internal/app"
	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/store"
)

func main() {
	// ── 存储（DB_DRIVER=postgres 走 DATABASE_URL；默认 SQLite，DB_SQLITE_DSN 控制路径） ──
	db, err := app.OpenDB()
	if err != nil {
		slog.Error("open db", "error", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("get db handle", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	st := store.New(db)

	// 令牌存储（共享，refresh_token 跨实例可用）
	tokenStore, err := store.NewTokenStore(db)
	if err != nil {
		slog.Error("init token store", "error", err)
		os.Exit(1)
	}

	// ── 功能开关（feature flag）：FEATURE_SMS / FEATURE_EMAIL 置 false 时强制回落 console，
	// 不发真实短信/邮件（预发布环境用，减少对真实通道与凭据的依赖）──
	featureSMS := getEnv("FEATURE_SMS", "true") != "false"
	featureEmail := getEnv("FEATURE_EMAIL", "true") != "false"
	slog.Info("feature flags", "FEATURE_SMS", featureSMS, "FEATURE_EMAIL", featureEmail)

	// ── SMS 发送器 ──
	smsDriver := getEnv("SMS_DRIVER", "console")
	if !featureSMS {
		smsDriver = "console"
	}
	var sender api.SMSSender
	switch smsDriver {
	case "console":
		sender = &api.ConsoleSender{}
	case "aliyun":
		as, err := api.NewAliyunSMSSender()
		if err != nil {
			slog.Error("init aliyun sms sender", "error", err)
			os.Exit(1)
		}
		sender = as
	default:
		slog.Error("unknown sms driver", "driver", smsDriver)
		os.Exit(1)
	}

	// ── 邮件发送器 ──
	// EMAIL_DRIVER=aliyun 时用阿里云邮件推送（DirectMail）；不配时 console 只打日志
	emailDriver := getEnv("EMAIL_DRIVER", "console")
	if !featureEmail {
		emailDriver = "console"
	}
	var emailSender api.EmailSender
	switch emailDriver {
	case "console":
		emailSender = &api.ConsoleEmailSender{}
	case "aliyun":
		es, err := api.NewAliyunEmailSender()
		if err != nil {
			slog.Error("init aliyun email sender", "error", err)
			os.Exit(1)
		}
		emailSender = es
	default:
		slog.Error("unknown email driver", "driver", emailDriver)
		os.Exit(1)
	}

	// ── 认证处理器（RS256：JWT_PRIVATE_KEY 为 base64(PEM) 单行——GitHub Actions env 不支持多行值） ──
	keyB64 := os.Getenv("JWT_PRIVATE_KEY")
	if keyB64 == "" {
		slog.Error("JWT_PRIVATE_KEY 未配置（base64(PEM) RSA 私钥）")
		os.Exit(1)
	}
	keyPEM, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		slog.Error("JWT_PRIVATE_KEY base64 解码失败", "error", err)
		os.Exit(1)
	}
	handler, err := api.NewAuthHandler(st, string(keyPEM), sender, tokenStore)
	if err != nil {
		slog.Error("init auth handler", "error", err)
		os.Exit(1)
	}
	handler.SetupOAuth()
	handler.SetIssuer(getEnv("OIDC_ISSUER", "https://api.quanttide.com/qtcloud-auth"))
	handler.SetEmailSender(emailSender)

	// ── 事件总线（不配 EVENTS_BUS 则不发事件）──
	// 总线是身份事实的出口：订阅方（如 qtclass）据此知道自己缓存的账号过期了。
	if bus := os.Getenv("EVENTS_BUS"); bus != "" {
		bridge, err := events.NewBridge(getEnv("EVENTS_REGION", "cn-hangzhou"), bus)
		if err != nil {
			slog.Error("init event bridge", "error", err)
			os.Exit(1)
		}
		handler.SetEmitter(events.New(bridge))
		slog.Info("event bus enabled", "bus", bus)
	} else {
		slog.Info("event bus disabled", "reason", "EVENTS_BUS 未配置")
	}

	// 种子管理员：仅在系统内还没有管理员时用于初始化（密码从环境变量读取，默认 123456）
	adminPass := getEnv("ADMIN_PASSWORD", "123456")
	if err := handler.EnsureAdmin(adminPass); err != nil {
		slog.Error("ensure admin", "error", err)
		os.Exit(1)
	}

	// 注册开关：REGISTRATION_DISABLED=true 关闭免验证注册旁门，建号统一走验证码首登
	// （docs/dev-guide/registration.md；生产建议开启）
	handler.SetRegistrationDisabled(getEnv("REGISTRATION_DISABLED", "") == "true" || getEnv("REGISTRATION_DISABLED", "") == "1")

	// ── 路由 ──
	mux := http.NewServeMux()
	// 存活检查：免鉴权，FC 与 k8s 探活打这个路径
	mux.HandleFunc("GET /healthz", api.Healthz)
	mux.HandleFunc("POST /oauth/token", handler.Token)
	// OIDC / OAuth 2.0 授权码登录：浏览器可达入口（不依赖 API 网关前缀之外的内部触发器）
	mux.HandleFunc("GET /oauth/authorize", handler.Authorize)
	mux.HandleFunc("POST /oauth/authorize", handler.Authorize)
	mux.HandleFunc("GET /.well-known/openid-configuration", handler.Discovery)
	mux.HandleFunc("GET /jwks", handler.JWKS)
	// 旧路径别名 /keys 保留，发现文档统一指向 /jwks
	mux.HandleFunc("GET /keys", handler.JWKS)
	mux.HandleFunc("POST /oauth/sms/send", handler.SendCode)
	mux.HandleFunc("POST /oauth/sms/register", handler.RegisterBySMS)
	mux.HandleFunc("POST /oauth/register", handler.Register)
	// 邮箱验证：只认登录态，收件地址取自账号自己的记录
	mux.HandleFunc("POST /oauth/email/send", handler.AuthMiddleware(http.HandlerFunc(handler.SendEmailCode)).ServeHTTP)
	mux.HandleFunc("POST /oauth/email/verify", handler.AuthMiddleware(http.HandlerFunc(handler.VerifyEmail)).ServeHTTP)
	// 换邮箱：发验证码到新邮箱 → 校验后切换；邮箱是登录凭证，只认登录态（LoginOnly）
	mux.HandleFunc("POST /oauth/email/change",
		handler.LoginOnlyMiddleware(http.HandlerFunc(handler.SendEmailChangeCode)).ServeHTTP)
	mux.HandleFunc("POST /oauth/email/change/verify",
		handler.LoginOnlyMiddleware(http.HandlerFunc(handler.VerifyEmailChange)).ServeHTTP)
	// 设备授权（RFC 8628）：命令行、连接器、CI 这类开不了浏览器的客户端
	handler.SetActivateURL(getEnv("DEVICE_ACTIVATE_URL", ""))
	mux.HandleFunc("POST /oauth/device_authorization", handler.DeviceAuthorize)
	mux.HandleFunc("POST /oauth/device/approve",
		handler.LoginOnlyMiddleware(http.HandlerFunc(handler.DeviceApprove)).ServeHTTP)
	mux.HandleFunc("GET /userinfo", handler.AuthMiddleware(http.HandlerFunc(handler.UserInfo)).ServeHTTP)
	mux.HandleFunc("POST /oauth/password/change", handler.AuthMiddleware(http.HandlerFunc(handler.ChangePassword)).ServeHTTP)
	// 绑定手机号：存量账号补验手机的唯一通路，验证码是人机门；换绑登录凭证属敏感操作，只认登录态
	mux.HandleFunc("POST /oauth/phone/bind",
		handler.LoginOnlyMiddleware(http.HandlerFunc(handler.BindPhone)).ServeHTTP)
	mux.HandleFunc("POST /userinfo", handler.AuthMiddleware(http.HandlerFunc(handler.UpdateUserInfo)).ServeHTTP)
	// 长期访问令牌（PAT）：浏览器之外的客户端（连接器、Agent、CI）用它替代登录态 JWT。
	// 铸新令牌只认登录态：PAT 能铸 PAT，等于泄露一次就自动续命（上限 10 年）。
	mux.HandleFunc("POST /tokens", handler.LoginOnlyMiddleware(http.HandlerFunc(handler.CreateToken)).ServeHTTP)
	mux.HandleFunc("GET /tokens", handler.AuthMiddleware(http.HandlerFunc(handler.ListTokens)).ServeHTTP)
	mux.HandleFunc("DELETE /tokens/{id}", handler.AuthMiddleware(http.HandlerFunc(handler.RevokeToken)).ServeHTTP)
	// 运维端点（fail-closed：管理员 JWT 角色鉴权，兼容共享 ADMIN_TOKEN；两者都不通过一律 403）
	api.NewAdminHandler(st, handler, getEnv("ADMIN_TOKEN", "")).Register(mux)

	// ── 启动 ──
	addr := getEnv("LISTEN_ADDR", ":8080")
	slog.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, api.WithCORS(mux)); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
