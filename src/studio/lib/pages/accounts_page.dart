// 系统账号页：列出系统里的全部账号（账号与昵称、手机号、邮箱、状态、角色、创建时间）。

import 'package:flutter/material.dart';

import '../api.dart';
import '../theme.dart';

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
  CurrentUser? _currentUser;
  final _searchController = TextEditingController();
  String _query = '';
  String _statusFilter = 'all';
  String _roleFilter = 'all';
  String _emailFilter = 'all';

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final accounts = await widget.api.listAccounts(widget.token);
      final currentUser = await widget.api.getCurrentUser(widget.token);
      if (!mounted) return;
      setState(() {
        _accounts = accounts;
        _currentUser = currentUser;
      });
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

  List<Account> get _filteredAccounts {
    final query = _query.trim().toLowerCase();
    return _accounts.where((account) {
      if (query.isNotEmpty) {
        final fields = [
          account.username,
          account.nickname,
          account.phone,
          account.email,
        ];
        if (!fields.any((field) => field.toLowerCase().contains(query))) {
          return false;
        }
      }
      if (_statusFilter == 'active' && !account.isActive) return false;
      if (_statusFilter == 'disabled' && account.isActive) return false;
      if (_roleFilter == 'admin' && !account.isAdmin) return false;
      if (_roleFilter == 'user' && account.isAdmin) return false;
      if (_emailFilter == 'verified') {
        if (account.email.isEmpty || !account.emailVerified) return false;
      }
      if (_emailFilter == 'unverified') {
        if (account.email.isEmpty || account.emailVerified) return false;
      }
      return true;
    }).toList();
  }

  bool get _hasActiveFilter =>
      _query.trim().isNotEmpty ||
      _statusFilter != 'all' ||
      _roleFilter != 'all' ||
      _emailFilter != 'all';

  void _clearFilters() {
    _searchController.clear();
    setState(() {
      _query = '';
      _statusFilter = 'all';
      _roleFilter = 'all';
      _emailFilter = 'all';
    });
  }

  void _clearSearch() {
    _searchController.clear();
    setState(() => _query = '');
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('系统账号（${_accounts.length}）'),
            const SizedBox(width: 8),
            const _Badge(
              label: '账号管理',
              background: AppColors.accentSoft,
              foreground: AppColors.accentStrong,
              compact: true,
            ),
          ],
        ),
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
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const Padding(
            padding: EdgeInsets.fromLTRB(20, 16, 20, 0),
            child: Text(
              '查看系统内全部账号的基本信息与状态；可调整角色、修改用户名与邮箱或删除账号。',
              style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
            ),
          ),
          Expanded(child: _body(context)),
        ],
      ),
    );
  }

  Widget _body(BuildContext context) {
    if (_loading) {
      return const Center(
        child: CircularProgressIndicator(color: AppColors.accent),
      );
    }
    if (_error != null) {
      return Center(
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          margin: const EdgeInsets.all(24),
          padding: const EdgeInsets.all(20),
          decoration: BoxDecoration(
            color: AppColors.card,
            borderRadius: BorderRadius.circular(kRadius),
            border: Border.all(color: AppColors.line),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                _error!,
                textAlign: TextAlign.center,
                style: const TextStyle(color: AppColors.danger, fontSize: 14),
              ),
              const SizedBox(height: 12),
              OutlinedButton(onPressed: _load, child: const Text('重试')),
            ],
          ),
        ),
      );
    }
    if (_accounts.isEmpty) {
      return const Center(
        child: Text(
          '暂无账号',
          style: TextStyle(fontSize: 14, color: AppColors.inkSoft),
        ),
      );
    }
    final filtered = _filteredAccounts;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _toolbar(),
        Expanded(
          child: filtered.isEmpty ? _emptyResult() : _table(context, filtered),
        ),
      ],
    );
  }

  Widget _toolbar() {
    return LayoutBuilder(
      builder: (context, constraints) {
        final available = constraints.maxWidth - 32;
        final searchWidth = available < 320 ? available : 320.0;
        return Padding(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 0),
          child: Wrap(
            spacing: 12,
            runSpacing: 12,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              SizedBox(
                width: searchWidth,
                child: TextField(
                  controller: _searchController,
                  onChanged: (value) => setState(() => _query = value),
                  decoration: InputDecoration(
                    hintText: '搜索账号、昵称、手机号或邮箱',
                    hintStyle: const TextStyle(
                      fontSize: 13,
                      color: AppColors.inkFaint,
                    ),
                    prefixIcon: const Icon(
                      Icons.search,
                      size: 20,
                      color: AppColors.inkSoft,
                    ),
                    suffixIcon: _query.isEmpty
                        ? null
                        : IconButton(
                            onPressed: _clearSearch,
                            icon: const Icon(Icons.close, size: 18),
                            tooltip: '清除搜索',
                          ),
                    isDense: true,
                    contentPadding: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 12,
                    ),
                  ),
                ),
              ),
              _FilterSelect(
                label: '状态',
                value: _statusFilter,
                options: const {'all': '全部', 'active': '启用', 'disabled': '已停用'},
                onChanged: (value) => setState(() => _statusFilter = value),
              ),
              _FilterSelect(
                label: '角色',
                value: _roleFilter,
                options: const {'all': '全部', 'admin': '管理员', 'user': '普通用户'},
                onChanged: (value) => setState(() => _roleFilter = value),
              ),
              _FilterSelect(
                label: '邮箱验证',
                value: _emailFilter,
                options: const {
                  'all': '全部',
                  'verified': '已验证',
                  'unverified': '未验证',
                },
                onChanged: (value) => setState(() => _emailFilter = value),
              ),
              if (_hasActiveFilter)
                TextButton(onPressed: _clearFilters, child: const Text('清除筛选')),
              if (_hasActiveFilter)
                Text(
                  '筛选结果 ${_filteredAccounts.length} / ${_accounts.length}',
                  style: const TextStyle(
                    fontSize: 12,
                    color: AppColors.inkSoft,
                  ),
                ),
            ],
          ),
        );
      },
    );
  }

  Widget _emptyResult() {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const Text(
            '没有匹配的账号',
            style: TextStyle(fontSize: 14, color: AppColors.inkSoft),
          ),
          const SizedBox(height: 8),
          TextButton(onPressed: _clearFilters, child: const Text('清除筛选')),
        ],
      ),
    );
  }

  Widget _table(BuildContext context, List<Account> accounts) {
    return LayoutBuilder(
      builder: (context, constraints) {
        return SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: ConstrainedBox(
              constraints: BoxConstraints(minWidth: constraints.maxWidth - 32),
              child: Container(
                clipBehavior: Clip.antiAlias,
                decoration: BoxDecoration(
                  color: AppColors.card,
                  borderRadius: BorderRadius.circular(kRadius),
                  border: Border.all(color: AppColors.line),
                ),
                child: DataTable(
                  headingRowColor: const WidgetStatePropertyAll(
                    AppColors.background,
                  ),
                  headingTextStyle: const TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: AppColors.inkSoft,
                  ),
                  headingRowHeight: 44,
                  dataRowMinHeight: 64,
                  dataRowMaxHeight: 72,
                  horizontalMargin: 16,
                  columnSpacing: 24,
                  dividerThickness: 0.6,
                  columns: const [
                    DataColumn(label: Text('账号')),
                    DataColumn(label: Text('手机号')),
                    DataColumn(label: Text('邮箱')),
                    DataColumn(label: Text('状态')),
                    DataColumn(label: Text('角色')),
                    DataColumn(label: Text('创建时间')),
                    DataColumn(label: Text('操作')),
                  ],
                  rows: [
                    for (final account in accounts)
                      DataRow(
                        cells: [
                          DataCell(_identityCell(account)),
                          DataCell(_plainText(account.phone)),
                          DataCell(_emailCell(account)),
                          DataCell(_statusBadge(account)),
                          DataCell(_roleCell(account)),
                          DataCell(
                            Text(
                              _formatTimestamp(account.createdAt),
                              style: const TextStyle(
                                fontSize: 13,
                                color: AppColors.inkSoft,
                              ),
                            ),
                          ),
                          DataCell(_actionsCell(account)),
                        ],
                      ),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _actionsCell(Account account) {
    final isSelf = _currentUser?.username == account.username;
    return PopupMenuButton<String>(
      tooltip: '账号操作',
      icon: const Icon(Icons.more_horiz, size: 20, color: AppColors.inkSoft),
      onSelected: (action) {
        switch (action) {
          case 'role':
            _confirmSetRole(account, admin: !account.isAdmin);
            break;
          case 'username':
            _editUsername(account);
            break;
          case 'email':
            _editEmail(account);
            break;
          case 'delete':
            _confirmDelete(account);
            break;
        }
      },
      itemBuilder: (context) => [
        const PopupMenuItem<String>(
          enabled: false,
          height: 28,
          child: Text(
            '账号维护',
            style: TextStyle(fontSize: 11, color: AppColors.inkFaint),
          ),
        ),
        PopupMenuItem(
          value: 'role',
          enabled: !isSelf,
          child: Text(
            isSelf ? '不能修改自己的角色' : (account.isAdmin ? '撤销管理员' : '设为管理员'),
          ),
        ),
        const PopupMenuItem(value: 'username', child: Text('修改用户名')),
        const PopupMenuItem(value: 'email', child: Text('修改邮箱')),
        const PopupMenuDivider(),
        const PopupMenuItem<String>(
          enabled: false,
          height: 28,
          child: Text(
            '危险操作',
            style: TextStyle(fontSize: 11, color: AppColors.inkFaint),
          ),
        ),
        PopupMenuItem(
          value: 'delete',
          enabled: !isSelf,
          child: Text(
            isSelf ? '不能删除当前账号' : '删除账号',
            style: TextStyle(
              color: isSelf ? AppColors.inkFaint : AppColors.danger,
            ),
          ),
        ),
      ],
    );
  }

  Future<void> _confirmSetRole(Account account, {required bool admin}) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(admin ? '设为管理员' : '撤销管理员角色'),
        content: Text(
          admin
              ? '将「${account.username}」设为管理员后，该账号将获得量潮身份云管理后台的访问权限，可管理全部账号。确定继续吗？'
              : '撤销后，该账号将失去量潮身份云管理后台的访问权限。确定继续吗？',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('取消'),
          ),
          FilledButton(
            style: admin
                ? null
                : FilledButton.styleFrom(
                    backgroundColor: AppColors.danger,
                    foregroundColor: Colors.white,
                  ),
            onPressed: () => Navigator.pop(context, true),
            child: Text(admin ? '设为管理员' : '撤销角色'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await widget.api.setRole(
        widget.token,
        login: account.username,
        admin: admin,
      );
      if (!mounted) return;
      _showMessage(
        admin
            ? '已将「${account.username}」设为管理员'
            : '已撤销「${account.username}」的管理员角色',
      );
      await _load();
    } on AuthApiException catch (e) {
      if (mounted) _showMessage(e.message, isError: true);
    } catch (_) {
      if (mounted) _showMessage('操作失败，请检查网络', isError: true);
    }
  }

  Future<void> _editUsername(Account account) async {
    final changed = await showDialog<bool>(
      context: context,
      builder: (context) => _TextEditDialog(
        title: '修改用户名',
        message:
            '修改后用户 ID 不变，旧用户名立即失效，用户下次登录需要使用新用户名；新用户名不得与其他账号的用户名、邮箱或手机号冲突。',
        label: '用户名',
        initialValue: account.username,
        confirmLabel: '保存',
        validator: (value) {
          if (value.isEmpty) return '用户名不能为空';
          if (value.length < 3 || value.length > 64) return '用户名需为 3–64 个字符';
          return null;
        },
        onSubmit: (value) => widget.api.setUsername(
          widget.token,
          login: account.username,
          username: value,
        ),
      ),
    );
    if (changed == true && mounted) {
      _showMessage('用户名已更新');
      await _load();
    }
  }

  Future<void> _editEmail(Account account) async {
    final changed = await showDialog<bool>(
      context: context,
      builder: (context) => _TextEditDialog(
        title: '修改邮箱',
        message: '邮箱同时是登录凭证，修改后旧邮箱失效并重置为未验证；留空表示清空邮箱。',
        label: '邮箱',
        initialValue: account.email,
        confirmLabel: '保存',
        keyboardType: TextInputType.emailAddress,
        validator: (value) {
          if (value.isEmpty) return null;
          if (!RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(value)) {
            return '邮箱格式不正确';
          }
          return null;
        },
        onSubmit: (value) => widget.api.setEmail(
          widget.token,
          login: account.username,
          email: value,
        ),
      ),
    );
    if (changed == true && mounted) {
      _showMessage('邮箱已更新');
      await _load();
    }
  }

  Future<void> _confirmDelete(Account account) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text('删除账号「${account.username}」？'),
        content: const Text('删除后该账号立即无法登录，已有令牌一并失效，且无法恢复。'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('取消'),
          ),
          FilledButton(
            style: FilledButton.styleFrom(
              backgroundColor: AppColors.danger,
              foregroundColor: Colors.white,
            ),
            onPressed: () => Navigator.pop(context, true),
            child: const Text('删除账号'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await widget.api.deleteAccount(widget.token, login: account.username);
      if (!mounted) return;
      _showMessage('已删除账号「${account.username}」');
      await _load();
    } on AuthApiException catch (e) {
      if (mounted) _showMessage(e.message, isError: true);
    } catch (_) {
      if (mounted) _showMessage('操作失败，请检查网络', isError: true);
    }
  }

  void _showMessage(String message, {bool isError = false}) {
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(message),
        backgroundColor: isError ? AppColors.danger : AppColors.ink,
      ),
    );
  }
}

Widget _identityCell(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(vertical: 8),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          _displayText(account.username),
          style: const TextStyle(
            fontSize: 14,
            fontWeight: FontWeight.w600,
            color: AppColors.ink,
          ),
        ),
        const SizedBox(height: 2),
        Text(
          _displayText(account.nickname),
          style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
        ),
      ],
    ),
  );
}

Widget _emailCell(Account account) {
  if (account.email.isEmpty) {
    return _plainText('');
  }
  return Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    mainAxisSize: MainAxisSize.min,
    children: [
      Text(
        account.email,
        style: const TextStyle(fontSize: 13, color: AppColors.ink),
      ),
      const SizedBox(height: 4),
      _Badge(
        label: account.emailVerified ? '已验证' : '未验证',
        background: account.emailVerified
            ? AppColors.neutralSoft
            : AppColors.warnSoft,
        foreground: account.emailVerified ? AppColors.inkSoft : AppColors.warn,
        compact: true,
      ),
    ],
  );
}

Widget _statusBadge(Account account) {
  return _Badge(
    label: account.isActive ? '启用' : '已停用',
    background: account.isActive
        ? AppColors.successSoft
        : AppColors.neutralSoft,
    foreground: account.isActive ? AppColors.success : AppColors.inkSoft,
  );
}

Widget _roleCell(Account account) {
  if (account.isAdmin) {
    return const _Badge(
      label: '管理员',
      background: AppColors.accentSoft,
      foreground: AppColors.accentStrong,
    );
  }
  return const Text(
    '普通用户',
    style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
  );
}

Widget _plainText(String value) {
  return Text(
    _displayText(value),
    style: const TextStyle(fontSize: 13, color: AppColors.ink),
  );
}

String _displayText(String value) => value.isEmpty ? '-' : value;

String _formatTimestamp(String raw) {
  if (raw.isEmpty) return '-';
  final parsed = DateTime.tryParse(raw);
  if (parsed == null) return raw;
  final local = parsed.toLocal();
  String two(int n) => n.toString().padLeft(2, '0');
  return '${local.year}-${two(local.month)}-${two(local.day)} '
      '${two(local.hour)}:${two(local.minute)}';
}

class _FilterSelect extends StatelessWidget {
  const _FilterSelect({
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
  });

  final String label;
  final String value;
  final Map<String, String> options;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 44,
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: AppColors.card,
        borderRadius: BorderRadius.circular(kRadiusSm),
        border: Border.all(color: AppColors.lineStrong),
      ),
      child: DropdownButtonHideUnderline(
        child: DropdownButton<String>(
          value: value,
          isDense: true,
          icon: const Icon(
            Icons.expand_more,
            size: 18,
            color: AppColors.inkSoft,
          ),
          style: const TextStyle(fontSize: 13, color: AppColors.ink),
          dropdownColor: AppColors.card,
          items: [
            for (final entry in options.entries)
              DropdownMenuItem(
                value: entry.key,
                child: Text('$label：${entry.value}'),
              ),
          ],
          onChanged: (next) {
            if (next != null) onChanged(next);
          },
        ),
      ),
    );
  }
}

class _TextEditDialog extends StatefulWidget {
  const _TextEditDialog({
    required this.title,
    required this.message,
    required this.label,
    required this.initialValue,
    required this.confirmLabel,
    required this.validator,
    required this.onSubmit,
    this.keyboardType,
  });

  final String title;
  final String message;
  final String label;
  final String initialValue;
  final String confirmLabel;
  final String? Function(String value) validator;
  final Future<void> Function(String value) onSubmit;
  final TextInputType? keyboardType;

  @override
  State<_TextEditDialog> createState() => _TextEditDialogState();
}

class _TextEditDialogState extends State<_TextEditDialog> {
  late final TextEditingController _controller = TextEditingController(
    text: widget.initialValue,
  );
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final value = _controller.text.trim();
    final validationError = widget.validator(value);
    if (validationError != null) {
      setState(() => _error = validationError);
      return;
    }
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.onSubmit(value);
      if (!mounted) return;
      Navigator.pop(context, true);
    } on AuthApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _submitting = false;
        _error = e.message;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _submitting = false;
        _error = '操作失败，请检查网络';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.title),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              widget.message,
              style: const TextStyle(
                fontSize: 13,
                color: AppColors.inkSoft,
                height: 1.5,
              ),
            ),
            const SizedBox(height: 16),
            TextField(
              controller: _controller,
              autofocus: true,
              enabled: !_submitting,
              keyboardType: widget.keyboardType,
              onSubmitted: (_) => _submitting ? null : _submit(),
              decoration: InputDecoration(labelText: widget.label),
            ),
            if (_error != null) ...[
              const SizedBox(height: 12),
              Text(
                _error!,
                style: const TextStyle(color: AppColors.danger, fontSize: 13),
              ),
            ],
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _submitting ? null : () => Navigator.pop(context, false),
          child: const Text('取消'),
        ),
        FilledButton(
          onPressed: _submitting ? null : _submit,
          child: _submitting
              ? const SizedBox(
                  height: 18,
                  width: 18,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: Colors.white,
                  ),
                )
              : Text(widget.confirmLabel),
        ),
      ],
    );
  }
}

class _Badge extends StatelessWidget {
  const _Badge({
    required this.label,
    required this.background,
    required this.foreground,
    this.compact = false,
  });

  final String label;
  final Color background;
  final Color foreground;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: compact ? 7 : 9,
        vertical: compact ? 2 : 4,
      ),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: compact ? 11 : 12,
          fontWeight: FontWeight.w600,
          color: foreground,
          height: 1.2,
        ),
      ),
    );
  }
}
