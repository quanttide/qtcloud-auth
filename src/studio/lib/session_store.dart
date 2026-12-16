// 登录令牌的会话存储：Web 走浏览器 sessionStorage，刷新保留、关标签失效；
// 非 Web 环境（组件测试）用内存实现。

import 'session_store_memory.dart'
    if (dart.library.js_interop) 'session_store_web.dart'
    as platform;

abstract interface class SessionStore {
  String? readToken();
  void writeToken(String token);
  void clearToken();
}

/// 内存会话存储：无持久化，用于非 Web 环境与测试，也可注入初始令牌模拟刷新恢复。
class MemorySessionStore implements SessionStore {
  MemorySessionStore([this._token]);

  String? _token;

  @override
  String? readToken() => _token;

  @override
  void writeToken(String token) {
    _token = token;
  }

  @override
  void clearToken() {
    _token = null;
  }
}

SessionStore createSessionStore() => platform.createSessionStore();
