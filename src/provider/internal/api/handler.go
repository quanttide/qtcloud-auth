package api

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/go-oauth2/oauth2/v4"
	"github.com/go-oauth2/oauth2/v4/server"
	"github.com/golang-jwt/jwt/v5"
	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/model"
	"gorm.io/gorm"
)

// Storer 持久化抽象.
type Storer interface {
	List(collection string) ([]byte, error)
	Create(collection string, data []byte) (string, error)
	Get(collection string, id string) ([]byte, error)
	Update(collection string, id string, data []byte) error
	Delete(collection string, id string) error
}

// AuthHandler OAuth 2.0 认证处理器.
// 验证码、令牌等数据统一走共享存储（FC 多实例可用），不保留实例本地状态。
type AuthHandler struct {
	store                Storer
	key                  *rsa.PrivateKey // JWT RS256 签名私钥（签发）；验签用其公钥
	keyPEM               []byte          // 原始 PEM（go-oauth2 签发用）
	smsSender            SMSSender
	emailSender          EmailSender
	oauthTokenStore      oauth2.TokenStore // 可选：缺省用内存 TokenStore（单实例）
	oauthMgr             oauth2.Manager
	oauthSrv             *server.Server
	emitter              *events.Emitter // 事件总线发布器；未接总线时为 nil（Emit 空操作）
	activateURL          string          // 设备授权确认页地址；为空则设备授权不可用
	registrationDisabled bool            // 免验证注册旁门开关：true 时 /oauth/register 返回 403（建号统一走验证码首登）
	issuer               string          // OIDC issuer（发现文档与 id_token 的 iss），经 OIDC_ISSUER 注入
	kid                  string          // JWKS / id_token 的 key id（公钥 JWK 指纹，稳定可复算）
	cookieSecureOverride *bool           // nil=按请求/issuer 自动判断；显式设置用于特殊部署与测试
}

// SetEmitter 接入事件总线。必须在开始服务前调用；不调用则不发事件。
func (h *AuthHandler) SetEmitter(em *events.Emitter) {
	h.emitter = em
}

// SetRegistrationDisabled 设置免验证注册旁门开关。必须在开始服务前调用。
func (h *AuthHandler) SetRegistrationDisabled(disabled bool) {
	h.registrationDisabled = disabled
}

// SetIssuer 设置 OIDC issuer（不带结尾斜杠）。用于发现文档、id_token 的 iss 与端点 URL。
func (h *AuthHandler) SetIssuer(issuer string) {
	h.issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
}

// SetCookieSecure 显式控制浏览器会话 Cookie 的 Secure 属性；不调用则按请求与 issuer 自动判断。
func (h *AuthHandler) SetCookieSecure(secure bool) {
	h.cookieSecureOverride = &secure
}

// emit 发布一条身份事实。nil 安全：没接总线、subject 为空都是空操作。
// 生命周期用 Background 而不是请求 context：请求返回不代表事件可以不发，
// 而超时由发布器的连接/读取超时封顶。
func (h *AuthHandler) emit(eventType, subject string) {
	if h == nil {
		return
	}
	h.emitter.Emit(context.Background(), eventType, subject)
}

// NewAuthHandler 创建认证处理器。
// key PEM 为 RSA 私钥（RS256 签发与验签）；tokenStore 可选（共享存储，缺省内存）。
func NewAuthHandler(st Storer, keyPEM string, sender SMSSender, tokenStore ...oauth2.TokenStore) (*AuthHandler, error) {
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		return nil, fmt.Errorf("auth: invalid JWT private key PEM")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("auth: parse JWT private key: %w", err)
		}
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("auth: JWT key must be RSA")
	}
	h := &AuthHandler{
		store:       st,
		key:         rsaKey,
		keyPEM:      []byte(keyPEM),
		smsSender:   sender,
		emailSender: &ConsoleEmailSender{},
		issuer:      strings.TrimRight(os.Getenv("OIDC_ISSUER"), "/"),
		kid:         rsaKeyID(&rsaKey.PublicKey),
	}
	if len(tokenStore) > 0 {
		h.oauthTokenStore = tokenStore[0]
	}
	return h, nil
}

// ── 用户查找 ──

func (h *AuthHandler) findUserByUsername(username string) (*model.User, error) {
	data, err := h.store.List("auth/users")
	if err != nil {
		return nil, err
	}
	var users []model.User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.Username == username {
			return &u, nil
		}
	}
	return nil, nil
}

func (h *AuthHandler) findUserByPhone(phone string) (*model.User, error) {
	data, err := h.store.List("auth/users")
	if err != nil {
		return nil, err
	}
	var users []model.User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.Phone == phone {
			return &u, nil
		}
	}
	return nil, nil
}

// findUserByLoginIn 按 用户名/邮箱/手机号 任一方式查找（密码登录统一入口）。
func findUserByLoginIn(st Storer, login string) (*model.User, error) {
	data, err := st.List("auth/users")
	if err != nil {
		return nil, err
	}
	var users []model.User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.Username == login || u.Email == login || u.Phone == login {
			return &u, nil
		}
	}
	return nil, nil
}

func (h *AuthHandler) findUserByLogin(login string) (*model.User, error) {
	return findUserByLoginIn(h.store, login)
}

// findUserByID 按用户 ID 查询。
func (h *AuthHandler) findUserByID(id string) (*model.User, error) {
	data, err := h.store.Get("auth/users", id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var u model.User
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// touchUser 记下最后修改时间。改写用户的地方都要调。
func touchUser(u *model.User) {
	u.UpdatedAt = time.Now().Format(time.RFC3339)
}

// newUser 建号时的公共默认值：可用、创建与修改时间同源。
func newUser() (model.User, time.Time) {
	now := time.Now()
	return model.User{
		IsActive:  true,
		CreatedAt: now.Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),
	}, now
}

// loadActiveUser 取用户并校验是否启用。nil 表示用户不存在或已停用，调用方一律当作不可用。
func (h *AuthHandler) loadActiveUser(id string) (*model.User, error) {
	u, err := h.findUserByID(id)
	if err != nil {
		return nil, err
	}
	if u == nil || !u.IsActive {
		return nil, nil
	}
	return u, nil
}

// ── JWT 令牌验证（供中间件和 UserInfo 使用） ──

// parseToken 解析并验证 Bearer JWT（RS256，公钥验签）。
func (h *AuthHandler) parseToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return &h.key.PublicKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}

// ── 管理员种子 ──

func (h *AuthHandler) EnsureAdmin(password string) error {
	// 先确保 admin 角色存在（运维端点鉴权依赖其 admin 权限）
	if err := h.ensureAdminRole(); err != nil {
		return err
	}

	// 种子账号只用于初始化：系统里已有任何 admin 角色账号时不再创建或补挂 admin，
	// 避免删掉初始化账号后冷启动又把它重建出来。
	data, err := h.store.List("auth/users")
	if err != nil {
		return err
	}
	var users []model.User
	if err := json.Unmarshal(data, &users); err != nil {
		return err
	}
	for _, u := range users {
		if u.RoleID == AdminRoleID {
			slog.Info("admin account exists, skipping seed", "username", u.Username)
			return nil
		}
	}

	for i := range users {
		if users[i].Username == "admin" {
			// 旧种子用户无角色，补挂 admin 角色
			if users[i].RoleID == "" {
				users[i].RoleID = AdminRoleID
				if data, mErr := json.Marshal(&users[i]); mErr == nil {
					if uErr := h.store.Update("auth/users", users[i].ID, data); uErr != nil {
						return uErr
					}
				}
			}
			slog.Info("admin user already exists, skipping seed")
			return nil
		}
	}

	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	user, _ := newUser()
	user.Username = "admin"
	user.PasswordHash = hash
	user.RoleID = AdminRoleID
	data, _ = json.Marshal(user)
	id, err := h.store.Create("auth/users", data)
	if err != nil {
		return err
	}
	user.ID = id
	data, _ = json.Marshal(user)
	if err := h.store.Update("auth/users", id, data); err != nil {
		return err
	}
	slog.Info("admin user created")
	return nil
}

// ensureAdminRole 确保 admin 角色存在（幂等）。
func (h *AuthHandler) ensureAdminRole() error {
	if _, err := h.store.Get("auth/roles", AdminRoleID); err == nil {
		return nil // 已存在（保留人工调整过的权限）
	}
	role := model.Role{
		ID:          AdminRoleID,
		Name:        "admin",
		Permissions: []string{AdminPermission},
	}
	data, err := json.Marshal(role)
	if err != nil {
		return err
	}
	_, err = h.store.Create("auth/roles", data)
	return err
}
