// studio 冒烟：登录后展示系统账号列表。

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:qtcloud_auth_studio/api.dart';
import 'package:qtcloud_auth_studio/main.dart';

class _FakeAuthApi implements AuthApi {
  _FakeAuthApi({
    this.accounts = const [],
    this.failWith,
    this.failLoginTimes = 0,
  });

  final List<Account> accounts;
  final AuthApiException? failWith;

  /// 前 N 次登录抛 5xx，用于模拟冷启动唤醒。
  final int failLoginTimes;
  int listCalls = 0;
  int loginCalls = 0;

  @override
  Future<String> login({
    required String username,
    required String password,
  }) async {
    loginCalls++;
    if (loginCalls <= failLoginTimes) {
      throw const AuthApiException('认证服务正在唤醒（首次访问约 1 分钟），正在重试…', 504);
    }
    return 'fake-token';
  }

  @override
  Future<List<Account>> listAccounts(String token) async {
    listCalls++;
    if (failWith != null) {
      throw failWith!;
    }
    return accounts;
  }
}

Account _account(String username, {String roleId = ''}) => Account(
  id: 'id-$username',
  username: username,
  nickname: '',
  phone: '',
  email: 'alice@example.com',
  emailVerified: true,
  phoneVerified: false,
  roleId: roleId,
  isActive: true,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
);

void main() {
  testWidgets('登录后展示系统账号与角色', (WidgetTester tester) async {
    final api = _FakeAuthApi(
      accounts: [
        _account('admin', roleId: 'admin'),
        _account('alice'),
      ],
    );
    await tester.pumpWidget(MainApp(api: api));

    expect(find.text('请用管理员账号登录'), findsOneWidget);
    await tester.enterText(find.byType(TextField).first, 'admin');
    await tester.enterText(find.byType(TextField).last, 'secret');
    await tester.tap(find.text('登录'));
    await tester.pumpAndSettle();

    expect(find.text('系统账号（2）'), findsOneWidget);
    expect(find.text('admin'), findsOneWidget);
    expect(find.text('alice'), findsOneWidget);
    expect(find.text('管理员'), findsOneWidget);
    expect(find.text('普通用户'), findsOneWidget);
  });

  testWidgets('无管理权限时提示并可重试', (WidgetTester tester) async {
    final api = _FakeAuthApi(failWith: const AuthApiException('需要管理员权限', 403));
    await tester.pumpWidget(MainApp(api: api));

    await tester.enterText(find.byType(TextField).first, 'alice');
    await tester.enterText(find.byType(TextField).last, 'secret');
    await tester.tap(find.text('登录'));
    await tester.pumpAndSettle();

    expect(find.text('需要管理员权限'), findsOneWidget);
    expect(find.text('重试'), findsOneWidget);
  });

  testWidgets('登录遇 5xx（冷启动）会自动重试并最终进入', (WidgetTester tester) async {
    final api = _FakeAuthApi(
      accounts: [_account('admin', roleId: 'admin')],
      failLoginTimes: 2,
    );
    await tester.pumpWidget(MainApp(api: api));

    await tester.enterText(find.byType(TextField).first, 'admin');
    await tester.enterText(find.byType(TextField).last, 'secret');
    await tester.tap(find.text('登录'));
    await tester.pump();

    expect(api.loginCalls, 1);
    expect(find.textContaining('正在唤醒'), findsOneWidget);

    await tester.pump(const Duration(seconds: 3));
    expect(api.loginCalls, 2);

    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();

    expect(api.loginCalls, 3);
    expect(find.text('系统账号（1）'), findsOneWidget);
  });
}
