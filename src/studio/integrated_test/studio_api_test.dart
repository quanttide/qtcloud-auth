// Studio 集成测试：真实 HttpAuthApi + 真实 Provider + 独立 SQLite 测试库。
// 由 scripts/run-studio-integrated-tests.sh 启动 Provider 并注入地址与管理员凭证。

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:qtcloud_auth_studio/api.dart';

const _baseUrl = String.fromEnvironment(
  'QTCLOUD_AUTH_BASE_URL',
  defaultValue: 'http://127.0.0.1:8080',
);
const _adminPassword = String.fromEnvironment(
  'QTCLOUD_TEST_ADMIN_PASSWORD',
  defaultValue: 'studio-test-admin-password',
);
const _adminToken = String.fromEnvironment('QTCLOUD_TEST_ADMIN_TOKEN');

final _runId = DateTime.now().microsecondsSinceEpoch.toRadixString(36);
String _name(String base) => 'it_${_runId}_$base';

var _phoneSeq = DateTime.now().millisecondsSinceEpoch % 1000000;
String _nextPhone() {
  _phoneSeq = (_phoneSeq + 1) % 1000000;
  return '13900${_phoneSeq.toString().padLeft(6, '0')}';
}

late http.Client _http;
late HttpAuthApi _api;
late String _adminAccessToken;

String _userPath(String login, [String? action]) {
  final encoded = Uri.encodeComponent(login);
  final suffix = action == null ? '' : '/$action';
  return '/admin/users/$encoded$suffix';
}

Future<http.Response> _request(
  String method,
  String path, {
  Map<String, String>? headers,
  Object? body,
}) async {
  final uri = Uri.parse('$_baseUrl$path');
  final requestHeaders = <String, String>{...?headers};
  String? encoded;
  if (body != null) {
    requestHeaders['Content-Type'] = 'application/json';
    encoded = jsonEncode(body);
  }
  switch (method) {
    case 'GET':
      return _http.get(uri, headers: requestHeaders);
    case 'POST':
      return _http.post(uri, headers: requestHeaders, body: encoded);
    case 'PUT':
      return _http.put(uri, headers: requestHeaders, body: encoded);
    case 'DELETE':
      return _http.delete(uri, headers: requestHeaders, body: encoded);
    default:
      throw ArgumentError.value(method);
  }
}

Future<void> _register(
  String username, {
  String password = 'secret1',
  String email = '',
  String phone = '',
}) async {
  final body = <String, String>{'username': username, 'password': password};
  if (email.isNotEmpty) body['email'] = email;
  if (phone.isNotEmpty) body['phone'] = phone;
  final response = await _request('POST', '/oauth/register', body: body);
  if (response.statusCode != 200) {
    throw StateError(
      'register $username failed: ${response.statusCode} ${response.body}',
    );
  }
}

Future<void> _expectApiError(
  Future<Object?> Function() action, {
  required String message,
  int? status,
}) async {
  try {
    await action();
    fail('应抛出 AuthApiException');
  } on AuthApiException catch (e) {
    expect(e.message, message);
    if (status != null) expect(e.status, status);
  }
}

void main() {
  setUpAll(() async {
    _http = http.Client();
    _api = HttpAuthApi(baseUrl: _baseUrl);
    _adminAccessToken = await _api.login(
      username: 'admin',
      password: _adminPassword,
    );
  });

  tearDownAll(() async {
    try {
      final accounts = await _api.listAccounts(_adminAccessToken);
      final prefix = 'it_${_runId}_';
      for (final account in accounts.where(
        (a) => a.username.startsWith(prefix),
      )) {
        try {
          await _api.deleteAccount(_adminAccessToken, login: account.username);
        } on AuthApiException {
          // 测试自身已删除或已超出清理范围，忽略
        }
      }
    } finally {
      _http.close();
    }
  });

  group('认证与账号列表', () {
    test('管理员登录、读取当前账号并加载账号列表', () async {
      final token = await _api.login(
        username: 'admin',
        password: _adminPassword,
      );
      expect(token, isNotEmpty);

      final me = await _api.getCurrentUser(token);
      expect(me.username, 'admin');
      expect(me.isAdmin, isTrue);

      final accounts = await _api.listAccounts(token);
      final admin = accounts.firstWhere((a) => a.username == 'admin');
      expect(admin.isAdmin, isTrue);
      expect(admin.isActive, isTrue);
    });

    test('普通用户可登录但管理接口返回无权限', () async {
      final username = _name('normal');
      await _register(username);

      final token = await _api.login(username: username, password: 'secret1');
      final me = await _api.getCurrentUser(token);
      expect(me.username, username);
      expect(me.isAdmin, isFalse);

      await _expectApiError(
        () => _api.listAccounts(token),
        message: '需要管理员权限',
        status: 403,
      );
    });

    test('邮箱与手机号都可作为登录标识', () async {
      final username = _name('login');
      final email = '$_runId-login@test.local';
      final phone = _nextPhone();
      await _register(username, email: email, phone: phone);

      expect(
        await _api.login(username: email, password: 'secret1'),
        isNotEmpty,
      );
      expect(
        await _api.login(username: phone, password: 'secret1'),
        isNotEmpty,
      );
    });
  });

  group('账号资料维护', () {
    test('修改用户名保留用户 ID 并切换登录凭证', () async {
      final username = _name('rename');
      await _register(username);
      final before = (await _api.listAccounts(
        _adminAccessToken,
      )).firstWhere((a) => a.username == username);

      final newUsername = '${username}_new';
      await _api.setUsername(
        _adminAccessToken,
        login: username,
        username: newUsername,
      );

      final after = (await _api.listAccounts(
        _adminAccessToken,
      )).firstWhere((a) => a.username == newUsername);
      expect(after.id, before.id);
      expect(after.username, newUsername);

      await expectLater(
        _api.login(username: username, password: 'secret1'),
        throwsA(isA<AuthApiException>()),
      );
      expect(
        await _api.login(username: newUsername, password: 'secret1'),
        isNotEmpty,
      );
    });

    test('修改邮箱切换登录凭证、重置验证状态并支持清空', () async {
      final username = _name('mail');
      final email1 = '$_runId-mail1@test.local';
      final email2 = '$_runId-mail2@test.local';
      await _register(username, email: email1);

      await _api.setEmail(_adminAccessToken, login: username, email: email2);
      final account = (await _api.listAccounts(
        _adminAccessToken,
      )).firstWhere((a) => a.username == username);
      expect(account.email, email2);
      expect(account.emailVerified, isFalse);

      await expectLater(
        _api.login(username: email1, password: 'secret1'),
        throwsA(isA<AuthApiException>()),
      );
      expect(
        await _api.login(username: email2, password: 'secret1'),
        isNotEmpty,
      );

      await _api.setEmail(_adminAccessToken, login: username, email: '');
      final cleared = (await _api.listAccounts(
        _adminAccessToken,
      )).firstWhere((a) => a.username == username);
      expect(cleared.email, isEmpty);
      expect(
        await _api.login(username: username, password: 'secret1'),
        isNotEmpty,
      );

      await _expectApiError(
        () => _api.setEmail(
          _adminAccessToken,
          login: username,
          email: 'bad-email',
        ),
        message: '邮箱格式不正确',
        status: 400,
      );
    });

    test('删除账号后无法登录且再次删除提示账号不存在', () async {
      final username = _name('delete');
      await _register(username);

      await _api.deleteAccount(_adminAccessToken, login: username);
      final accounts = await _api.listAccounts(_adminAccessToken);
      expect(accounts.any((a) => a.username == username), isFalse);

      await expectLater(
        _api.login(username: username, password: 'secret1'),
        throwsA(isA<AuthApiException>()),
      );
      await _expectApiError(
        () => _api.deleteAccount(_adminAccessToken, login: username),
        message: '账号不存在',
        status: 404,
      );
    });

    test('用户名与邮箱冲突映射为中文提示', () async {
      final first = _name('conflict_a');
      final second = _name('conflict_b');
      final email = '$_runId-conflict@test.local';
      await _register(first, email: email);
      await _register(second);

      await _expectApiError(
        () =>
            _api.setUsername(_adminAccessToken, login: second, username: first),
        message: '用户名已被占用',
        status: 409,
      );
      await _expectApiError(
        () => _api.setEmail(_adminAccessToken, login: second, email: email),
        message: '邮箱已被占用',
        status: 409,
      );
      await _expectApiError(
        () => _api.setUsername(
          _adminAccessToken,
          login: _name('ghost'),
          username: _name('ghost_new'),
        ),
        message: '账号不存在',
        status: 404,
      );
    });
  });

  group('角色与安全边界', () {
    test('调整角色立即生效，撤销后旧令牌立刻失去管理权限', () async {
      final username = _name('admin2');
      await _register(username);
      final userToken = await _api.login(
        username: username,
        password: 'secret1',
      );

      await _expectApiError(
        () => _api.listAccounts(userToken),
        message: '需要管理员权限',
        status: 403,
      );

      await _api.setRole(_adminAccessToken, login: username, admin: true);
      final promoted = (await _api.listAccounts(
        _adminAccessToken,
      )).firstWhere((a) => a.username == username);
      expect(promoted.isAdmin, isTrue);
      expect(
        (await _api.listAccounts(userToken)).any((a) => a.username == username),
        isTrue,
      );

      await _api.setRole(_adminAccessToken, login: username, admin: false);
      final revoked = (await _api.listAccounts(
        _adminAccessToken,
      )).firstWhere((a) => a.username == username);
      expect(revoked.isAdmin, isFalse);
      await _expectApiError(
        () => _api.listAccounts(userToken),
        message: '需要管理员权限',
        status: 403,
      );
    });

    test('管理员不能修改自己的角色或删除自己（邮箱定位同样拦截）', () async {
      final username = _name('selfadmin');
      final email = '$_runId-selfadmin@test.local';
      await _register(username, email: email);
      await _api.setRole(_adminAccessToken, login: username, admin: true);

      final emailToken = await _api.login(username: email, password: 'secret1');
      await _expectApiError(
        () => _api.setRole(emailToken, login: email, admin: false),
        message: '不能修改自己的角色',
        status: 403,
      );
      await _expectApiError(
        () => _api.deleteAccount(emailToken, login: email),
        message: '不能删除当前账号',
        status: 403,
      );

      final accounts = await _api.listAccounts(_adminAccessToken);
      expect(accounts.any((a) => a.username == username && a.isAdmin), isTrue);
      await _api.deleteAccount(_adminAccessToken, login: username);
    });

    test('不能删除或撤销最后一个有效管理员', () async {
      if (_adminToken.isEmpty) {
        markTestSkipped(
          '需通过 scripts/run-studio-integrated-tests.sh 注入 QTCLOUD_TEST_ADMIN_TOKEN',
        );
        return;
      }
      final sharedHeaders = {'X-Admin-Token': _adminToken};

      // 清理其他管理员，保证系统中只剩种子管理员
      final listResponse = await _request(
        'GET',
        '/admin/users',
        headers: sharedHeaders,
      );
      expect(listResponse.statusCode, 200);
      final rows =
          jsonDecode(utf8.decode(listResponse.bodyBytes)) as List<dynamic>;
      for (final row in rows) {
        final map = row as Map<String, dynamic>;
        final username = map['username'] as String;
        final roleId = (map['role_id'] ?? '') as String;
        if (roleId == 'admin' && username != 'admin') {
          final deleted = await _request(
            'DELETE',
            _userPath(username),
            headers: sharedHeaders,
          );
          expect(deleted.statusCode, 204);
        }
      }

      final deleteResponse = await _request(
        'DELETE',
        _userPath('admin'),
        headers: sharedHeaders,
      );
      expect(deleteResponse.statusCode, 409);
      expect(deleteResponse.body, contains('cannot delete last admin'));

      final roleResponse = await _request(
        'PUT',
        _userPath('admin', 'role'),
        headers: sharedHeaders,
        body: {'role': ''},
      );
      expect(roleResponse.statusCode, 409);
      expect(roleResponse.body, contains('cannot remove last admin'));

      final accounts = await _api.listAccounts(_adminAccessToken);
      final admin = accounts.firstWhere((a) => a.username == 'admin');
      expect(admin.isAdmin, isTrue);
      expect(admin.isActive, isTrue);

      // 存在其他有效管理员时允许操作
      final extra = _name('extraadmin');
      await _register(extra);
      final grant = await _request(
        'PUT',
        _userPath(extra, 'role'),
        headers: sharedHeaders,
        body: {'role': 'admin'},
      );
      expect(grant.statusCode, 204);
      final deleteExtra = await _request(
        'DELETE',
        _userPath(extra),
        headers: sharedHeaders,
      );
      expect(deleteExtra.statusCode, 204);
    });
  });
}
