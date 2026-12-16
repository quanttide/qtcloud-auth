// 登录页：管理员用账号口令换 JWT，后端拒非管理员继续进后台。

import 'package:flutter/material.dart';

import '../api.dart';
import '../brand_mark.dart';
import '../theme.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({super.key, required this.api, required this.onLoggedIn});

  final AuthApi api;
  final ValueChanged<String> onLoggedIn;

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final _username = TextEditingController();
  final _password = TextEditingController();
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _username.dispose();
    _password.dispose();
    super.dispose();
  }

  /// 唤醒重试：网关 5xx 多半是数据库冷启动，隔 3 秒再试，最多 3 次。
  static const _maxAttempts = 3;
  static const _retryDelay = Duration(seconds: 3);

  Future<void> _submit() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final token = await _loginWithWakeRetry();
      widget.onLoggedIn(token);
    } on AuthApiException catch (e) {
      setState(() => _error = e.message);
    } catch (_) {
      setState(() => _error = '登录失败，请检查网络');
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  Future<String> _loginWithWakeRetry() async {
    var attemptsLeft = _maxAttempts;
    while (true) {
      try {
        return await widget.api.login(
          username: _username.text.trim(),
          password: _password.text,
        );
      } on AuthApiException catch (e) {
        attemptsLeft--;
        if (!e.waking || attemptsLeft == 0) {
          rethrow;
        }
        if (mounted) {
          setState(() => _error = '认证服务正在唤醒（首次访问约 1 分钟），正在重试…');
        }
        await Future<void>.delayed(_retryDelay);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 360),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const BrandMark(size: 36),
                  const SizedBox(height: 12),
                  const Text(
                    '量潮身份云',
                    style: TextStyle(
                      fontSize: 20,
                      fontWeight: FontWeight.w600,
                      color: AppColors.ink,
                    ),
                  ),
                  const SizedBox(height: 4),
                  const Text(
                    '管理后台 · 企业身份与访问权限管理',
                    textAlign: TextAlign.center,
                    style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
                  ),
                  const SizedBox(height: 20),
                  Container(
                    padding: const EdgeInsets.all(24),
                    decoration: BoxDecoration(
                      color: AppColors.card,
                      borderRadius: BorderRadius.circular(kRadius),
                      border: Border.all(color: AppColors.line),
                      boxShadow: const [
                        BoxShadow(
                          color: Color(0x0A101828),
                          blurRadius: 20,
                          offset: Offset(0, 8),
                        ),
                      ],
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        const Text(
                          '管理员登录',
                          style: TextStyle(
                            fontSize: 16,
                            fontWeight: FontWeight.w600,
                            color: AppColors.ink,
                          ),
                        ),
                        const SizedBox(height: 16),
                        TextField(
                          controller: _username,
                          decoration: const InputDecoration(
                            labelText: '账号（手机号/邮箱/用户名）',
                          ),
                          autofocus: true,
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: _password,
                          decoration: const InputDecoration(labelText: '密码'),
                          obscureText: true,
                          onSubmitted: (_) => _loading ? null : _submit(),
                        ),
                        const SizedBox(height: 20),
                        FilledButton(
                          onPressed: _loading ? null : _submit,
                          child: _loading
                              ? const SizedBox(
                                  height: 18,
                                  width: 18,
                                  child: CircularProgressIndicator(
                                    strokeWidth: 2,
                                    color: Colors.white,
                                  ),
                                )
                              : const Text('登录'),
                        ),
                        if (_error != null) ...[
                          const SizedBox(height: 16),
                          _ErrorNotice(message: _error!),
                        ],
                      ],
                    ),
                  ),
                  const SizedBox(height: 16),
                  const Text(
                    '仅限管理员账号访问',
                    style: TextStyle(fontSize: 12, color: AppColors.inkFaint),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _ErrorNotice extends StatelessWidget {
  const _ErrorNotice({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    final waking = message.contains('唤醒');
    final foreground = waking ? AppColors.warn : AppColors.danger;
    final background = waking ? AppColors.warnSoft : AppColors.dangerSoft;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(kRadiusSm),
      ),
      child: Text(
        message,
        style: TextStyle(color: foreground, fontSize: 13, height: 1.5),
      ),
    );
  }
}
