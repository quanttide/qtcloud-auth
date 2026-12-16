// 后端 API 客户端：登录拿 JWT，再用 JWT 调运维端点列账号。
// 基址由 --dart-define=QTCLOUD_AUTH_BASE_URL 注入，缺省本地联调地址。

import 'dart:convert';

import 'package:http/http.dart' as http;

/// 系统里的一个账号（不含口令散列，后端列表视图已剔除）。
class Account {
  const Account({
    required this.id,
    required this.username,
    required this.nickname,
    required this.phone,
    required this.email,
    required this.emailVerified,
    required this.phoneVerified,
    required this.roleId,
    required this.isActive,
    required this.createdAt,
    required this.updatedAt,
  });

  final String id;
  final String username;
  final String nickname;
  final String phone;
  final String email;
  final bool emailVerified;
  final bool phoneVerified;
  final String roleId;

  /// 账号是否可用：false 为已停用，停用后登录与已有令牌一律被拒。
  final bool isActive;
  final String createdAt;
  final String updatedAt;

  /// 管理员角色（后端内置角色 ID 为 admin）。
  bool get isAdmin => roleId == 'admin';

  factory Account.fromJson(Map<String, dynamic> json) {
    return Account(
      id: (json['id'] ?? '') as String,
      username: (json['username'] ?? '') as String,
      nickname: (json['nickname'] ?? '') as String,
      phone: (json['phone'] ?? '') as String,
      email: (json['email'] ?? '') as String,
      emailVerified: (json['email_verified'] ?? false) as bool,
      phoneVerified: (json['phone_verified'] ?? false) as bool,
      roleId: (json['role_id'] ?? '') as String,
      isActive: (json['is_active'] ?? true) as bool,
      createdAt: (json['created_at'] ?? '') as String,
      updatedAt: (json['updated_at'] ?? '') as String,
    );
  }
}

/// 当前登录账号（用于管理后台判断自身账号，避免自锁操作）。
class CurrentUser {
  const CurrentUser({required this.username, required this.roleId});

  final String username;
  final String roleId;

  bool get isAdmin => roleId == 'admin';

  factory CurrentUser.fromJson(Map<String, dynamic> json) {
    return CurrentUser(
      username: (json['username'] ?? '') as String,
      roleId: (json['role'] ?? '') as String,
    );
  }
}

/// API 异常：带状态码，便于区分「无权限」与「服务未知」。
class AuthApiException implements Exception {
  const AuthApiException(this.message, [this.status = 0]);

  final String message;
  final int status;

  /// 网关 5xx：多半是数据库冷启动唤醒中。
  bool get waking => status >= 502 && status <= 504;

  @override
  String toString() => message;
}

abstract class AuthApi {
  /// 账号口令登录，返回访问令牌。
  Future<String> login({required String username, required String password});

  /// 列出全部账号（需管理员令牌）。
  Future<List<Account>> listAccounts(String token);

  /// 读取当前登录账号，用于自我保护判断。
  Future<CurrentUser> getCurrentUser(String token);

  /// 设置或撤销管理员角色。
  Future<void> setRole(
    String token, {
    required String login,
    required bool admin,
  });

  /// 修改用户名。
  Future<void> setUsername(
    String token, {
    required String login,
    required String username,
  });

  /// 修改邮箱（空字符串表示清空）。
  Future<void> setEmail(
    String token, {
    required String login,
    required String email,
  });

  /// 删除账号。
  Future<void> deleteAccount(String token, {required String login});
}

class HttpAuthApi implements AuthApi {
  HttpAuthApi({http.Client? client, String? baseUrl})
    : _client = client ?? http.Client(),
      baseUrl =
          baseUrl ??
          const String.fromEnvironment(
            'QTCLOUD_AUTH_BASE_URL',
            defaultValue: 'http://localhost:8080',
          );

  final http.Client _client;
  final String baseUrl;

  static const _timeout = Duration(seconds: 90);

  @override
  Future<String> login({
    required String username,
    required String password,
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/oauth/token'),
          headers: {'Content-Type': 'application/x-www-form-urlencoded'},
          body: {
            'grant_type': 'password',
            'username': username,
            'password': password,
          },
        )
        .timeout(_timeout);
    if (resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final body = jsonDecode(resp.body) as Map<String, dynamic>;
    final token = (body['access_token'] ?? '') as String;
    if (token.isEmpty) {
      throw const AuthApiException('登录响应没有访问令牌');
    }
    return token;
  }

  @override
  Future<List<Account>> listAccounts(String token) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/admin/users'),
          headers: {'Authorization': 'Bearer $token'},
        )
        .timeout(_timeout);
    if (resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes)) as List<dynamic>;
    return rows
        .map((row) => Account.fromJson(row as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<CurrentUser> getCurrentUser(String token) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/userinfo'),
          headers: {'Authorization': 'Bearer $token'},
        )
        .timeout(_timeout);
    if (resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final body =
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
    return CurrentUser.fromJson(body);
  }

  @override
  Future<void> setRole(
    String token, {
    required String login,
    required bool admin,
  }) async {
    final resp = await _client
        .put(
          _adminUri(login, 'role'),
          headers: _adminJsonHeaders(token),
          body: jsonEncode({'role': admin ? 'admin' : ''}),
        )
        .timeout(_timeout);
    _expectNoContent(
      resp,
      codeMessages: {
        'cannot modify own role': '不能修改自己的角色',
        'cannot remove last admin': '不能撤销最后一个管理员',
        'role not found': '角色不存在',
        'user not found': '账号不存在',
      },
    );
  }

  @override
  Future<void> setUsername(
    String token, {
    required String login,
    required String username,
  }) async {
    final resp = await _client
        .put(
          _adminUri(login, 'username'),
          headers: _adminJsonHeaders(token),
          body: jsonEncode({'username': username}),
        )
        .timeout(_timeout);
    _expectNoContent(
      resp,
      codeMessages: {
        'username must be 3-64 characters': '用户名需为 3–64 个字符',
        'username already taken': '用户名已被占用',
        'user not found': '账号不存在',
      },
    );
  }

  @override
  Future<void> setEmail(
    String token, {
    required String login,
    required String email,
  }) async {
    final resp = await _client
        .put(
          _adminUri(login, 'email'),
          headers: _adminJsonHeaders(token),
          body: jsonEncode({'email': email}),
        )
        .timeout(_timeout);
    _expectNoContent(
      resp,
      codeMessages: {
        'invalid email': '邮箱格式不正确',
        'email already taken': '邮箱已被占用',
        'user not found': '账号不存在',
      },
    );
  }

  @override
  Future<void> deleteAccount(String token, {required String login}) async {
    final resp = await _client
        .delete(_adminUri(login), headers: {'Authorization': 'Bearer $token'})
        .timeout(_timeout);
    _expectNoContent(
      resp,
      codeMessages: {
        'cannot delete self': '不能删除当前账号',
        'cannot delete last admin': '不能删除最后一个管理员',
        'user not found': '账号不存在',
      },
    );
  }

  Uri _adminUri(String login, [String? action]) {
    final suffix = action == null ? '' : '/$action';
    return Uri.parse(
      '$baseUrl/admin/users/${Uri.encodeComponent(login)}$suffix',
    );
  }

  Map<String, String> _adminJsonHeaders(String token) => {
    'Authorization': 'Bearer $token',
    'Content-Type': 'application/json',
  };

  void _expectNoContent(
    http.Response resp, {
    Map<String, String> codeMessages = const {},
  }) {
    if (resp.statusCode != 204 && resp.statusCode != 200) {
      throw AuthApiException(
        _errorMessage(resp, codeMessages: codeMessages),
        resp.statusCode,
      );
    }
  }

  String _errorMessage(
    http.Response resp, {
    Map<String, String> codeMessages = const {},
  }) {
    if (resp.statusCode >= 502 && resp.statusCode <= 504) {
      return '认证服务正在唤醒（首次访问约 1 分钟），请稍后重试';
    }
    String? code;
    String? description;
    try {
      final body = jsonDecode(utf8.decode(resp.bodyBytes));
      if (body is Map<String, dynamic>) {
        final err = body['error'];
        if (err is Map<String, dynamic> && err['message'] is String) {
          code = err['message'] as String;
        } else if (err is String) {
          code = err;
          if (body['error_description'] is String) {
            description = body['error_description'] as String;
          }
        }
      }
    } on FormatException {
      // 响应不是 JSON：退回状态码提示
    }
    if (code != null && codeMessages.containsKey(code)) {
      return codeMessages[code]!;
    }
    if (resp.statusCode == 403) {
      return '需要管理员权限';
    }
    if (description != null) {
      return description;
    }
    if (code != null) {
      return code;
    }
    return '请求失败（HTTP ${resp.statusCode}）';
  }
}
