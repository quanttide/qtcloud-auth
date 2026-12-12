package model

type User struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	EmailVerified bool   `gorm:"not null;default:false" json:"email_verified"`
	PasswordHash  string `json:"password_hash"`
	Phone         string `json:"phone"`
	PhoneVerified bool   `json:"phone_verified"`
	Nickname      string `json:"nickname"`
	Avatar        string `json:"avatar"`
	RoleID        string `json:"role_id"`
	// IsActive 为 true 表示账号可用；false 为停用。列默认 true，使 AutoMigrate 加列时
	// 存量行自动补成可用，不必另写回填。
	IsActive  bool   `gorm:"not null;default:true" json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
