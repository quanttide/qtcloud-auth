// 量潮身份云管理后台入口：管理员登录后查看系统账号。
// API 基址经 --dart-define 注入（QTCLOUD_AUTH_BASE_URL，本地联调 = localhost）。

import 'package:flutter/material.dart';

import 'api.dart';
import 'clients_api.dart';
import 'pages/accounts_page.dart';
import 'pages/login_page.dart';
import 'session_store.dart';
import 'theme.dart';

void main() {
  runApp(const MainApp());
}

class MainApp extends StatefulWidget {
  const MainApp({
    super.key,
    this.api,
    this.clientsApi,
    this.sessionStore,
  });

  /// 可注入的 API 客户端（测试用），缺省走真实 HTTP。
  final AuthApi? api;

  /// 服务账号管理 API（测试可注入）。
  final ClientsApi? clientsApi;

  /// 可注入的令牌存储（测试用），缺省按平台选择 sessionStorage / 内存。
  final SessionStore? sessionStore;

  @override
  State<MainApp> createState() => _MainAppState();
}

class _MainAppState extends State<MainApp> {
  late final AuthApi _api = widget.api ?? HttpAuthApi();
  late final ClientsApi _clientsApi = widget.clientsApi ?? HttpClientsApi();
  late final SessionStore _sessionStore =
      widget.sessionStore ?? createSessionStore();
  String? _token;

  @override
  void initState() {
    super.initState();
    _token = _sessionStore.readToken();
  }

  void _login(String token) {
    _sessionStore.writeToken(token);
    setState(() => _token = token);
  }

  void _logout() {
    _sessionStore.clearToken();
    setState(() => _token = null);
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮身份云管理后台',
      theme: buildStudioTheme(),
      home: _token == null
          ? LoginPage(api: _api, onLoggedIn: _login)
          : AccountsPage(
              api: _api,
              clientsApi: _clientsApi,
              token: _token!,
              onLogout: _logout,
              onSessionExpired: _logout,
            ),
    );
  }
}
