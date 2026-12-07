// studio 冒烟：登录后展示系统账号列表。

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:qtcloud_auth_studio/api.dart';
import 'package:qtcloud_auth_studio/main.dart';

class _FakeAuthApi implements AuthApi {
  _FakeAuthApi({this.accounts = const [], this.failWith});

  final List<Account> accounts;
  final AuthApiException? failWith;
  int listCalls = 0;

  @override
  Future<String> login({
    required String username,
    required String password,
  }) async {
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
      email: '',
      phoneVerified: false,
      roleId: roleId,
      createdAt: '2026-01-01T00:00:00Z',
    );

void main() {
  testWidgets('登录后展示系统账号与角色', (WidgetTester tester) async {
    final api = _FakeAuthApi(
      accounts: [_account('admin', roleId: 'admin'), _account('alice')],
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
    final api = _FakeAuthApi(
      failWith: const AuthApiException('需要管理员权限', 403),
    );
    await tester.pumpWidget(MainApp(api: api));

    await tester.enterText(find.byType(TextField).first, 'alice');
    await tester.enterText(find.byType(TextField).last, 'secret');
    await tester.tap(find.text('登录'));
    await tester.pumpAndSettle();

    expect(find.text('需要管理员权限'), findsOneWidget);
    expect(find.text('重试'), findsOneWidget);
  });
}
