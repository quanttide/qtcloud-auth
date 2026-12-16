// studio 冒烟：登录后展示管理概览与账号目录，抽屉里完成账号维护。

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:qtcloud_auth_studio/api.dart';
import 'package:qtcloud_auth_studio/main.dart';
import 'package:qtcloud_auth_studio/session_store.dart';

class _FakeAuthApi implements AuthApi {
  _FakeAuthApi({
    List<Account> accounts = const [],
    this.failWith,
    this.failLoginTimes = 0,
    this.failWriteWith,
    this.failRefreshWith,
  }) : accounts = List.of(accounts);

  final List<Account> accounts;
  final AuthApiException? failWith;

  /// 前 N 次登录抛 5xx，用于模拟冷启动唤醒。
  final int failLoginTimes;
  final AuthApiException? failWriteWith;

  /// 首次加载成功后的后续拉取失败，用于模拟手动刷新失败。
  final AuthApiException? failRefreshWith;
  int listCalls = 0;
  int loginCalls = 0;
  int roleCalls = 0;
  int usernameCalls = 0;
  int emailCalls = 0;
  int deleteCalls = 0;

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
    if (failRefreshWith != null && listCalls > 1) {
      throw failRefreshWith!;
    }
    return accounts;
  }

  @override
  Future<CurrentUser> getCurrentUser(String token) async {
    return const CurrentUser(username: 'admin', roleId: 'admin');
  }

  @override
  Future<void> setRole(
    String token, {
    required String login,
    required bool admin,
  }) async {
    roleCalls++;
    if (failWriteWith != null) throw failWriteWith!;
    final index = accounts.indexWhere((a) => a.username == login);
    if (index < 0) return;
    accounts[index] = _copyAccount(
      accounts[index],
      roleId: admin ? 'admin' : '',
    );
  }

  @override
  Future<void> setUsername(
    String token, {
    required String login,
    required String username,
  }) async {
    usernameCalls++;
    if (failWriteWith != null) throw failWriteWith!;
    final index = accounts.indexWhere((a) => a.username == login);
    if (index < 0) return;
    accounts[index] = _copyAccount(accounts[index], username: username);
  }

  @override
  Future<void> setEmail(
    String token, {
    required String login,
    required String email,
  }) async {
    emailCalls++;
    if (failWriteWith != null) throw failWriteWith!;
    final index = accounts.indexWhere((a) => a.username == login);
    if (index < 0) return;
    accounts[index] = _copyAccount(
      accounts[index],
      email: email,
      emailVerified: false,
    );
  }

  @override
  Future<void> deleteAccount(String token, {required String login}) async {
    deleteCalls++;
    if (failWriteWith != null) throw failWriteWith!;
    accounts.removeWhere((a) => a.username == login);
  }
}

Account _copyAccount(
  Account account, {
  String? username,
  String? roleId,
  String? email,
  bool? emailVerified,
}) => Account(
  id: account.id,
  username: username ?? account.username,
  nickname: account.nickname,
  phone: account.phone,
  email: email ?? account.email,
  emailVerified: emailVerified ?? account.emailVerified,
  phoneVerified: account.phoneVerified,
  roleId: roleId ?? account.roleId,
  isActive: account.isActive,
  createdAt: account.createdAt,
  updatedAt: account.updatedAt,
);

Account _account(
  String username, {
  String roleId = '',
  String nickname = '',
  String phone = '',
  bool emailVerified = true,
  bool isActive = true,
  String email = 'alice@example.com',
}) => Account(
  id: 'id-$username',
  username: username,
  nickname: nickname,
  phone: phone,
  email: email,
  emailVerified: emailVerified,
  phoneVerified: false,
  roleId: roleId,
  isActive: isActive,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
);

Future<void> _login(WidgetTester tester) async {
  await tester.enterText(find.byType(TextField).first, 'admin');
  await tester.enterText(find.byType(TextField).last, 'secret');
  await tester.tap(find.text('登录'));
  await tester.pumpAndSettle();
}

Finder _drawerButton(String label) {
  return find.descendant(
    of: find.byType(Drawer),
    matching: find.widgetWithText(OutlinedButton, label),
  );
}

/// 同时驱动布局尺寸与 MediaQuery（setSurfaceSize 不会更新 MediaQuery）。
void _setViewSize(WidgetTester tester, Size size) {
  tester.view.devicePixelRatio = 1.0;
  tester.view.physicalSize = size;
  addTearDown(tester.view.resetDevicePixelRatio);
  addTearDown(tester.view.resetPhysicalSize);
}

void main() {
  testWidgets('登录后展示管理概览与账号目录', (WidgetTester tester) async {
    final api = _FakeAuthApi(
      accounts: [
        _account(
          'admin',
          roleId: 'admin',
          nickname: '运维',
          phone: '13900001111',
          email: 'admin@example.com',
        ),
        _account('alice', emailVerified: false, isActive: false),
      ],
    );
    await tester.pumpWidget(MainApp(api: api));

    expect(find.text('管理员登录'), findsOneWidget);
    expect(find.text('仅限管理员账号访问'), findsOneWidget);
    await _login(tester);

    expect(find.text('量潮身份云'), findsOneWidget);
    expect(find.text('系统账号'), findsOneWidget);
    expect(find.text('账号总数'), findsOneWidget);
    expect(find.text('管理员'), findsNWidgets(2));
    expect(find.text('已停用'), findsNWidgets(2));
    expect(find.text('账号目录'), findsOneWidget);
    expect(find.text('admin'), findsOneWidget);
    expect(find.text('alice'), findsOneWidget);
    expect(find.text('运维'), findsOneWidget);
    expect(find.text('13900001111'), findsOneWidget);
    expect(find.text('普通用户'), findsOneWidget);
    expect(find.text('已验证'), findsOneWidget);
    expect(find.text('未验证'), findsOneWidget);
    expect(find.text('启用'), findsOneWidget);
    expect(find.text('共 2 个账号'), findsOneWidget);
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
    expect(find.text('账号目录'), findsOneWidget);
  });

  testWidgets('搜索与筛选可定位账号', (WidgetTester tester) async {
    final api = _FakeAuthApi(
      accounts: [
        _account(
          'admin',
          roleId: 'admin',
          nickname: '运维',
          phone: '13900001111',
          email: 'admin@example.com',
        ),
        _account(
          'alice',
          nickname: '同学',
          phone: '13900002222',
          emailVerified: false,
          isActive: false,
        ),
      ],
    );
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.enterText(find.byType(TextField), '同学');
    await tester.pumpAndSettle();
    expect(find.text('alice'), findsOneWidget);
    expect(find.text('admin'), findsNothing);
    expect(find.text('找到 1 / 2 个账号'), findsOneWidget);
    expect(find.text('搜索：同学'), findsOneWidget);

    await tester.tap(find.byTooltip('清除搜索'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('状态：全部'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('状态：已停用').last);
    await tester.pumpAndSettle();
    expect(find.text('alice'), findsOneWidget);
    expect(find.text('admin'), findsNothing);
    expect(find.text('找到 1 / 2 个账号'), findsOneWidget);

    await tester.tap(find.text('状态：已停用').first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('状态：启用').last);
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField), '不存在');
    await tester.pumpAndSettle();
    expect(find.text('没有匹配的账号'), findsOneWidget);

    await tester.tap(find.text('清除全部'));
    await tester.pumpAndSettle();
    expect(find.text('admin'), findsOneWidget);
    expect(find.text('alice'), findsOneWidget);
    expect(find.text('共 2 个账号'), findsOneWidget);
  });

  testWidgets('抽屉里可调整角色并删除账号', (WidgetTester tester) async {
    _setViewSize(tester, const Size(1600, 900));
    final api = _FakeAuthApi(
      accounts: [
        _account(
          'admin',
          roleId: 'admin',
          nickname: '运维',
          email: 'admin@example.com',
        ),
        _account(
          'alice',
          nickname: '同学',
          email: 'alice@example.com',
          emailVerified: false,
        ),
      ],
    );
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.byTooltip('账号操作').last);
    await tester.pumpAndSettle();
    expect(find.text('身份信息'), findsOneWidget);
    expect(find.text('alice'), findsNWidgets(3));

    await tester.tap(_drawerButton('设为管理员'));
    await tester.pumpAndSettle();
    expect(find.textContaining('将“alice”设为管理员'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, '设为管理员'));
    await tester.pumpAndSettle();
    expect(api.roleCalls, 1);
    expect(_drawerButton('撤销管理员'), findsOneWidget);

    await tester.ensureVisible(_drawerButton('删除账号'));
    await tester.pumpAndSettle();
    await tester.tap(_drawerButton('删除账号').first);
    await tester.pumpAndSettle();
    expect(find.text('删除账号“alice”？'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, '删除账号'));
    await tester.pumpAndSettle();
    expect(api.deleteCalls, 1);
    expect(find.text('alice'), findsNothing);
    expect(find.text('共 1 个账号'), findsOneWidget);
  });

  testWidgets('抽屉里可修改用户名与邮箱并刷新列表', (WidgetTester tester) async {
    _setViewSize(tester, const Size(1600, 900));
    final api = _FakeAuthApi(
      accounts: [
        _account('admin', roleId: 'admin', email: 'admin@example.com'),
        _account('alice', email: 'alice@example.com', emailVerified: false),
      ],
    );
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.byTooltip('账号操作').last);
    await tester.pumpAndSettle();
    await tester.tap(_drawerButton('修改用户名'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
      'alice2',
    );
    await tester.tap(find.widgetWithText(FilledButton, '保存'));
    await tester.pumpAndSettle();
    expect(api.usernameCalls, 1);
    expect(find.text('alice2'), findsNWidgets(3));
    expect(find.text('alice'), findsNothing);

    await tester.tap(_drawerButton('修改邮箱'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
      'new@example.com',
    );
    await tester.tap(find.widgetWithText(FilledButton, '保存'));
    await tester.pumpAndSettle();
    expect(api.emailCalls, 1);
    expect(find.text('new@example.com'), findsNWidgets(2));
  });

  testWidgets('当前账号不可修改自己的角色或删除自己', (WidgetTester tester) async {
    _setViewSize(tester, const Size(1600, 900));
    final api = _FakeAuthApi(accounts: [_account('admin', roleId: 'admin')]);
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.byTooltip('账号操作'));
    await tester.pumpAndSettle();
    expect(find.text('账号维护'), findsOneWidget);
    expect(find.text('危险操作'), findsOneWidget);
    expect(_drawerButton('撤销管理员'), findsOneWidget);
    expect(_drawerButton('删除账号'), findsOneWidget);
    expect(find.text('不能修改自己的角色'), findsOneWidget);
    expect(find.text('不能删除当前账号'), findsOneWidget);
  });

  testWidgets('写操作失败时在弹窗内提示错误', (WidgetTester tester) async {
    _setViewSize(tester, const Size(1600, 900));
    final api = _FakeAuthApi(
      accounts: [
        _account('admin', roleId: 'admin'),
        _account('alice'),
      ],
      failWriteWith: const AuthApiException('用户名已被占用', 409),
    );
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.byTooltip('账号操作').last);
    await tester.pumpAndSettle();
    await tester.tap(_drawerButton('修改用户名'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
      'taken-name',
    );
    await tester.tap(find.widgetWithText(FilledButton, '保存'));
    await tester.pumpAndSettle();
    expect(api.usernameCalls, 1);
    expect(find.text('用户名已被占用'), findsOneWidget);
    expect(find.byType(AlertDialog), findsOneWidget);
  });

  testWidgets('抽屉内可复制用户 ID', (WidgetTester tester) async {
    _setViewSize(tester, const Size(1600, 900));
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(
          SystemChannels.platform,
          (message) async => null,
        );
    addTearDown(
      () => TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, null),
    );
    final api = _FakeAuthApi(accounts: [_account('admin', roleId: 'admin')]);
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.byTooltip('账号操作'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('复制用户 ID'));
    await tester.pump();
    expect(find.byIcon(Icons.check), findsOneWidget);

    await tester.pump(const Duration(seconds: 3));
    expect(find.byIcon(Icons.check), findsNothing);
  });

  testWidgets('手动刷新失败时保留旧列表', (WidgetTester tester) async {
    final api = _FakeAuthApi(
      accounts: [_account('admin', roleId: 'admin')],
      failRefreshWith: const AuthApiException('刷新失败', 500),
    );
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);
    expect(find.text('admin'), findsOneWidget);

    await tester.tap(find.byTooltip('刷新'));
    await tester.pumpAndSettle();
    expect(find.text('刷新失败'), findsOneWidget);
    expect(find.text('admin'), findsOneWidget);
  });

  testWidgets('抽屉内角色操作失败时在抽屉内提示', (WidgetTester tester) async {
    _setViewSize(tester, const Size(1600, 900));
    final api = _FakeAuthApi(
      accounts: [
        _account('admin', roleId: 'admin'),
        _account('alice'),
      ],
      failWriteWith: const AuthApiException('不能撤销最后一个管理员', 409),
    );
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.byTooltip('账号操作').last);
    await tester.pumpAndSettle();
    await tester.tap(_drawerButton('设为管理员'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, '设为管理员'));
    await tester.pumpAndSettle();
    expect(find.text('不能撤销最后一个管理员'), findsOneWidget);
    expect(find.byType(AlertDialog), findsNothing);
  });

  testWidgets('窄屏时详情抽屉占满全屏宽度', (WidgetTester tester) async {
    _setViewSize(tester, const Size(390, 844));
    final api = _FakeAuthApi(accounts: [_account('admin', roleId: 'admin')]);
    await tester.pumpWidget(MainApp(api: api));
    await _login(tester);

    await tester.tap(find.text('admin'));
    await tester.pumpAndSettle();
    expect(tester.getSize(find.byType(Drawer)).width, 390);
  });

  testWidgets('登录令牌写入会话存储，刷新后恢复登录，退出时清理', (WidgetTester tester) async {
    final api = _FakeAuthApi(accounts: [_account('admin', roleId: 'admin')]);
    final store = MemorySessionStore();
    await tester.pumpWidget(MainApp(api: api, sessionStore: store));
    expect(find.text('管理员登录'), findsOneWidget);

    await _login(tester);
    expect(store.readToken(), 'fake-token');

    // 模拟页面刷新：卸载旧应用后用同一份会话存储重新启动。
    await tester.pumpWidget(const SizedBox());
    await tester.pumpWidget(MainApp(api: api, sessionStore: store));
    await tester.pumpAndSettle();
    expect(find.text('管理员登录'), findsNothing);
    expect(find.text('账号目录'), findsOneWidget);

    await tester.tap(find.text('退出登录'));
    await tester.pumpAndSettle();
    expect(store.readToken(), isNull);
    expect(find.text('管理员登录'), findsOneWidget);
  });

  testWidgets('会话令牌失效（401）时清理存储并回到登录页', (WidgetTester tester) async {
    final api = _FakeAuthApi(failWith: const AuthApiException('登录已过期', 401));
    final store = MemorySessionStore('expired-token');
    await tester.pumpWidget(MainApp(api: api, sessionStore: store));
    await tester.pumpAndSettle();

    expect(store.readToken(), isNull);
    expect(find.text('管理员登录'), findsOneWidget);
  });
}
