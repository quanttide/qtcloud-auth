package api

// 运维管理端点（admin）：删除用户、设置用户角色。
// fail-closed：两条鉴权路径都不通过一律 403。
//
// 鉴权路径：
//  1. Bearer JWT → 用户角色含 "admin" 权限（推荐：每个管理员独立账号，可单独撤销）
//  2. X-Admin-Token 共享口令（兼容旧部署，仅当 ADMIN_TOKEN 已配置时生效）

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

// AdminRoleID 内置管理员角色；AdminPermission 为运维端点所需权限。
const (
	AdminRoleID     = "admin"
	AdminPermission = "admin"
)

// AdminHandler 运维管理 API。
type AdminHandler struct {
	store      Storer
	auth       *AuthHandler // JWT 验签与用户查找（角色鉴权路径）
	adminToken string       // 兼容路径：共享口令，空则禁用
}

func NewAdminHandler(st Storer, auth *AuthHandler, adminToken string) *AdminHandler {
	return &AdminHandler{store: st, auth: auth, adminToken: adminToken}
}

// Register 注册路由。
func (h *AdminHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/users", h.handleListUsers)
	mux.HandleFunc("DELETE /admin/users/{login}", h.handleDeleteUser)
	mux.HandleFunc("PUT /admin/users/{login}/role", h.handleSetRole)
	mux.HandleFunc("PUT /admin/users/{login}/username", h.handleSetUsername)
	mux.HandleFunc("PUT /admin/users/{login}/email", h.handleSetEmail)
	h.registerClientRoutes(mux)
}

// authorize 鉴权并返回操作者标识（管理员用户名或 "admin-token"）。
// 已写响应表示失败（403），调用方直接 return。
func (h *AdminHandler) authorize(w http.ResponseWriter, r *http.Request) (string, bool) {
	// 路径 1：管理员账号 JWT 或长期访问令牌（PAT）
	if tokenStr := extractBearerToken(r); tokenStr != "" && h.auth != nil {
		sub := ""
		if claims, err := h.auth.parseToken(tokenStr); err == nil {
			sub, _ = claims["sub"].(string)
		} else if userID, status := h.auth.verifyPersonalToken(tokenStr); status == tokenOK {
			sub = userID
		}
		if sub != "" {
			if user, err := h.auth.findUserByID(sub); err == nil && user != nil && user.IsActive && h.hasAdminPermission(user) {
				return user.Username, true
			}
		}
	}
	// 路径 2：共享 ADMIN_TOKEN（兼容旧部署）
	if h.adminToken != "" && r.Header.Get("X-Admin-Token") == h.adminToken {
		return "admin-token", true
	}
	http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
	return "", false
}

// roleHasAdminPermission 判断角色是否含 "admin" 权限。
func (h *AdminHandler) roleHasAdminPermission(roleID string) (bool, error) {
	if roleID == "" {
		return false, nil
	}
	data, err := h.store.Get("auth/roles", roleID)
	if err != nil {
		return false, err
	}
	var role model.Role
	if err := json.Unmarshal(data, &role); err != nil {
		return false, err
	}
	for _, p := range role.Permissions {
		if p == AdminPermission {
			return true, nil
		}
	}
	return false, nil
}

// hasAdminPermission 判断用户角色是否含 "admin" 权限。
func (h *AdminHandler) hasAdminPermission(user *model.User) bool {
	ok, err := h.roleHasAdminPermission(user.RoleID)
	return err == nil && ok
}

// countOtherActiveAdmins 统计除 excludeID 外的有效管理员数量（启用且角色含 admin 权限）。
func (h *AdminHandler) countOtherActiveAdmins(excludeID string) (int, error) {
	data, err := h.store.List("auth/users")
	if err != nil {
		return 0, err
	}
	var users []model.User
	if err := json.Unmarshal(data, &users); err != nil {
		return 0, err
	}
	count := 0
	for i := range users {
		u := &users[i]
		if u.ID == excludeID || !u.IsActive {
			continue
		}
		if h.hasAdminPermission(u) {
			count++
		}
	}
	return count, nil
}

// AdminUser 列表视图：剔除口令散列，只留账号与归属信息。
type AdminUser struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Phone         string `json:"phone"`
	PhoneVerified bool   `json:"phone_verified"`
	Nickname      string `json:"nickname"`
	RoleID        string `json:"role_id"`
	IsActive      bool   `json:"is_active"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// handleListUsers GET /admin/users 列出全部账号（按创建时间排序，不含口令散列）。
func (h *AdminHandler) handleListUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorize(w, r); !ok {
		return
	}
	data, err := h.store.List("auth/users")
	if err != nil {
		slog.Error("admin list users", "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	var users []model.User
	if err := json.Unmarshal(data, &users); err != nil {
		slog.Error("admin list users: unmarshal", "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	views := make([]AdminUser, 0, len(users))
	for _, u := range users {
		views = append(views, AdminUser{
			ID:            u.ID,
			Username:      u.Username,
			Email:         u.Email,
			EmailVerified: u.EmailVerified,
			Phone:         u.Phone,
			PhoneVerified: u.PhoneVerified,
			Nickname:      u.Nickname,
			RoleID:        u.RoleID,
			IsActive:      u.IsActive,
			CreatedAt:     u.CreatedAt,
			UpdatedAt:     u.UpdatedAt,
		})
	}
	WriteJSON(w, views, http.StatusOK)
}

// handleDeleteUser 按 用户名/邮箱/手机号 删除用户。
func (h *AdminHandler) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.authorize(w, r)
	if !ok {
		return
	}
	login := r.PathValue("login")

	user, err := findUserByLoginIn(h.store, login)
	if err != nil {
		slog.Error("admin delete: find user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}
	// 防自删：无论用用户名、邮箱还是手机号定位，只要目标是当前管理员就拒绝
	if user.Username == actor {
		http.Error(w, `{"error":"cannot delete self"}`, http.StatusForbidden)
		return
	}
	// 防删除最后一个有效管理员
	if h.hasAdminPermission(user) {
		others, err := h.countOtherActiveAdmins(user.ID)
		if err != nil {
			slog.Error("admin delete: count admins", "login", login, "error", err)
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
		if others == 0 {
			http.Error(w, `{"error":"cannot delete last admin"}`, http.StatusConflict)
			return
		}
	}
	if err := h.store.Delete("auth/users", user.ID); err != nil {
		slog.Error("admin delete: delete user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	slog.Info("admin deleted user", "actor", actor, "login", login, "id", user.ID)
	h.auth.emit(events.Deleted, user.ID)
	w.WriteHeader(http.StatusNoContent)
}

// handleSetRole PUT /admin/users/{login}/role 设置用户角色（body: {"role":"admin"}；role 为空表示撤销）。
func (h *AdminHandler) handleSetRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.authorize(w, r)
	if !ok {
		return
	}
	login := r.PathValue("login")

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	user, err := findUserByLoginIn(h.store, login)
	if err != nil {
		slog.Error("admin set role: find user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}
	// 防自锁：不允许改自己的角色（用解析后的用户名比较，邮箱/手机号定位绕不过去）
	if user.Username == actor {
		http.Error(w, `{"error":"cannot modify own role"}`, http.StatusForbidden)
		return
	}
	newIsAdmin := false
	if req.Role != "" {
		roleData, err := h.store.Get("auth/roles", req.Role)
		if err != nil {
			http.Error(w, `{"error":"role not found"}`, http.StatusBadRequest)
			return
		}
		var role model.Role
		if err := json.Unmarshal(roleData, &role); err != nil {

			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
		for _, p := range role.Permissions {
			if p == AdminPermission {
				newIsAdmin = true
				break
			}
		}
	}
	// 防撤销/移除最后一个有效管理员
	if h.hasAdminPermission(user) && !newIsAdmin {
		others, err := h.countOtherActiveAdmins(user.ID)
		if err != nil {
			slog.Error("admin set role: count admins", "login", login, "error", err)
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
		if others == 0 {
			http.Error(w, `{"error":"cannot remove last admin"}`, http.StatusConflict)
			return
		}
	}

	user.RoleID = req.Role
	touchUser(user)
	data, mErr := json.Marshal(user)
	if mErr != nil {
		slog.Error("admin set role: marshal user", "login", login, "error", mErr)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if err := h.store.Update("auth/users", user.ID, data); err != nil {
		slog.Error("admin set role: update user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	slog.Info("admin set role", "actor", actor, "login", login, "role", req.Role)
	h.auth.emit(events.Updated, user.ID)
	w.WriteHeader(http.StatusNoContent)
}

// handleSetUsername PUT /admin/users/{login}/username 改用户名（body: {"username":"alice"}）。
// 用户名/邮箱/手机号任一被其他账号占用即 409；用户 ID 不变（JWT 的 sub 与业务引用都不受影响）。
func (h *AdminHandler) handleSetUsername(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.authorize(w, r)
	if !ok {
		return
	}
	login := r.PathValue("login")

	var req struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	// 与注册同一条约束：用户名 3-64 个字符
	if len(req.Username) < 3 || len(req.Username) > 64 {
		http.Error(w, `{"error":"username must be 3-64 characters"}`, http.StatusBadRequest)
		return
	}

	user, err := findUserByLoginIn(h.store, login)
	if err != nil {
		slog.Error("admin set username: find user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}

	// 唯一性：新用户名不得与任何账号的用户名/邮箱/手机号冲突
	other, err := findUserByLoginIn(h.store, req.Username)
	if err != nil {
		slog.Error("admin set username: conflict check", "username", req.Username, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if other != nil && other.ID != user.ID {
		http.Error(w, `{"error":"username already taken"}`, http.StatusConflict)
		return
	}

	old := user.Username
	user.Username = req.Username
	touchUser(user)
	data, mErr := json.Marshal(user)
	if mErr != nil {
		slog.Error("admin set username: marshal user", "login", login, "error", mErr)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if err := h.store.Update("auth/users", user.ID, data); err != nil {
		slog.Error("admin set username: update user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	slog.Info("admin set username", "actor", actor, "login", login, "from", old, "to", req.Username)
	h.auth.emit(events.Updated, user.ID)
	w.WriteHeader(http.StatusNoContent)
}

// handleSetEmail PUT /admin/users/{login}/email 改邮箱（body: {"email":"alice@example.com"}）。
// 邮箱同时是登录凭证：改完新邮箱可登录、旧邮箱失效；用户名与手机号不受影响。空邮箱表示清空。
func (h *AdminHandler) handleSetEmail(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.authorize(w, r)
	if !ok {
		return
	}
	login := r.PathValue("login")

	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	if req.Email != "" && !isValidEmail(req.Email) {
		http.Error(w, `{"error":"invalid email"}`, http.StatusBadRequest)
		return
	}

	user, err := findUserByLoginIn(h.store, login)
	if err != nil {
		slog.Error("admin set email: find user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}

	if req.Email != "" {
		other, err := findUserByLoginIn(h.store, req.Email)
		if err != nil {
			slog.Error("admin set email: conflict check", "email", req.Email, "error", err)
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
		if other != nil && other.ID != user.ID {
			http.Error(w, `{"error":"email already taken"}`, http.StatusConflict)
			return
		}
	}

	old := user.Email
	user.Email = req.Email
	// 换邮箱即作废旧邮箱的验证状态，避免拿未验证的新邮箱登录
	user.EmailVerified = false
	touchUser(user)
	data, mErr := json.Marshal(user)
	if mErr != nil {
		slog.Error("admin set email: marshal user", "login", login, "error", mErr)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if err := h.store.Update("auth/users", user.ID, data); err != nil {
		slog.Error("admin set email: update user", "login", login, "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	slog.Info("admin set email", "actor", actor, "login", login, "from", old, "to", req.Email)
	h.auth.emit(events.Updated, user.ID)
	w.WriteHeader(http.StatusNoContent)
}
