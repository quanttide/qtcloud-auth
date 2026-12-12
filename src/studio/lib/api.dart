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
        .timeout(const Duration(seconds: 90));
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
        .timeout(const Duration(seconds: 90));
    if (resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes)) as List<dynamic>;
    return rows
        .map((row) => Account.fromJson(row as Map<String, dynamic>))
        .toList();
  }

  String _errorMessage(http.Response resp) {
    if (resp.statusCode == 403) {
      return '需要管理员权限';
    }
    if (resp.statusCode >= 502 && resp.statusCode <= 504) {
      return '认证服务正在唤醒（首次访问约 1 分钟），请稍后重试';
    }
    try {
      final body = jsonDecode(utf8.decode(resp.bodyBytes));
      if (body is Map<String, dynamic>) {
        final err = body['error'];
        if (err is Map<String, dynamic> && err['message'] is String) {
          return err['message'] as String;
        }
        if (err is String) {
          return body['error_description'] as String? ?? err;
        }
      }
    } on FormatException {
      // 响应不是 JSON：退回状态码提示
    }
    return '请求失败（HTTP ${resp.statusCode}）';
  }
}
