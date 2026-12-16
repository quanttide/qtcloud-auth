import 'package:web/web.dart' as web;

import 'session_store.dart';

const _tokenKey = 'qtcloud_auth_studio_token';

SessionStore createSessionStore() => _WebSessionStore();

class _WebSessionStore implements SessionStore {
  @override
  String? readToken() {
    final value = web.window.sessionStorage.getItem(_tokenKey);
    if (value == null || value.isEmpty) return null;
    return value;
  }

  @override
  void writeToken(String token) {
    web.window.sessionStorage.setItem(_tokenKey, token);
  }

  @override
  void clearToken() {
    web.window.sessionStorage.removeItem(_tokenKey);
  }
}
