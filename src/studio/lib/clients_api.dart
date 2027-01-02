// 服务账号（OAuth client）管理 API 客户端。
// 端点：GET/POST /admin/clients、PATCH /admin/clients/{id}、POST /admin/clients/{id}/rotate-secret。

import 'dart:convert';

import 'package:http/http.dart' as http;

import 'api.dart' show AuthApiException;

/// 服务账号（OAuth 客户端）视图，不含 secret。
class ServiceAccount {
  const ServiceAccount({
    required this.clientId,
    required this.name,
    required this.redirectUris,
    required this.scopes,
    required this.audiences,
    required this.grantTypes,
    required this.isPublic,
    required this.disabled,
    required this.createdAt,
  });

  final String clientId;
  final String name;
  final List<String> redirectUris;
  final List<String> scopes;
  final List<String> audiences;
  final List<String> grantTypes;
  final bool isPublic;
  final bool disabled;
  final String createdAt;

  factory ServiceAccount.fromJson(Map<String, dynamic> json) {
    List<String> strings(String key) =>
        ((json[key] as List?) ?? const []).map((e) => '$e').toList();
    return ServiceAccount(
      clientId: (json['client_id'] ?? '') as String,
      name: (json['name'] ?? '') as String,
      redirectUris: strings('redirect_uris'),
      scopes: strings('scopes'),
      audiences: strings('audiences'),
      grantTypes: strings('grant_types'),
      isPublic: (json['public'] ?? false) as bool,
      disabled: (json['disabled'] ?? false) as bool,
      createdAt: (json['created_at'] ?? '').toString(),
    );
  }
}

/// 创建服务账号的结果：视图 + 一次性明文 secret。
class CreatedServiceAccount {
  const CreatedServiceAccount({
    required this.account,
    required this.clientSecret,
  });

  final ServiceAccount account;
  final String clientSecret;
}

/// 轮换 secret 的结果。
class RotatedClientSecret {
  const RotatedClientSecret({
    required this.clientId,
    required this.clientSecret,
  });

  final String clientId;
  final String clientSecret;
}

/// 服务账号管理 API。
abstract class ClientsApi {
  Future<List<ServiceAccount>> listClients(String token);

  Future<CreatedServiceAccount> createClient(
    String token, {
    required String name,
    required List<String> grantTypes,
    required List<String> scopes,
    required List<String> audiences,
    required bool isPublic,
  });

  Future<void> setClientDisabled(
    String token, {
    required String clientId,
    required bool disabled,
  });

  Future<RotatedClientSecret> rotateSecret(
    String token, {
    required String clientId,
  });
}

class HttpClientsApi implements ClientsApi {
  HttpClientsApi({http.Client? client, String? baseUrl})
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
  Future<List<ServiceAccount>> listClients(String token) async {
    final resp = await _client
        .get(Uri.parse('$baseUrl/admin/clients'), headers: _authHeaders(token))
        .timeout(_timeout);
    if (resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final body =
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
    return ((body['clients'] as List?) ?? const [])
        .map((e) => ServiceAccount.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<CreatedServiceAccount> createClient(
    String token, {
    required String name,
    required List<String> grantTypes,
    required List<String> scopes,
    required List<String> audiences,
    required bool isPublic,
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/admin/clients'),
          headers: _jsonHeaders(token),
          body: jsonEncode({
            'name': name,
            'grant_types': grantTypes,
            'scopes': scopes,
            'audiences': audiences,
            'public': isPublic,
          }),
        )
        .timeout(_timeout);
    if (resp.statusCode != 201 && resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final body =
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
    return CreatedServiceAccount(
      account: ServiceAccount.fromJson(body),
      clientSecret: (body['client_secret'] ?? '') as String,
    );
  }

  @override
  Future<void> setClientDisabled(
    String token, {
    required String clientId,
    required bool disabled,
  }) async {
    final resp = await _client
        .patch(
          Uri.parse('$baseUrl/admin/clients/${Uri.encodeComponent(clientId)}'),
          headers: _jsonHeaders(token),
          body: jsonEncode({'disabled': disabled}),
        )
        .timeout(_timeout);
    if (resp.statusCode != 204 && resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
  }

  @override
  Future<RotatedClientSecret> rotateSecret(
    String token, {
    required String clientId,
  }) async {
    final resp = await _client
        .post(
          Uri.parse(
            '$baseUrl/admin/clients/${Uri.encodeComponent(clientId)}/rotate-secret',
          ),
          headers: _authHeaders(token),
        )
        .timeout(_timeout);
    if (resp.statusCode != 200) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final body =
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
    return RotatedClientSecret(
      clientId: (body['client_id'] ?? clientId) as String,
      clientSecret: (body['client_secret'] ?? '') as String,
    );
  }

  Map<String, String> _authHeaders(String token) => {
    'Authorization': 'Bearer $token',
  };

  Map<String, String> _jsonHeaders(String token) => {
    'Authorization': 'Bearer $token',
    'Content-Type': 'application/json',
  };

  String _errorMessage(http.Response resp) {
    if (resp.statusCode >= 502 && resp.statusCode <= 504) {
      return '认证服务正在唤醒（首次访问约 1 分钟），请稍后重试';
    }
    String? code;
    try {
      final body = jsonDecode(utf8.decode(resp.bodyBytes));
      if (body is Map<String, dynamic>) {
        final err = body['error'];
        if (err is String) code = err;
        if (body['error_description'] is String) {
          return body['error_description'] as String;
        }
        if (body['message'] is String) return body['message'] as String;
      }
    } on FormatException {
      // 非 JSON 响应退回状态码
    }
    if (code == 'forbidden' || resp.statusCode == 403) {
      return '需要管理员权限';
    }
    if (code == 'invalid_request') {
      return '请求参数不合法';
    }
    if (code == 'not_found') {
      return '服务账号不存在';
    }
    if (code != null && code.isNotEmpty) {
      return code;
    }
    return '请求失败（HTTP ${resp.statusCode}）';
  }
}
