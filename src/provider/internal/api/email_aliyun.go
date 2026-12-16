package api

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	dm "github.com/alibabacloud-go/dm-20151123/v2/client"
	"github.com/alibabacloud-go/tea/tea"
)

// AliyunEmailSender 通过阿里云邮件推送（DirectMail）发送验证码邮件（生产环境发送器）。
type AliyunEmailSender struct {
	client    *dm.Client
	account   string // 发信地址（如 noreply@quanttide.com，须在邮件推送里创建并验证）
	fromAlias string // 发件人显示名（如 量潮科技），可空
}

// NewAliyunEmailSender 从环境变量构造发送器：
// EMAIL_ACCESS_KEY_ID / EMAIL_ACCESS_KEY_SECRET（复用 org 的 ALIYUN_ACCESS_KEY_ID/SECRET）、
// EMAIL_ACCOUNT_NAME（发信地址，如 noreply@quanttide.com）、EMAIL_FROM_ALIAS（发件人显示名，可选）。
func NewAliyunEmailSender() (*AliyunEmailSender, error) {
	ak := os.Getenv("EMAIL_ACCESS_KEY_ID")
	sk := os.Getenv("EMAIL_ACCESS_KEY_SECRET")
	account := os.Getenv("EMAIL_ACCOUNT_NAME")
	if ak == "" || sk == "" || account == "" {
		return nil, fmt.Errorf("aliyun email requires EMAIL_ACCESS_KEY_ID/EMAIL_ACCESS_KEY_SECRET/EMAIL_ACCOUNT_NAME")
	}
	cfg := &openapiutil.Config{
		AccessKeyId:     tea.String(ak),
		AccessKeySecret: tea.String(sk),
		Endpoint:        tea.String("dm.aliyuncs.com"),
	}
	client, err := dm.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("new dm client: %w", err)
	}
	return &AliyunEmailSender{client: client, account: account, fromAlias: os.Getenv("EMAIL_FROM_ALIAS")}, nil
}

// Send 发送验证码邮件（SingleSendMail：纯文本正文，模板参数就是验证码本身）。
func (s *AliyunEmailSender) Send(ctx context.Context, to, code string) error {
	subject := "您的邮箱验证码"
	body := fmt.Sprintf("您的验证码为：%s，5 分钟内有效，请勿泄露于他人。", code)
	req := &dm.SingleSendMailRequest{
		AccountName:    tea.String(s.account),
		AddressType:    tea.Int32(1), // 1 = 发信地址
		ReplyToAddress: tea.Bool(false),
		ToAddress:      tea.String(to),
		Subject:        tea.String(subject),
		TextBody:       tea.String(body),
	}
	if s.fromAlias != "" {
		req.FromAlias = tea.String(s.fromAlias)
	}
	resp, err := s.client.SingleSendMail(req)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	if resp.StatusCode == nil || *resp.StatusCode != 200 {
		return fmt.Errorf("send email rejected: status=%d", tea.Int32Value(resp.StatusCode))
	}
	slog.Info("email sent", "to", to)
	return nil
}
