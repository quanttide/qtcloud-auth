# 短信送达与签名报备

回答的问题：生产短信为什么发送失败、签名怎么选、报备状态看哪里。

## 接入现状

生产使用阿里云短信，`SMS_DRIVER=aliyun`、`SMS_SIGN_NAME=[短信签名已脱敏]`、`SMS_TEMPLATE_CODE=[模板 ID 已脱敏]`。Terraform 默认值见 `manifests/terraform/variables.tf`，与 FC 实际环境变量保持一致。生产与 Terraform 默认值统一继续使用“[短信签名已脱敏]”，不再切回被驳回的[已驳回签名已脱敏]。

发送实现见 `src/provider/internal/api/sms_aliyun.go`；发送器报错时 provider 删除已落库的验证码记录，不占用 60 秒重发间隔与当日配额（`sms.go`）。

模板 `[模板 ID 已脱敏]` 已关联签名 `[短信签名已脱敏]`。关联命令：

```bash
aliyun dysmsapi add-template-sign-rel --api-version 2017-05-25 --template-code [模板 ID 已脱敏] --sign-names [短信签名已脱敏]
```

验证码兜底方案没有 OpenAPI 与 CLI 接口，只能在阿里云短信控制台的通用设置→国内消息设置→验证码兜底解决方案开启；开启后自有签名发送失败时自动切换到阿里云通用兜底签名发送验证码。

## 签名命名规则

签名来源只支持企事业单位名与已注册商标名。以企事业单位名申请时，简称必须是营业执照全称的连续子集，包含省市区等地域信息，不能跳字、乱序或省略主要信息。

企业全称是“[企业全称已脱敏]”，合规简称是“[短信签名已脱敏]”。[已驳回签名已脱敏]省略了地域信息，2026-12-16 两次报审均被驳回。如需使用不带地域的[已驳回签名已脱敏]，只能按已注册商标名来源申请并提供商标注册信息。

## 运营商实名报备

签名审核通过后，阿里云自动向移动、联通、电信发起子端口实名报备，无法人工加急。报备平均需要 5–7 个工作日，部分运营商需要 7–10 个工作日。

查询签名与报备状态：

```bash
aliyun dysmsapi get-sms-sign --api-version 2017-05-25 --sign-name [短信签名已脱敏]
```

看返回的 `RegisterResult` 与 `SignIspRegisterDetailList`。当前“[短信签名已脱敏]”为 `RegisterResult=-1`，移动、联通、电信三网均为 `RegisterStatus=1`、`ReasonCode=DETECTING`，即仍在报备中。

报备未完成期间，`SendSms` 会受理成功（`Code=OK`），但发送回执是失败的。`PORT_NOT_REGISTERED` 表示端口尚未完成企业实名报备；`CONTENT_KEYWORD` 等错误码也可能是报备未完成的伪装结果，官方 FAQ 明确说明这类错误应优先按报备问题排查，而不是改模板文案。

推进手段只有少量多次向三网号码发送测试短信以触发补充报备；等待期间可在控制台开启验证码兜底方案，或改用已注册商标名来源的签名。

## 排查步骤

1. 查 provider 日志：`aliyun sls GetLogsV2 --project qtcloud-auth-prod --logstore fc-logs`，找 `sms sent` 与 `send sms rejected`。
2. 查发送回执：执行下面的命令，看 `SendStatus` 与 `ErrCode`；`3` 为成功，`2` 为失败，`1` 为等待回执。
3. 查签名与报备：`aliyun dysmsapi query-sms-sign-list --api-version 2017-05-25 --page-index 1 --page-size 50`。
4. 查模板签名关联：`query-sms-template-list` 返回是否带 `SignatureName`，缺失时用 `add-template-sign-rel` 关联。
5. `/oauth/sms/send` 返回 200 只代表阿里云受理，不代表手机收到，必须以发送回执为准。

```bash
aliyun dysmsapi query-send-details --api-version 2017-05-25 --phone-number <手机号> --send-date <YYYYMMDD>
```
