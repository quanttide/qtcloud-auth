// 系统账号页：列出系统里的全部账号（账号、昵称、手机号、邮箱、角色、创建时间）。

import 'package:flutter/material.dart';

import '../api.dart';

class AccountsPage extends StatefulWidget {
  const AccountsPage({
    super.key,
    required this.api,
    required this.token,
    required this.onLogout,
  });

  final AuthApi api;
  final String token;
  final VoidCallback onLogout;

  @override
  State<AccountsPage> createState() => _AccountsPageState();
}

class _AccountsPageState extends State<AccountsPage> {
  bool _loading = true;
  String? _error;
  List<Account> _accounts = const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final accounts = await widget.api.listAccounts(widget.token);
      if (!mounted) return;
      setState(() => _accounts = accounts);
    } on AuthApiException catch (e) {
      if (!mounted) return;
      setState(() => _error = e.message);
    } catch (_) {
      if (!mounted) return;
      setState(() => _error = '加载账号失败，请检查网络');
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text('系统账号（${_accounts.length}）'),
        actions: [
          IconButton(
            onPressed: _loading ? null : _load,
            icon: const Icon(Icons.refresh),
            tooltip: '刷新',
          ),
          IconButton(
            onPressed: widget.onLogout,
            icon: const Icon(Icons.logout),
            tooltip: '退出',
          ),
        ],
      ),
      body: _body(context),
    );
  }

  Widget _body(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_error!),
            const SizedBox(height: 12),
            OutlinedButton(onPressed: _load, child: const Text('重试')),
          ],
        ),
      );
    }
    if (_accounts.isEmpty) {
      return const Center(child: Text('暂无账号'));
    }
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: DataTable(
        columns: const [
          DataColumn(label: Text('账号')),
          DataColumn(label: Text('昵称')),
          DataColumn(label: Text('手机号')),
          DataColumn(label: Text('邮箱')),
          DataColumn(label: Text('状态')),
          DataColumn(label: Text('角色')),
          DataColumn(label: Text('创建时间')),
        ],
        rows: [
          for (final account in _accounts)
            DataRow(
              cells: [
                DataCell(Text(account.username)),
                DataCell(Text(account.nickname)),
                DataCell(Text(account.phone)),
                DataCell(
                  Text(
                    account.email.isEmpty
                        ? '-'
                        : account.emailVerified
                            ? '${account.email}（已验证）'
                            : '${account.email}（未验证）',
                  ),
                ),
                DataCell(Text(account.isActive ? '启用' : '已停用')),
                DataCell(Text(account.isAdmin ? '管理员' : '普通用户')),
                DataCell(Text(account.createdAt)),
              ],
            ),
        ],
      ),
    );
  }
}
