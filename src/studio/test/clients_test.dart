import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_auth_studio/api.dart';
import 'package:qtcloud_auth_studio/clients_api.dart';
import 'package:qtcloud_auth_studio/pages/clients_page.dart';

class _FakeClientsApi implements ClientsApi {
  _FakeClientsApi({List<ServiceAccount>? clients, this.failWith})
    : clients = List.of(clients ?? const []);

  final List<ServiceAccount> clients;
  final AuthApiException? failWith;
  bool expired = false;
  int rotateCalls = 0;
  int toggleCalls = 0;

  @override
  Future<List<ServiceAccount>> listClients(String token) async {
    if (failWith != null) throw failWith!;
    return List.of(clients);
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
    final account = ServiceAccount(
      clientId: 'qtc_new',
      name: name,
      redirectUris: const [],
      scopes: scopes,
      audiences: audiences,
      grantTypes: grantTypes,
      isPublic: isPublic,
      disabled: false,
      createdAt: '2026-12-19T00:00:00Z',
    );
    clients.add(account);
    return CreatedServiceAccount(account: account, clientSecret: 'secret-once');
  }

  @override
  Future<void> setClientDisabled(
    String token, {
    required String clientId,
    required bool disabled,
  }) async {
    toggleCalls++;
    final i = clients.indexWhere((c) => c.clientId == clientId);
    if (i >= 0) {
      final c = clients[i];
      clients[i] = ServiceAccount(
        clientId: c.clientId,
        name: c.name,
        redirectUris: c.redirectUris,
        scopes: c.scopes,
        audiences: c.audiences,
        grantTypes: c.grantTypes,
        isPublic: c.isPublic,
        disabled: disabled,
        createdAt: c.createdAt,
      );
    }
  }

  @override
  Future<RotatedClientSecret> rotateSecret(
    String token, {
    required String clientId,
  }) async {
    rotateCalls++;
    return RotatedClientSecret(
      clientId: clientId,
      clientSecret: 'rotated-secret-once',
    );
  }
}

ServiceAccount _client({bool disabled = false}) => ServiceAccount(
  clientId: 'qtc_existing',
  name: 'qtclass-provider',
  redirectUris: const [],
  scopes: const ['pay:provider'],
  audiences: const ['qtcloud-pay'],
  grantTypes: const ['client_credentials'],
  isPublic: false,
  disabled: disabled,
  createdAt: '2026-12-19T00:00:00Z',
);

Widget _app(ClientsApi api, {VoidCallback? onExpired}) => MaterialApp(
  home: ClientsPage(
    api: api,
    token: 'admin-token',
    onLogout: () {},
    onSessionExpired: onExpired,
  ),
);

void main() {
  testWidgets('列表展示服务账号且不显示 secret', (tester) async {
    final api = _FakeClientsApi(clients: [_client()]);
    await tester.pumpWidget(_app(api));
    await tester.pumpAndSettle();

    expect(find.text('qtclass-provider'), findsOneWidget);
    expect(find.text('qtc_existing'), findsOneWidget);
    expect(find.text('pay:provider'), findsWidgets);
    expect(find.text('qtcloud-pay'), findsWidgets);
    expect(find.textContaining('client_secret'), findsNothing);
  });

  testWidgets('创建服务账号后一次性展示 secret，关闭后列表不再显示', (tester) async {
    final api = _FakeClientsApi();
    await tester.pumpWidget(_app(api));
    await tester.pumpAndSettle();

    await tester.tap(find.text('创建服务账号'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextFormField).at(0), 'pay-client');
    await tester.enterText(find.byType(TextFormField).at(2), 'pay:provider');
    await tester.enterText(find.byType(TextFormField).at(3), 'qtcloud-pay');
    await tester.tap(find.text('创建').last);
    await tester.pumpAndSettle();

    expect(find.text('服务账号已创建'), findsOneWidget);
    expect(find.text('secret-once'), findsOneWidget);
    expect(find.text('qtc_new'), findsOneWidget);

    await tester.tap(find.text('我已保存'));
    await tester.pumpAndSettle();
    expect(find.text('secret-once'), findsNothing);
    expect(find.text('pay-client'), findsOneWidget);
  });

  testWidgets('停用与轮换 secret 走确认并一次性展示', (tester) async {
    final api = _FakeClientsApi(clients: [_client()]);
    await tester.pumpWidget(_app(api));
    await tester.pumpAndSettle();

    await tester.tap(find.text('停用'));
    await tester.pumpAndSettle();
    expect(find.textContaining('停用“qtclass-provider”'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, '停用'));
    await tester.pumpAndSettle();
    expect(api.toggleCalls, 1);
    expect(find.text('启用'), findsOneWidget);

    await tester.tap(find.text('轮换 secret'));
    await tester.pumpAndSettle();
    expect(find.textContaining('旧 secret 立即失效'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, '轮换 secret'));
    await tester.pumpAndSettle();
    expect(api.rotateCalls, 1);
    expect(find.text('rotated-secret-once'), findsOneWidget);
  });

  testWidgets('401 回调会话过期', (tester) async {
    var expired = false;
    final api = _FakeClientsApi(
      failWith: const AuthApiException('unauthorized', 401),
    );
    await tester.pumpWidget(_app(api, onExpired: () => expired = true));
    await tester.pumpAndSettle();
    expect(expired, isTrue);
  });

  test('HttpClientsApi 映射 403 为需要管理员权限', () async {
    final api = HttpClientsApi(
      client: MockClient(
        (_) async => http.Response('{"error":"forbidden"}', 403),
      ),
      baseUrl: 'http://test.local',
    );
    await expectLater(
      api.listClients('token'),
      throwsA(
        isA<AuthApiException>()
            .having((e) => e.status, 'status', 403)
            .having((e) => e.message, 'message', '需要管理员权限'),
      ),
    );
  });
}
