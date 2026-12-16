import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_auth_studio/api.dart';

HttpAuthApi _api(MockClientHandler handler) =>
    HttpAuthApi(client: MockClient(handler), baseUrl: 'http://test.local');

Future<void> _expectError(
  Future<void> Function() action, {
  required String message,
  required int status,
}) async {
  try {
    await action();
    fail('应抛出 AuthApiException');
  } on AuthApiException catch (e) {
    expect(e.message, message);
    expect(e.status, status);
  }
}

void main() {
  group('HttpAuthApi 错误映射', () {
    test('列表 403 映射为需要管理员权限', () async {
      final api = _api(
        (_) async => http.Response('{"error":"forbidden"}', 403),
      );
      await _expectError(
        () => api.listAccounts('token'),
        message: '需要管理员权限',
        status: 403,
      );
    });

    test('自改角色 403 保留业务提示', () async {
      final api = _api(
        (_) async => http.Response('{"error":"cannot modify own role"}', 403),
      );
      await _expectError(
        () => api.setRole('token', login: 'admin', admin: false),
        message: '不能修改自己的角色',
        status: 403,
      );
    });

    test('最后管理员保护映射', () async {
      final roleApi = _api(
        (_) async => http.Response('{"error":"cannot remove last admin"}', 409),
      );
      await _expectError(
        () => roleApi.setRole('token', login: 'target', admin: false),
        message: '不能撤销最后一个管理员',
        status: 409,
      );

      final deleteApi = _api(
        (_) async => http.Response('{"error":"cannot delete last admin"}', 409),
      );
      await _expectError(
        () => deleteApi.deleteAccount('token', login: 'target'),
        message: '不能删除最后一个管理员',
        status: 409,
      );
    });

    test('自删保护映射', () async {
      final api = _api(
        (_) async => http.Response('{"error":"cannot delete self"}', 403),
      );
      await _expectError(
        () => api.deleteAccount('token', login: 'admin'),
        message: '不能删除当前账号',
        status: 403,
      );
    });

    test('用户名与邮箱冲突映射', () async {
      final usernameApi = _api(
        (_) async => http.Response('{"error":"username already taken"}', 409),
      );
      await _expectError(
        () =>
            usernameApi.setUsername('token', login: 'alice', username: 'taken'),
        message: '用户名已被占用',
        status: 409,
      );

      final emailApi = _api(
        (_) async => http.Response('{"error":"invalid email"}', 400),
      );
      await _expectError(
        () => emailApi.setEmail('token', login: 'alice', email: 'bad-email'),
        message: '邮箱格式不正确',
        status: 400,
      );
    });

    test('登录 5xx 标记唤醒并给出提示', () async {
      final api = _api((_) async => http.Response('gateway timeout', 504));
      try {
        await api.login(username: 'admin', password: 'x');
        fail('应抛出 AuthApiException');
      } on AuthApiException catch (e) {
        expect(e.waking, isTrue);
        expect(e.status, 504);
        expect(e.message, contains('认证服务正在唤醒'));
      }
    });

    test('登录 200 缺少访问令牌', () async {
      final api = _api((_) async => http.Response('{}', 200));
      await _expectError(
        () => api.login(username: 'admin', password: 'x'),
        message: '登录响应没有访问令牌',
        status: 0,
      );
    });
  });
}
