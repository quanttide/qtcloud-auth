// 量潮身份云管理后台入口：管理员登录后查看系统账号。
// API 基址经 --dart-define 注入（QTCLOUD_AUTH_BASE_URL，本地联调 = localhost）。

import 'package:flutter/material.dart';

import 'api.dart';
import 'pages/accounts_page.dart';
import 'pages/login_page.dart';

void main() {
  runApp(const MainApp());
}

class MainApp extends StatefulWidget {
  const MainApp({super.key, this.api});

  /// 可注入的 API 客户端（测试用），缺省走真实 HTTP。
  final AuthApi? api;

  @override
  State<MainApp> createState() => _MainAppState();
}

class _MainAppState extends State<MainApp> {
  late final AuthApi _api = widget.api ?? HttpAuthApi();
  String? _token;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮身份云管理后台',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.deepPurple),
      ),
      home: _token == null
          ? LoginPage(
              api: _api,
              onLoggedIn: (token) => setState(() => _token = token),
            )
          : AccountsPage(
              api: _api,
              token: _token!,
              onLogout: () => setState(() => _token = null),
            ),
    );
  }
}
