# Studio 部署与发布

## 发布链路

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：

1. Quality Gates：`dart format`、`flutter analyze`、`flutter test`。
2. Terraform Apply：只 `-target` Studio 站点资源（OSS 桶、CDN、DNS）。
3. Build Flutter Web：`--dart-define=QTCLOUD_AUTH_BASE_URL` 取自 repo var。
4. ossutil 上传：哈希资源长缓存，入口文件 no-cache。
5. 刷新 CDN。

## 当前版本

- 版本：`0.1.1-alpha.3`
- 最新 tag：`studio/v0.1.1-alpha.3`
- 线上地址：<https://studio.auth.cloud.quanttide.com/>

## 发布前检查

```bash
cd src/studio
dart format --set-exit-if-changed --output=none .
flutter analyze
flutter test
cd ../..
bash scripts/run-studio-integrated-tests.sh
bash scripts/run-studio-system-tests.sh
```

## 已知发布注意事项

- `deploy-studio.yml` 需要为 provider 模块级必填变量提供占位值，否则 Terraform Apply 会因缺少 `sms_access_key_id`、`sms_access_key_secret`、`email_access_key_id`、`email_access_key_secret` 失败。
- 证书由 acme.sh DNS-01 单域名签发，续期后自动重绑 CDN。
- 发布 tag 后需确认 `version.json` 返回目标版本，并检查 Deploy Studio 流水线全绿。
