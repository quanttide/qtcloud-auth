import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_auth_studio/account_query.dart';
import 'package:qtcloud_auth_studio/api.dart';

Account _account(
  String username, {
  String nickname = '',
  String phone = '',
  String email = '',
  bool emailVerified = false,
  bool isActive = true,
  String roleId = '',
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

List<String> _names(List<Account> accounts) =>
    accounts.map((a) => a.username).toList();

void main() {
  final fixtures = [
    _account(
      'admin_a',
      nickname: '主管理员',
      phone: '13900000001',
      email: 'admin-a@test.local',
      emailVerified: true,
      roleId: 'admin',
    ),
    _account(
      'alice',
      nickname: 'Alice',
      phone: '13900000002',
      email: 'alice@test.local',
      emailVerified: true,
    ),
    _account(
      'bob',
      nickname: 'Bob',
      phone: '13900000003',
      email: 'bob@test.local',
      isActive: false,
    ),
    _account('charlie', nickname: 'Charlie', phone: '13900000004'),
  ];

  group('filterAccounts', () {
    test('按账号搜索', () {
      expect(_names(filterAccounts(fixtures, query: 'alice')), ['alice']);
    });

    test('按昵称搜索', () {
      expect(_names(filterAccounts(fixtures, query: '主管理员')), ['admin_a']);
    });

    test('按手机号搜索', () {
      expect(_names(filterAccounts(fixtures, query: '13900000003')), ['bob']);
    });

    test('按邮箱搜索', () {
      expect(_names(filterAccounts(fixtures, query: 'alice@test.local')), [
        'alice',
      ]);
    });

    test('搜索去除首尾空白且不区分大小写', () {
      expect(_names(filterAccounts(fixtures, query: '  ALICE  ')), ['alice']);
    });

    test('组合三个筛选条件', () {
      expect(
        _names(
          filterAccounts(
            fixtures,
            query: 'alice',
            status: 'active',
            role: 'user',
          ),
        ),
        ['alice'],
      );
      expect(
        filterAccounts(
          fixtures,
          query: 'alice',
          status: 'disabled',
          role: 'user',
        ),
        isEmpty,
      );
    });

    test('状态与角色筛选', () {
      expect(_names(filterAccounts(fixtures, status: 'disabled')), ['bob']);
      expect(_names(filterAccounts(fixtures, role: 'admin')), ['admin_a']);
    });

    test('空邮箱不进入已验证或未验证筛选', () {
      expect(_names(filterAccounts(fixtures, email: 'verified')), [
        'admin_a',
        'alice',
      ]);
      expect(_names(filterAccounts(fixtures, email: 'unverified')), ['bob']);
    });

    test('无匹配返回空列表', () {
      expect(filterAccounts(fixtures, query: '不存在', status: 'active'), isEmpty);
    });
  });

  group('formatTimestamp', () {
    test('空值显示 -', () {
      expect(formatTimestamp(''), '-');
    });

    test('无法解析时保留原值', () {
      expect(formatTimestamp('not-a-date'), 'not-a-date');
    });

    test('RFC3339 转为本地 yyyy-MM-dd HH:mm', () {
      final local = DateTime.parse('2026-01-01T00:00:00Z').toLocal();
      String two(int n) => n.toString().padLeft(2, '0');
      final expected =
          '${local.year}-${two(local.month)}-${two(local.day)} '
          '${two(local.hour)}:${two(local.minute)}';
      expect(formatTimestamp('2026-01-01T00:00:00Z'), expected);
    });
  });

  test('displayText 空值显示 -', () {
    expect(displayText(''), '-');
    expect(displayText('alice'), 'alice');
  });
}
