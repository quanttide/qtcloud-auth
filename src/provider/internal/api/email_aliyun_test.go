package api

// 阿里云邮件发送器构造：缺必需 env 即报错（fail-fast，不静默退回 console）。

import "testing"

func TestNewAliyunEmailSender_RequiresEnv(t *testing.T) {
	t.Setenv("EMAIL_ACCESS_KEY_ID", "")
	t.Setenv("EMAIL_ACCESS_KEY_SECRET", "")
	t.Setenv("EMAIL_ACCOUNT_NAME", "")
	if _, err := NewAliyunEmailSender(); err == nil {
		t.Fatal("缺 env 时应报错")
	}
}

func TestNewAliyunEmailSender_Constructs(t *testing.T) {
	t.Setenv("EMAIL_ACCESS_KEY_ID", "ak-test")
	t.Setenv("EMAIL_ACCESS_KEY_SECRET", "sk-test")
	t.Setenv("EMAIL_ACCOUNT_NAME", "noreply@example.com")
	t.Setenv("EMAIL_FROM_ALIAS", "量潮科技")
	s, err := NewAliyunEmailSender()
	if err != nil {
		t.Fatalf("构造失败: %v", err)
	}
	if s.account != "noreply@example.com" || s.fromAlias != "量潮科技" {
		t.Errorf("字段不符: %+v", s)
	}
}
