// 系统账号页：概览（账号总数 / 管理员 / 已停用）+ 账号目录 + 账号详情抽屉。
//
// INTENT:
//   Core: 界面按管理员的工作组织——识别账号 → 检查状态 → 维护身份，不按接口字段排列。
//   Boundaries: 两页架构不变；不调新端点，写操作复用既有管理员 API；不提供 provider
//               尚未支持的能力入口（启用/停用、重置密码、分页、批量）。
//   Constraints: 统计只由已加载列表计算且不可点击；操作先看详情再执行；自保护与
//                最后一个有效管理员的保护逻辑不变，服务端兜底。
//   Assumptions: 账号规模客户端全量渲染可承受。
//   Unresolved: 操作成功后抽屉保留并刷新（按用户 ID 重查），删除后自动关闭。

import 'package:flutter/material.dart';

import '../account_query.dart';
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
  final _scaffoldKey = GlobalKey<ScaffoldState>();
  String _query = '';
  String _statusFilter = 'all';
  String _roleFilter = 'all';
  String _emailFilter = 'all';

  /// 详情抽屉当前展示的账号，按用户 ID 追踪：用户名改了、列表重载了都能对上。
  String? _selectedId;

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

  List<Account> get _filteredAccounts => filterAccounts(
    _accounts,
    query: _query,
    status: _statusFilter,
    role: _roleFilter,
    email: _emailFilter,
  );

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

  Account? _accountById(String? id) {
    if (id == null) return null;
    for (final account in _accounts) {
      if (account.id == id) return account;
    }
    return null;
  }

  bool _isSelf(Account account) => _currentUser?.username == account.username;

  void _openDetail(Account account) {
    setState(() => _selectedId = account.id);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _scaffoldKey.currentState?.openEndDrawer();
    });
  }

  @override
  Widget build(BuildContext context) {
    final selected = _accountById(_selectedId);
    return Scaffold(
      key: _scaffoldKey,
      appBar: AppBar(
        title: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text('量潮身份云'),
            const SizedBox(width: 8),
            const _Badge(
              label: '管理后台',
              background: AppColors.accentSoft,
              foreground: AppColors.accentStrong,
              compact: true,
            ),
          ],
        ),
        actions: [
          IconButton(
            onPressed: widget.onLogout,
            icon: const Icon(Icons.logout),
            tooltip: '退出',
          ),
        ],
      ),
      endDrawer: _DetailDrawer(
        account: selected,
        isSelf: selected != null && _isSelf(selected),
        onClose: () => _scaffoldKey.currentState?.closeEndDrawer(),
        onEditUsername: _editUsername,
        onEditEmail: _editEmail,
        onToggleRole: _confirmSetRole,
        onDelete: _confirmDelete,
      ),
      body: _body(context),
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
    return SingleChildScrollView(
      child: ConstrainedBox(
        constraints: BoxConstraints(minWidth: MediaQuery.sizeOf(context).width),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _pageHeader(),
            _stats(),
            _directoryHeader(),
            _toolbar(),
            if (filtered.isEmpty) _emptyResult() else _table(context, filtered),
            _countFooter(filtered),
          ],
        ),
      ),
    );
  }

  Widget _pageHeader() {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 20, 20, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: const [
          Text(
            '系统账号',
            style: TextStyle(
              fontSize: 20,
              fontWeight: FontWeight.w600,
              color: AppColors.ink,
            ),
          ),
          SizedBox(height: 4),
          Text(
            '管理企业身份、账号状态与访问权限。',
            style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
          ),
        ],
      ),
    );
  }

  Widget _stats() {
    final admins = _accounts.where((account) => account.isAdmin).length;
    final disabled = _accounts.where((account) => !account.isActive).length;
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 16, 20, 0),
      child: Row(
        children: [
          Expanded(
            child: _StatCard(label: '账号总数', value: _accounts.length),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: _StatCard(label: '管理员', value: admins),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: _StatCard(label: '已停用', value: disabled),
          ),
        ],
      ),
    );
  }

  Widget _directoryHeader() {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 20, 20, 0),
      child: Row(
        children: [
          const Text(
            '账号目录',
            style: TextStyle(
              fontSize: 15,
              fontWeight: FontWeight.w600,
              color: AppColors.ink,
            ),
          ),
          const Spacer(),
          IconButton(
            onPressed: _loading ? null : _load,
            icon: const Icon(Icons.refresh, size: 20),
            tooltip: '刷新',
          ),
        ],
      ),
    );
  }

  Widget _toolbar() {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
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
          Wrap(
            spacing: 12,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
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
            ],
          ),
          if (_hasActiveFilter)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Wrap(spacing: 8, runSpacing: 8, children: _filterChips()),
            ),
        ],
      ),
    );
  }

  List<Widget> _filterChips() {
    final chips = <Widget>[];
    if (_query.trim().isNotEmpty) {
      chips.add(
        _FilterChip(label: '搜索：${_query.trim()}', onDeleted: _clearSearch),
      );
    }
    if (_statusFilter != 'all') {
      chips.add(
        _FilterChip(
          label: _statusFilter == 'active' ? '状态：启用' : '状态：已停用',
          onDeleted: () => setState(() => _statusFilter = 'all'),
        ),
      );
    }
    if (_roleFilter != 'all') {
      chips.add(
        _FilterChip(
          label: _roleFilter == 'admin' ? '角色：管理员' : '角色：普通用户',
          onDeleted: () => setState(() => _roleFilter = 'all'),
        ),
      );
    }
    if (_emailFilter != 'all') {
      chips.add(
        _FilterChip(
          label: _emailFilter == 'verified' ? '邮箱验证：已验证' : '邮箱验证：未验证',
          onDeleted: () => setState(() => _emailFilter = 'all'),
        ),
      );
    }
    chips.add(
      _FilterChip(label: '清除全部', onDeleted: null, onTap: _clearFilters),
    );
    return chips;
  }

  Widget _emptyResult() {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 48, 20, 48),
      child: Center(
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
      ),
    );
  }

  Widget _table(BuildContext context, List<Account> accounts) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 12, 20, 0),
      child: Container(
        clipBehavior: Clip.antiAlias,
        decoration: BoxDecoration(
          color: AppColors.card,
          borderRadius: BorderRadius.circular(kRadius),
          border: Border.all(color: AppColors.line),
        ),
        child: SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: DataTable(
            showCheckboxColumn: false,
            headingRowColor: const WidgetStatePropertyAll(AppColors.background),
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
              DataColumn(label: Text('联系方式')),
              DataColumn(label: Text('状态')),
              DataColumn(label: Text('角色')),
              DataColumn(label: Text('创建时间')),
              DataColumn(label: Text('操作')),
            ],
            rows: [
              for (final account in accounts)
                DataRow(
                  onSelectChanged: (_) => _openDetail(account),
                  cells: [
                    DataCell(_identityCell(account)),
                    DataCell(_contactCell(account)),
                    DataCell(_statusBadge(account)),
                    DataCell(_roleCell(account)),
                    DataCell(
                      Text(
                        formatTimestamp(account.createdAt),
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
    );
  }

  Widget _countFooter(List<Account> filtered) {
    final text = _hasActiveFilter
        ? '找到 ${filtered.length} / ${_accounts.length} 个账号'
        : '共 ${_accounts.length} 个账号';
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 20),
      child: Text(
        text,
        style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
      ),
    );
  }

  Widget _actionsCell(Account account) {
    return IconButton(
      tooltip: '账号操作',
      icon: const Icon(Icons.more_horiz, size: 20, color: AppColors.inkSoft),
      onPressed: () => _openDetail(account),
    );
  }

  Future<void> _confirmSetRole(Account account, {required bool admin}) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(admin ? '设为管理员' : '撤销管理员角色'),
        content: Text(
          admin
              ? '将“${account.username}”设为管理员后，该账号将获得量潮身份云管理后台的访问权限，可管理全部账号。确定继续吗？'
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
            ? '已将“${account.username}”设为管理员'
            : '已撤销“${account.username}”的管理员角色',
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
        title: Text('删除账号“${account.username}”？'),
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
      _showMessage('已删除账号“${account.username}”');
      setState(() => _selectedId = null);
      _scaffoldKey.currentState?.closeEndDrawer();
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
          displayText(account.username),
          style: const TextStyle(
            fontSize: 14,
            fontWeight: FontWeight.w600,
            color: AppColors.ink,
          ),
        ),
        const SizedBox(height: 2),
        Text(
          displayText(account.nickname),
          style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
        ),
      ],
    ),
  );
}

/// 联系方式合为一列：邮箱为主（验证标记紧跟其后），手机号为次。
Widget _contactCell(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(vertical: 8),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              displayText(account.email),
              style: const TextStyle(fontSize: 13, color: AppColors.ink),
            ),
            if (account.email.isNotEmpty) ...[
              const SizedBox(width: 6),
              _Badge(
                label: account.emailVerified ? '已验证' : '未验证',
                background: account.emailVerified
                    ? AppColors.neutralSoft
                    : AppColors.warnSoft,
                foreground: account.emailVerified
                    ? AppColors.inkSoft
                    : AppColors.warn,
                compact: true,
              ),
            ],
          ],
        ),
        const SizedBox(height: 2),
        Text(
          displayText(account.phone),
          style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
        ),
      ],
    ),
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

/// 概览统计卡片：只读，不作为筛选入口。
class _StatCard extends StatelessWidget {
  const _StatCard({required this.label, required this.value});

  final String label;
  final int value;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppColors.card,
        borderRadius: BorderRadius.circular(kRadius),
        border: Border.all(color: AppColors.line),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            label,
            style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
          ),
          const SizedBox(height: 6),
          Text(
            '$value',
            style: const TextStyle(
              fontSize: 24,
              fontWeight: FontWeight.w600,
              color: AppColors.ink,
            ),
          ),
        ],
      ),
    );
  }
}

/// 已应用的搜索与筛选条件：逐个移除，或一键清除全部。
class _FilterChip extends StatelessWidget {
  const _FilterChip({required this.label, required this.onDeleted, this.onTap});

  final String label;
  final VoidCallback? onDeleted;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return InputChip(
      label: Text(label),
      labelStyle: const TextStyle(fontSize: 12, color: AppColors.accentStrong),
      backgroundColor: AppColors.accentSoft,
      side: BorderSide.none,
      visualDensity: VisualDensity.compact,
      materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
      labelPadding: const EdgeInsets.symmetric(horizontal: 4),
      onPressed: onTap,
      onDeleted: onDeleted,
      deleteIcon: const Icon(Icons.close, size: 14),
      deleteIconColor: AppColors.accentStrong,
    );
  }
}

/// 账号详情抽屉：操作前先看清这个账号是谁、什么状态，再执行维护动作。
class _DetailDrawer extends StatelessWidget {
  const _DetailDrawer({
    required this.account,
    required this.isSelf,
    required this.onClose,
    required this.onEditUsername,
    required this.onEditEmail,
    required this.onToggleRole,
    required this.onDelete,
  });

  final Account? account;
  final bool isSelf;
  final VoidCallback onClose;
  final ValueChanged<Account> onEditUsername;
  final ValueChanged<Account> onEditEmail;
  final void Function(Account account, {required bool admin}) onToggleRole;
  final ValueChanged<Account> onDelete;

  @override
  Widget build(BuildContext context) {
    final account = this.account;
    return Drawer(
      width: 400,
      backgroundColor: AppColors.card,
      child: account == null
          ? const SizedBox.expand()
          : SafeArea(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding: const EdgeInsets.fromLTRB(20, 16, 8, 12),
                    child: Row(
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                account.username,
                                style: const TextStyle(
                                  fontSize: 16,
                                  fontWeight: FontWeight.w600,
                                  color: AppColors.ink,
                                ),
                              ),
                              const SizedBox(height: 4),
                              Text(
                                '${account.isAdmin ? '管理员' : '普通用户'} · ${account.isActive ? '启用' : '已停用'}',
                                style: const TextStyle(
                                  fontSize: 12,
                                  color: AppColors.inkSoft,
                                ),
                              ),
                            ],
                          ),
                        ),
                        IconButton(
                          onPressed: onClose,
                          icon: const Icon(Icons.close, size: 20),
                          tooltip: '关闭',
                        ),
                      ],
                    ),
                  ),
                  const Divider(height: 1, color: AppColors.line),
                  Expanded(
                    child: SingleChildScrollView(
                      padding: const EdgeInsets.all(20),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          const _DrawerSectionTitle('基本信息'),
                          _DrawerField(label: '用户名', value: account.username),
                          _DrawerField(
                            label: '昵称',
                            value: displayText(account.nickname),
                          ),
                          _DrawerField(label: '用户 ID', value: account.id),
                          _DrawerField(
                            label: '创建时间',
                            value: formatTimestamp(account.createdAt),
                          ),
                          const SizedBox(height: 16),
                          const _DrawerSectionTitle('联系方式'),
                          _DrawerField(
                            label: '邮箱',
                            value: displayText(account.email),
                          ),
                          _DrawerField(
                            label: '手机号',
                            value: displayText(account.phone),
                          ),
                          const SizedBox(height: 16),
                          const _DrawerSectionTitle('账号状态'),
                          _DrawerField(
                            label: '状态',
                            value: account.isActive ? '启用' : '已停用',
                          ),
                          _DrawerField(
                            label: '角色',
                            value: account.isAdmin ? '管理员' : '普通用户',
                          ),
                          const SizedBox(height: 24),
                          const _DrawerSectionTitle('账号维护'),
                          OutlinedButton(
                            onPressed: () => onEditUsername(account),
                            child: const Text('修改用户名'),
                          ),
                          const SizedBox(height: 8),
                          OutlinedButton(
                            onPressed: () => onEditEmail(account),
                            child: const Text('修改邮箱'),
                          ),
                          const SizedBox(height: 8),
                          OutlinedButton(
                            onPressed: isSelf
                                ? null
                                : () => onToggleRole(
                                    account,
                                    admin: !account.isAdmin,
                                  ),
                            child: Text(account.isAdmin ? '撤销管理员' : '设为管理员'),
                          ),
                          if (isSelf)
                            const Padding(
                              padding: EdgeInsets.only(top: 6),
                              child: Text(
                                '不能修改自己的角色',
                                style: TextStyle(
                                  fontSize: 12,
                                  color: AppColors.inkFaint,
                                ),
                              ),
                            ),
                          const SizedBox(height: 24),
                          const _DrawerSectionTitle('危险操作'),
                          OutlinedButton(
                            style: OutlinedButton.styleFrom(
                              foregroundColor: AppColors.danger,
                              side: const BorderSide(color: AppColors.danger),
                            ),
                            onPressed: isSelf ? null : () => onDelete(account),
                            child: const Text('删除账号'),
                          ),
                          if (isSelf)
                            const Padding(
                              padding: EdgeInsets.only(top: 6),
                              child: Text(
                                '不能删除当前账号',
                                style: TextStyle(
                                  fontSize: 12,
                                  color: AppColors.inkFaint,
                                ),
                              ),
                            ),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            ),
    );
  }
}

class _DrawerSectionTitle extends StatelessWidget {
  const _DrawerSectionTitle(this.title);

  final String title;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(
        title,
        style: const TextStyle(
          fontSize: 13,
          fontWeight: FontWeight.w600,
          color: AppColors.ink,
        ),
      ),
    );
  }
}

class _DrawerField extends StatelessWidget {
  const _DrawerField({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label,
            style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
          ),
          const SizedBox(height: 2),
          Text(
            value,
            style: const TextStyle(fontSize: 14, color: AppColors.ink),
          ),
        ],
      ),
    );
  }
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
