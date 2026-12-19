package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAdminAuthorize_AllowsAdminPersonalToken(t *testing.T) {
	h := newTestHandler(t)
	session := loginGetToken(t, h)
	pat := createPAT(t, h, session)

	admin := NewAdminHandler(h.store, h, "")
	r := httptest.NewRequest(http.MethodGet, "/admin/clients", nil)
	r.Header.Set("Authorization", "Bearer "+pat)
	w := httptest.NewRecorder()
	admin.handleListClients(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("管理员 PAT 应可访问管理端点: %d %s", w.Code, w.Body.String())
	}
}

func TestAdminAuthorize_RejectsNonAdminPersonalToken(t *testing.T) {
	h := newTestHandler(t)
	session, _ := registerAndLogin(t, h, "normal")
	pat := createPAT(t, h, session)

	admin := NewAdminHandler(h.store, h, "")
	r := httptest.NewRequest(http.MethodGet, "/admin/clients", nil)
	r.Header.Set("Authorization", "Bearer "+pat)
	w := httptest.NewRecorder()
	admin.handleListClients(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("普通用户 PAT 应被拒绝: %d %s", w.Code, w.Body.String())
	}
}

func TestAdminAuthorize_RejectsRevokedPersonalToken(t *testing.T) {
	h := newTestHandler(t)
	session := loginGetToken(t, h)
	pat := createPAT(t, h, session)

	// 撤销 PAT 后管理端点立即拒绝（测试替身直接标记撤销）。
	st := h.store.(*mockStorer)
	if len(st.tokens) == 0 {
		t.Fatal("没有 PAT 可撤销")
	}
	now := time.Now()
	st.tokens[len(st.tokens)-1].RevokedAt = &now

	admin := NewAdminHandler(h.store, h, "")
	req := httptest.NewRequest(http.MethodGet, "/admin/clients", nil)
	req.Header.Set("Authorization", "Bearer "+pat)
	rw := httptest.NewRecorder()
	admin.handleListClients(rw, req)
	if rw.Code != http.StatusForbidden {
		t.Fatalf("已撤销 PAT 应被拒绝: %d %s", rw.Code, rw.Body.String())
	}
}
