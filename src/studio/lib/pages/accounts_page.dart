// 系统账号页：概览（账号总数 / 管理员 / 已停用）+ 账号目录 + 账号详情抽屉。
//
// INTENT:
//   Core: 界面按管理员的工作组织——识别账号 → 检查状态 → 维护身份，不按接口字段排列。
//   Boundaries: 两页架构不变；不调新端点，写操作复用既有管理员 API；不提供 provider
//               尚未支持的能力入口（启用/停用、重置密码、分页、批量）。
//   Constraints: 统计只由已加载列表计算、不可点击、中性色；操作先看详情再执行；自保护与
//                最后一个有效管理员的保护逻辑不变，服务端兜底。
//   Assumptions: 账号规模客户端全量渲染可承受。
//   Invariants: 抽屉以用户 ID 为稳定身份，用户名修改与列表刷新不改变绑定对象；弹窗叠在
//               抽屉上层且提交期间不可点背景关闭；写成功后刷新并原地更新抽屉，删除成功
//               后关闭抽屉；手动刷新失败保留旧列表；刷新发现账号已不存在时关闭抽屉并提示。

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../account_query.dart';
import '../brand_mark.dart';
import '../api.dart';
import '../clients_api.dart';
import '../theme.dart';
import 'clients_page.dart';

class AccountsPage extends StatefulWidget {
  const AccountsPage({
    super.key,
    required this.api,
    required this.token,
    required this.onLogout,
    this.clientsApi,
    this.onSessionExpired,
  });

  final AuthApi api;
  final ClientsApi? clientsApi;
  final String token;
  final VoidCallback onLogout;

  /// 令牌失效（接口返回 401）时回到登录页并清理本地会话。
  final VoidCallback? onSessionExpired;

  @override
  State<AccountsPage> createState() => _AccountsPageState();
}

class _AccountsPageState extends State<AccountsPage> {
  bool _loading = true;

  /// 已有数据后的手动刷新：不切整页进度环，失败也保留旧列表。
  bool _refreshing = false;
  String? _error;

  /// 详情抽屉内的写操作失败提示（弹窗外的角色 / 删除操作反馈）。
  String? _drawerError;
  List<Account> _accounts = const [];
  CurrentUser? _currentUser;
  final _searchController = TextEditingController();
  final _scaffoldKey = GlobalKey<ScaffoldState>();
  final _outerScaffoldKey = GlobalKey<ScaffoldState>();
  String _query = '';
  String _statusFilter = 'all';
  String _roleFilter = 'all';
  String _emailFilter = 'all';

  /// 桌面端侧边栏折叠状态；窄屏（<700px）时侧边栏转为临时覆盖，不受此影响。
  bool _sidebarCollapsed = false;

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
    final hasData = _accounts.isNotEmpty;
    setState(() {
      if (hasData) {
        _refreshing = true;
      } else {
        _loading = true;
      }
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
      if (_selectedId != null && _accountById(_selectedId) == null) {
        setState(() => _selectedId = null);
        _scaffoldKey.currentState?.closeEndDrawer();
        _showMessage('账号已不存在，详情抽屉已关闭');
      }
    } on AuthApiException catch (e) {
      if (!mounted) return;
      if (e.status == 401) {
        widget.onSessionExpired?.call();
        return;
      }
      if (hasData) {
        _showMessage(e.message, isError: true);
      } else {
        setState(() => _error = e.message);
      }
    } catch (_) {
      if (!mounted) return;
      if (hasData) {
        _showMessage('加载账号失败，请检查网络', isError: true);
      } else {
        setState(() => _error = '加载账号失败，请检查网络');
      }
    } finally {
      if (mounted) {
        setState(() {
          _loading = false;
          _refreshing = false;
        });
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
    setState(() {
      _selectedId = account.id;
      _drawerError = null;
    });
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _scaffoldKey.currentState?.openEndDrawer();
    });
  }

  @override
  Widget build(BuildContext context) {
    final selected = _accountById(_selectedId);
    final compact = MediaQuery.sizeOf(context).width < 700;
    return Scaffold(
      // 外层骨架：移动端临时导航抽屉（覆盖全窗），桌面端侧边栏常驻。
      key: _outerScaffoldKey,
      drawer: compact
          ? Drawer(
              width: 260,
              backgroundColor: AppColors.card,
              child: _AppSidebar(
                collapsed: false,
                isMobile: true,
                onOpenClients: widget.clientsApi == null ? null : _openClients,
              ),
            )
          : null,
      body: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!compact)
            _AppSidebar(
              collapsed: _sidebarCollapsed,
              isMobile: false,
              onToggle: () =>
                  setState(() => _sidebarCollapsed = !_sidebarCollapsed),
              onOpenClients: widget.clientsApi == null ? null : _openClients,
            ),
          Expanded(
            // 内层骨架：Header + Main + Drawer。详情抽屉的遮罩只覆盖主内容区，
            // 侧边导航不被变暗。
            child: Scaffold(
              key: _scaffoldKey,
              appBar: _header(compact),
              endDrawer: _DetailDrawer(
                account: selected,
                isSelf: selected != null && _isSelf(selected),
                error: _drawerError,
                onClose: () => _scaffoldKey.currentState?.closeEndDrawer(),
                onEditUsername: _editUsername,
                onEditEmail: _editEmail,
                onToggleRole: _confirmSetRole,
                onDelete: _confirmDelete,
              ),
              body: _body(context),
            ),
          ),
        ],
      ),
    );
  }

  /// 顶栏负责全局操作；页面标题在侧边栏导航项上，只有导航文字不可见
  ///（窄屏抽屉收起 / 桌面侧边栏折叠）时才在顶栏补位。
  PreferredSizeWidget _header(bool compact) {
    return AppBar(
      toolbarHeight: 56,
      automaticallyImplyLeading: false,
      leading: compact
          ? IconButton(
              onPressed: () => _outerScaffoldKey.currentState?.openDrawer(),
              icon: const Icon(Icons.menu),
              tooltip: '打开导航',
            )
          : null,
      title: (compact || _sidebarCollapsed)
          ? const Text(
              '系统账号',
              style: TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w600,
                color: AppColors.ink,
              ),
            )
          : null,
      actions: [
        Padding(
          padding: const EdgeInsets.only(right: 8),
          child: TextButton.icon(
            onPressed: widget.onLogout,
            icon: const Icon(Icons.logout, size: 18),
            label: const Text('退出登录'),
            style: TextButton.styleFrom(
              foregroundColor: AppColors.inkSoft,
              textStyle: const TextStyle(fontSize: 13),
            ),
          ),
        ),
      ],
    );
  }

  /// 页面骨架统一控制纵向间距：说明→概览 16 / 概览→目录 24 /
  /// 目录→搜索 12 / 搜索→筛选 8 / 筛选→表格 12 / 表格→计数 8。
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
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _pageHeader(),
          const SizedBox(height: 16),
          _stats(),
          const SizedBox(height: 24),
          _directoryHeader(),
          const SizedBox(height: 12),
          _searchField(),
          const SizedBox(height: 8),
          _filtersRow(),
          const SizedBox(height: 12),
          if (filtered.isEmpty) _emptyResult() else _table(context, filtered),
          const SizedBox(height: 8),
          _countFooter(filtered),
        ],
      ),
    );
  }

  Widget _pageHeader() {
    return const Padding(
      padding: EdgeInsets.fromLTRB(24, 20, 24, 0),
      child: Text(
        '管理企业身份、账号状态与访问权限。',
        style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
      ),
    );
  }

  Widget _stats() {
    final admins = _accounts.where((account) => account.isAdmin).length;
    final disabled = _accounts.where((account) => !account.isActive).length;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 24),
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
      padding: const EdgeInsets.symmetric(horizontal: 24),
      child: Row(
        children: [
          Flexible(
            child: const Text(
              '账号目录',
              style: TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w600,
                color: AppColors.ink,
              ),
              overflow: TextOverflow.ellipsis,
            ),
          ),
          const SizedBox(width: 8),
          Tooltip(
            message: '刷新',
            child: OutlinedButton.icon(
              onPressed: (_loading || _refreshing) ? null : _load,
              icon: const Icon(Icons.refresh, size: 16),
              label: const Text('刷新', style: TextStyle(fontSize: 13)),
              style: OutlinedButton.styleFrom(
                minimumSize: const Size(0, 34),
                foregroundColor: AppColors.inkSoft,
                disabledForegroundColor: AppColors.inkFaint,
                side: const BorderSide(color: AppColors.lineStrong),
                padding: const EdgeInsets.symmetric(horizontal: 12),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _searchField() {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 24),
      child: SizedBox(
        height: 40,
        child: TextField(
          controller: _searchController,
          onChanged: (value) => setState(() => _query = value),
          decoration: InputDecoration(
            hintText: '搜索账号、昵称、手机号或邮箱',
            hintStyle: const TextStyle(fontSize: 13, color: AppColors.inkFaint),
            prefixIcon: const Icon(
              Icons.search,
              size: 18,
              color: AppColors.inkSoft,
            ),
            prefixIconConstraints: const BoxConstraints(minWidth: 36),
            suffixIcon: _query.isEmpty
                ? null
                : IconButton(
                    onPressed: _clearSearch,
                    icon: const Icon(Icons.close, size: 16),
                    tooltip: '清除搜索',
                    visualDensity: VisualDensity.compact,
                  ),
            isDense: true,
            contentPadding: const EdgeInsets.symmetric(
              horizontal: 12,
              vertical: 10,
            ),
          ),
        ),
      ),
    );
  }

  Widget _filtersRow() {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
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
      padding: const EdgeInsets.fromLTRB(24, 48, 24, 48),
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
      padding: const EdgeInsets.symmetric(horizontal: 24),
      child: _AccountsTable(accounts: accounts, onOpen: _openDetail),
    );
  }

  Widget _countFooter(List<Account> filtered) {
    final text = _hasActiveFilter
        ? '找到 ${filtered.length} / ${_accounts.length} 个账号'
        : '共 ${_accounts.length} 个账号';
    return Padding(
      padding: const EdgeInsets.fromLTRB(24, 0, 24, 20),
      child: Text(
        text,
        style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
      ),
    );
  }

  Future<void> _confirmSetRole(Account account, {required bool admin}) async {
    final confirmed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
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
      setState(() => _drawerError = null);
      await _load();
    } on AuthApiException catch (e) {
      if (mounted) setState(() => _drawerError = e.message);
    } catch (_) {
      if (mounted) setState(() => _drawerError = '操作失败，请检查网络');
    }
  }

  Future<void> _editUsername(Account account) async {
    final changed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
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
      await _load();
    }
  }

  Future<void> _editEmail(Account account) async {
    final changed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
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
      await _load();
    }
  }

  Future<void> _confirmDelete(Account account) async {
    final confirmed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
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
      setState(() {
        _selectedId = null;
        _drawerError = null;
      });
      _scaffoldKey.currentState?.closeEndDrawer();
      await _load();
    } on AuthApiException catch (e) {
      if (mounted) setState(() => _drawerError = e.message);
    } catch (_) {
      if (mounted) setState(() => _drawerError = '操作失败，请检查网络');
    }
  }

  void _openClients() {
    final api = widget.clientsApi;
    if (api == null) return;
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ClientsPage(
          api: api,
          token: widget.token,
          onLogout: widget.onLogout,
          onSessionExpired: widget.onSessionExpired,
        ),
      ),
    );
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

/// 应用骨架的侧边导航：产品身份与模块导航。
/// 桌面端常驻左侧、可折叠到 64px；窄屏转为临时覆盖式抽屉（不提供折叠按钮）。
/// 目前只有一个导航入口，不为未来模块虚构入口。
class _AppSidebar extends StatelessWidget {
  const _AppSidebar({
    required this.collapsed,
    required this.isMobile,
    this.onToggle,
    this.onOpenClients,
  });

  final bool collapsed;
  final bool isMobile;
  final VoidCallback? onToggle;
  final VoidCallback? onOpenClients;

  @override
  Widget build(BuildContext context) {
    final width = isMobile ? null : (collapsed ? 64.0 : 224.0);
    return Container(
      width: width,
      decoration: const BoxDecoration(
        color: AppColors.card,
        border: Border(right: BorderSide(color: AppColors.line)),
      ),
      padding: const EdgeInsets.symmetric(vertical: 16),
      child: SafeArea(
        child: Column(
          crossAxisAlignment: collapsed
              ? CrossAxisAlignment.center
              : CrossAxisAlignment.stretch,
          children: [
            _brand(),
            const SizedBox(height: 24),
            if (!collapsed)
              const Padding(
                padding: EdgeInsets.fromLTRB(16, 0, 16, 8),
                child: Text(
                  '工作空间',
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                    color: AppColors.inkFaint,
                  ),
                ),
              ),
            _navItem(context),
            if (onOpenClients != null) ...[
              const SizedBox(height: 4),
              _clientsNavItem(context),
            ],
            const Spacer(),
            if (!isMobile) _toggle(context),
          ],
        ),
      ),
    );
  }

  Widget _brand() {
    if (collapsed) {
      return const Center(child: BrandMark(size: 28));
    }
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Row(
        children: [
          const BrandMark(size: 28),
          const SizedBox(width: 10),
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: const [
              Text(
                '量潮身份云',
                style: TextStyle(
                  fontSize: 15,
                  fontWeight: FontWeight.w600,
                  color: AppColors.ink,
                ),
              ),
              SizedBox(height: 2),
              Text(
                '管理后台',
                style: TextStyle(fontSize: 12, color: AppColors.inkSoft),
              ),
            ],
          ),
        ],
      ),
    );
  }

  /// 当前唯一导航项：选中态为浅品牌背景 + 品牌色文字；折叠时仅图标。
  Widget _navItem(BuildContext context) {
    const icon = Icon(
      Icons.manage_accounts,
      size: 18,
      color: AppColors.accentStrong,
    );
    const label = Text(
      '系统账号',
      style: TextStyle(
        fontSize: 13,
        fontWeight: FontWeight.w600,
        color: AppColors.accentStrong,
      ),
    );
    if (collapsed) {
      return Center(
        child: Tooltip(
          message: '系统账号',
          child: Container(
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: AppColors.accentSoft,
              borderRadius: BorderRadius.circular(kRadiusSm),
            ),
            child: icon,
          ),
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        decoration: BoxDecoration(
          color: AppColors.accentSoft,
          borderRadius: BorderRadius.circular(kRadiusSm),
        ),
        child: const Row(children: [icon, SizedBox(width: 10), label]),
      ),
    );
  }

  Widget _clientsNavItem(BuildContext context) {
    const icon = Icon(
      Icons.vpn_key_outlined,
      size: 18,
      color: AppColors.inkSoft,
    );
    const label = Text(
      '服务账号',
      style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
    );
    if (collapsed) {
      return Center(
        child: Tooltip(
          message: '服务账号',
          child: InkWell(
            onTap: onOpenClients,
            borderRadius: BorderRadius.circular(kRadiusSm),
            child: Padding(padding: const EdgeInsets.all(10), child: icon),
          ),
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      child: InkWell(
        onTap: onOpenClients,
        borderRadius: BorderRadius.circular(kRadiusSm),
        child: const Padding(
          padding: EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          child: Row(children: [icon, SizedBox(width: 10), label]),
        ),
      ),
    );
  }

  Widget _toggle(BuildContext context) {
    if (collapsed) {
      return IconButton(
        onPressed: onToggle,
        icon: const Icon(Icons.keyboard_double_arrow_right, size: 18),
        tooltip: '展开侧边栏',
        color: AppColors.inkSoft,
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      child: InkWell(
        onTap: onToggle,
        borderRadius: BorderRadius.circular(kRadiusSm),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          child: Row(
            children: const [
              Icon(Icons.menu_open, size: 18, color: AppColors.inkSoft),
              SizedBox(width: 10),
              Text(
                '收起侧边栏',
                style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// 账号目录表格：桌面端按比例填满可用宽度，窄于最小列宽和时才横向滚动。
/// 列宽比例：账号 20% / 联系方式 27% / 状态 10% / 角色 12% / 创建时间 20% / 操作 11%。
class _AccountsTable extends StatelessWidget {
  const _AccountsTable({required this.accounts, required this.onOpen});

  final List<Account> accounts;
  final ValueChanged<Account> onOpen;

  static const _minTableWidth = 880.0;
  static const _fractions = [0.20, 0.27, 0.10, 0.12, 0.20, 0.11];
  static const _headers = ['账号', '联系方式', '状态', '角色', '创建时间', '操作'];

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final available = constraints.maxWidth;
        final scrollable = available < _minTableWidth;
        final tableWidth = scrollable ? _minTableWidth : available;
        TableColumnWidth widthOf(int index) => scrollable
            ? FixedColumnWidth(tableWidth * _fractions[index])
            : FlexColumnWidth(_fractions[index]);
        final table = Table(
          defaultVerticalAlignment: TableCellVerticalAlignment.middle,
          border: TableBorder(
            horizontalInside: BorderSide(width: 0.6, color: AppColors.line),
          ),
          columnWidths: {
            for (var i = 0; i < _headers.length; i++) i: widthOf(i),
          },
          children: [
            TableRow(
              decoration: const BoxDecoration(color: AppColors.background),
              children: [
                for (final header in _headers)
                  Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 16,
                      vertical: 12,
                    ),
                    child: Text(
                      header,
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: AppColors.inkSoft,
                      ),
                    ),
                  ),
              ],
            ),
            for (final account in accounts)
              TableRow(
                children: [
                  TableRowInkWell(
                    onTap: () => onOpen(account),
                    child: _identityCell(account),
                  ),
                  TableRowInkWell(
                    onTap: () => onOpen(account),
                    child: _contactCell(account),
                  ),
                  TableRowInkWell(
                    onTap: () => onOpen(account),
                    child: _statusBadge(account),
                  ),
                  TableRowInkWell(
                    onTap: () => onOpen(account),
                    child: _roleCell(account),
                  ),
                  TableRowInkWell(
                    onTap: () => onOpen(account),
                    child: _createdAtCell(account),
                  ),
                  TableRowInkWell(
                    onTap: () => onOpen(account),
                    child: _actionsCell(account),
                  ),
                ],
              ),
          ],
        );
        return Container(
          clipBehavior: Clip.antiAlias,
          decoration: BoxDecoration(
            color: AppColors.card,
            borderRadius: BorderRadius.circular(kRadius),
            border: Border.all(color: AppColors.line),
          ),
          child: scrollable
              ? SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  child: SizedBox(width: tableWidth, child: table),
                )
              : table,
        );
      },
    );
  }

  Widget _actionsCell(Account account) {
    return Align(
      alignment: Alignment.centerRight,
      child: IconButton(
        tooltip: '账号操作',
        icon: const Icon(Icons.more_horiz, size: 20, color: AppColors.inkSoft),
        onPressed: () => onOpen(account),
      ),
    );
  }
}

Widget _identityCell(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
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
          style: TextStyle(
            fontSize: 12,
            color: account.nickname.isEmpty
                ? AppColors.inkFaint
                : AppColors.inkSoft,
          ),
        ),
      ],
    ),
  );
}

/// 联系方式合为一列：邮箱为主（验证标记紧跟其后），手机号为次；
/// 空值用弱化文字，不与真实联系方式等权重。
Widget _contactCell(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Flexible(
              child: Text(
                displayText(account.email),
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 13,
                  color: account.email.isEmpty
                      ? AppColors.inkFaint
                      : AppColors.ink,
                ),
              ),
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
          style: TextStyle(
            fontSize: 12,
            color: account.phone.isEmpty
                ? AppColors.inkFaint
                : AppColors.inkSoft,
          ),
        ),
      ],
    ),
  );
}

Widget _statusBadge(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(horizontal: 16),
    child: _Badge(
      label: account.isActive ? '启用' : '已停用',
      background: account.isActive
          ? AppColors.successSoft
          : AppColors.neutralSoft,
      foreground: account.isActive ? AppColors.success : AppColors.inkSoft,
    ),
  );
}

Widget _roleCell(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(horizontal: 16),
    child: account.isAdmin
        ? const _Badge(
            label: '管理员',
            background: AppColors.accentSoft,
            foreground: AppColors.accentStrong,
          )
        : const Text(
            '普通用户',
            style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
          ),
  );
}

/// 创建时间是辅助信息：弱色 + 等宽数字，避免视觉跳动。
Widget _createdAtCell(Account account) {
  return Padding(
    padding: const EdgeInsets.symmetric(horizontal: 16),
    child: Text(
      formatTimestamp(account.createdAt),
      style: const TextStyle(
        fontSize: 13,
        color: AppColors.inkSoft,
        fontFeatures: [FontFeature.tabularFigures()],
      ),
    ),
  );
}

/// 概览统计卡片：只读、中性色，不作为筛选入口；数字是视觉主体。
class _StatCard extends StatelessWidget {
  const _StatCard({required this.label, required this.value});

  final String label;
  final int value;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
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
          const SizedBox(height: 4),
          Text(
            '$value',
            style: const TextStyle(
              fontSize: 22,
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
///
/// 顶部摘要一次呈现身份（用户名）、状态（徽标）与角色（文本 + 用户 ID），
/// 不设单独的“账号状态”区块；桌面端右侧滑出，窄屏占满全屏。
class _DetailDrawer extends StatelessWidget {
  const _DetailDrawer({
    required this.account,
    required this.isSelf,
    required this.error,
    required this.onClose,
    required this.onEditUsername,
    required this.onEditEmail,
    required this.onToggleRole,
    required this.onDelete,
  });

  final Account? account;
  final bool isSelf;

  /// 写操作失败提示（角色 / 删除不在弹窗内，反馈展示在抽屉里）。
  final String? error;
  final VoidCallback onClose;
  final ValueChanged<Account> onEditUsername;
  final ValueChanged<Account> onEditEmail;
  final void Function(Account account, {required bool admin}) onToggleRole;
  final ValueChanged<Account> onDelete;

  @override
  Widget build(BuildContext context) {
    final account = this.account;
    final screenWidth = MediaQuery.sizeOf(context).width;
    return Drawer(
      width: screenWidth < 600 ? screenWidth : 400,
      backgroundColor: AppColors.card,
      child: account == null
          ? const SizedBox.expand()
          : SafeArea(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _header(context, account),
                  const Divider(height: 1, color: AppColors.line),
                  if (error != null)
                    Container(
                      margin: const EdgeInsets.fromLTRB(20, 12, 20, 0),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 12,
                        vertical: 10,
                      ),
                      decoration: BoxDecoration(
                        color: AppColors.dangerSoft,
                        borderRadius: BorderRadius.circular(kRadiusSm),
                      ),
                      child: Text(
                        error!,
                        style: const TextStyle(
                          fontSize: 13,
                          color: AppColors.danger,
                          height: 1.4,
                        ),
                      ),
                    ),
                  Expanded(
                    child: SingleChildScrollView(
                      padding: const EdgeInsets.all(20),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          const _DrawerSectionTitle('身份信息'),
                          _DrawerField(
                            label: '用户名',
                            value: account.username,
                            strong: true,
                          ),
                          _DrawerField(
                            label: '昵称',
                            value: displayText(account.nickname),
                          ),
                          _DrawerField(
                            label: '创建时间',
                            value: formatTimestamp(account.createdAt),
                          ),
                          const SizedBox(height: 24),
                          const _DrawerSectionTitle('联系方式'),
                          _DrawerField(
                            label: '邮箱',
                            value: displayText(account.email),
                            trailing: account.email.isEmpty
                                ? null
                                : _Badge(
                                    label: account.emailVerified
                                        ? '已验证'
                                        : '未验证',
                                    background: account.emailVerified
                                        ? AppColors.neutralSoft
                                        : AppColors.warnSoft,
                                    foreground: account.emailVerified
                                        ? AppColors.inkSoft
                                        : AppColors.warn,
                                    compact: true,
                                  ),
                          ),
                          _DrawerField(
                            label: '手机号',
                            value: displayText(account.phone),
                          ),
                          const SizedBox(height: 28),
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
                            // 危险操作可用时才用危险色；不可用时回到中性 disabled
                            // 视觉，避免“既危险又不可用”的语义冲突。
                            style: isSelf
                                ? null
                                : OutlinedButton.styleFrom(
                                    foregroundColor: AppColors.danger,
                                    side: const BorderSide(
                                      color: AppColors.danger,
                                    ),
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

  Widget _header(BuildContext context, Account account) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 16, 8, 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  account.username,
                  style: const TextStyle(
                    fontSize: 18,
                    fontWeight: FontWeight.w600,
                    color: AppColors.ink,
                  ),
                ),
                const SizedBox(height: 6),
                _Badge(
                  label: account.isActive ? '启用' : '已停用',
                  background: account.isActive
                      ? AppColors.successSoft
                      : AppColors.neutralSoft,
                  foreground: account.isActive
                      ? AppColors.success
                      : AppColors.inkSoft,
                ),
                const SizedBox(height: 8),
                Text(
                  account.isAdmin ? '管理员' : '普通用户',
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w500,
                    color: AppColors.inkSoft,
                  ),
                ),
                const SizedBox(height: 10),
                _UserIdField(id: account.id),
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
    );
  }
}

/// 用户 ID 是账号的稳定身份标识：独立信息行，标签 + 可换行的完整值 +
/// 紧邻的复制操作；复制成功用图标反馈（抽屉是模态层，提示条会被盖住）。
class _UserIdField extends StatefulWidget {
  const _UserIdField({required this.id});

  final String id;

  @override
  State<_UserIdField> createState() => _UserIdFieldState();
}

class _UserIdFieldState extends State<_UserIdField> {
  bool _copied = false;
  Timer? _resetTimer;

  @override
  void dispose() {
    _resetTimer?.cancel();
    super.dispose();
  }

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.id));
    if (!mounted) return;
    setState(() => _copied = true);
    _resetTimer?.cancel();
    _resetTimer = Timer(const Duration(seconds: 2), () {
      if (mounted) setState(() => _copied = false);
    });
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: AppColors.background,
        borderRadius: BorderRadius.circular(kRadiusSm),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          const Text(
            '用户 ID',
            style: TextStyle(fontSize: 11, color: AppColors.inkFaint),
          ),
          const SizedBox(height: 4),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Text(
                  widget.id,
                  style: const TextStyle(
                    fontSize: 12,
                    height: 1.4,
                    color: AppColors.ink,
                    fontFeatures: [FontFeature.tabularFigures()],
                  ),
                ),
              ),
              const SizedBox(width: 4),
              IconButton(
                onPressed: _copy,
                icon: Icon(_copied ? Icons.check : Icons.copy, size: 14),
                tooltip: '复制用户 ID',
                visualDensity: VisualDensity.compact,
                constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
                padding: EdgeInsets.zero,
              ),
            ],
          ),
        ],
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
  const _DrawerField({
    required this.label,
    required this.value,
    this.trailing,
    this.strong = false,
  });

  final String label;
  final String value;

  /// 紧随值的附加标记，如邮箱的验证状态徽标。
  final Widget? trailing;
  final bool strong;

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
          Row(
            children: [
              Flexible(
                child: Text(
                  value,
                  style: TextStyle(
                    fontSize: 14,
                    color: AppColors.ink,
                    fontWeight: strong ? FontWeight.w600 : null,
                  ),
                ),
              ),
              if (trailing != null) ...[const SizedBox(width: 6), trailing!],
            ],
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
      height: 40,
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
