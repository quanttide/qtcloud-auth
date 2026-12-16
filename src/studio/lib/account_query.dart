import 'api.dart';

/// 空值统一显示为 `-`。
String displayText(String value) => value.isEmpty ? '-' : value;

/// RFC3339 时间转为本地 `yyyy-MM-dd HH:mm`；无法解析时保留原值。
String formatTimestamp(String raw) {
  if (raw.isEmpty) return '-';
  final parsed = DateTime.tryParse(raw);
  if (parsed == null) return raw;
  final local = parsed.toLocal();
  String two(int n) => n.toString().padLeft(2, '0');
  return '${local.year}-${two(local.month)}-${two(local.day)} '
      '${two(local.hour)}:${two(local.minute)}';
}

/// 前端搜索与筛选：搜索账号、昵称、手机号、邮箱（去除首尾空白、不区分大小写），
/// 再按状态、角色、邮箱验证组合过滤。邮箱验证筛选只统计邮箱非空的账号。
List<Account> filterAccounts(
  List<Account> accounts, {
  String query = '',
  String status = 'all',
  String role = 'all',
  String email = 'all',
}) {
  final normalizedQuery = query.trim().toLowerCase();
  return accounts.where((account) {
    if (normalizedQuery.isNotEmpty) {
      final fields = [
        account.username,
        account.nickname,
        account.phone,
        account.email,
      ];
      if (!fields.any(
        (field) => field.toLowerCase().contains(normalizedQuery),
      )) {
        return false;
      }
    }
    if (status == 'active' && !account.isActive) return false;
    if (status == 'disabled' && account.isActive) return false;
    if (role == 'admin' && !account.isAdmin) return false;
    if (role == 'user' && account.isAdmin) return false;
    if (email == 'verified' &&
        (account.email.isEmpty || !account.emailVerified)) {
      return false;
    }
    if (email == 'unverified' &&
        (account.email.isEmpty || account.emailVerified)) {
      return false;
    }
    return true;
  }).toList();
}
