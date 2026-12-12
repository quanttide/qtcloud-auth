package model

type VerificationCode struct {
	ID        string `json:"id"`
	Phone     string `json:"phone"`
	Email     string `json:"email"` // 邮箱验证码用；短信验证码该列为空
	Code      string `json:"code"`
	ExpiresAt string `json:"expires_at"`
	Used      bool   `json:"used"`
	CreatedAt string `json:"created_at"`
}
