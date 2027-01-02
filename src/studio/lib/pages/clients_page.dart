// 服务账号（OAuth 客户端）管理页：列表、创建、启停、轮换 secret。
// secret 明文只在创建/轮换后的弹窗展示一次，关闭后不可再查看。

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../api.dart';
import '../brand_mark.dart';
import '../clients_api.dart';
import '../theme.dart';

class ClientsPage extends StatefulWidget {
  const ClientsPage({
    super.key,
    required this.api,
    required this.token,
    required this.onLogout,
    this.onSessionExpired,
  });

  final ClientsApi api;
  final String token;
  final VoidCallback onLogout;
  final VoidCallback? onSessionExpired;

  @override
  State<ClientsPage> createState() => _ClientsPageState();
}

class _ClientsPageState extends State<ClientsPage> {
  bool _loading = true;
  bool _refreshing = false;
  String? _error;
  List<ServiceAccount> _clients = const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final hasData = _clients.isNotEmpty;
    setState(() {
      if (hasData) {
        _refreshing = true;
      } else {
        _loading = true;
      }
      _error = null;
    });
    try {
      final clients = await widget.api.listClients(widget.token);
      if (!mounted) return;
      setState(() => _clients = clients);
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
        _showMessage('加载服务账号失败，请检查网络', isError: true);
      } else {
        setState(() => _error = '加载服务账号失败，请检查网络');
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

  void _showMessage(String message, {bool isError = false}) {
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(message),
        backgroundColor: isError ? AppColors.danger : AppColors.ink,
      ),
    );
  }

  Future<void> _createClient() async {
    final result = await showDialog<_CreateFormResult>(
      context: context,
      barrierDismissible: false,
      builder: (_) => const _CreateClientDialog(),
    );
    if (result == null || !mounted) return;
    try {
      final created = await widget.api.createClient(
        widget.token,
        name: result.name,
        grantTypes: result.grantTypes,
        scopes: result.scopes,
        audiences: result.audiences,
        isPublic: result.isPublic,
      );
      if (!mounted) return;
      await _showSecretDialog(
        title: '服务账号已创建',
        clientId: created.account.clientId,
        secret: created.clientSecret,
      );
      if (mounted) await _load();
    } on AuthApiException catch (e) {
      if (!mounted) return;
      if (e.status == 401) {
        widget.onSessionExpired?.call();
        return;
      }
      _showMessage(e.message, isError: true);
    } catch (_) {
      if (mounted) _showMessage('创建服务账号失败，请检查网络', isError: true);
    }
  }

  Future<void> _toggleDisabled(ServiceAccount account) async {
    final disable = !account.disabled;
    final confirmed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        title: Text(disable ? '停用服务账号？' : '启用服务账号？'),
        content: Text(
          disable
              ? '停用“${account.name}”后，该服务账号不能换取新 token；已有 token 到期前仍可用。'
              : '启用“${account.name}”后，该服务账号可以重新换取 token。',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('取消'),
          ),
          FilledButton(
            style: disable
                ? FilledButton.styleFrom(
                    backgroundColor: AppColors.danger,
                    foregroundColor: Colors.white,
                  )
                : null,
            onPressed: () => Navigator.pop(context, true),
            child: Text(disable ? '停用' : '启用'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    try {
      await widget.api.setClientDisabled(
        widget.token,
        clientId: account.clientId,
        disabled: disable,
      );
      if (!mounted) return;
      _showMessage(disable ? '已停用服务账号' : '已启用服务账号');
      await _load();
    } on AuthApiException catch (e) {
      if (!mounted) return;
      if (e.status == 401) {
        widget.onSessionExpired?.call();
        return;
      }
      _showMessage(e.message, isError: true);
    } catch (_) {
      if (mounted) _showMessage('操作失败，请检查网络', isError: true);
    }
  }

  Future<void> _rotateSecret(ServiceAccount account) async {
    if (account.isPublic) {
      _showMessage('公共客户端没有 secret，无法轮换', isError: true);
      return;
    }
    final confirmed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        title: Text('轮换“${account.name}”的 secret？'),
        content: const Text('轮换后旧 secret 立即失效，消费方必须同步更新为新 secret。确定继续吗？'),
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
            child: const Text('轮换 secret'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    try {
      final rotated = await widget.api.rotateSecret(
        widget.token,
        clientId: account.clientId,
      );
      if (!mounted) return;
      await _showSecretDialog(
        title: 'secret 已轮换',
        clientId: rotated.clientId,
        secret: rotated.clientSecret,
      );
      if (mounted) await _load();
    } on AuthApiException catch (e) {
      if (!mounted) return;
      if (e.status == 401) {
        widget.onSessionExpired?.call();
        return;
      }
      _showMessage(e.message, isError: true);
    } catch (_) {
      if (mounted) _showMessage('轮换 secret 失败，请检查网络', isError: true);
    }
  }

  Future<void> _showSecretDialog({
    required String title,
    required String clientId,
    required String secret,
  }) {
    return showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        title: Text(title),
        content: SizedBox(
          width: 460,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text(
                '请立即保存以下信息，关闭弹窗后 secret 无法再次查看。',
                style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
              ),
              const SizedBox(height: 16),
              _SecretField(label: 'client_id', value: clientId),
              const SizedBox(height: 12),
              _SecretField(label: 'client_secret', value: secret),
            ],
          ),
        ),
        actions: [
          FilledButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('我已保存'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.background,
      appBar: AppBar(
        backgroundColor: AppColors.card,
        surfaceTintColor: Colors.transparent,
        title: const Row(
          children: [
            BrandMark(size: 24),
            SizedBox(width: 10),
            Text(
              '量潮身份云 / 服务账号',
              style: TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w600,
                color: AppColors.ink,
              ),
            ),
          ],
        ),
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
      ),
      body: _body(),
    );
  }

  Widget _body() {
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
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(24, 20, 24, 12),
            child: Row(
              children: [
                const Expanded(
                  child: Text(
                    '管理服务间调用使用的 OAuth 客户端，用于 client_credentials 换取短期服务 JWT。',
                    style: TextStyle(fontSize: 13, color: AppColors.inkSoft),
                  ),
                ),
                const SizedBox(width: 12),
                OutlinedButton.icon(
                  onPressed: (_loading || _refreshing) ? null : _load,
                  icon: const Icon(Icons.refresh, size: 16),
                  label: const Text('刷新'),
                ),
                const SizedBox(width: 8),
                FilledButton.icon(
                  onPressed: _createClient,
                  icon: const Icon(Icons.add, size: 16),
                  label: const Text('创建服务账号'),
                ),
              ],
            ),
          ),
          if (_clients.isEmpty)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 64),
              child: Center(
                child: Text(
                  '暂无服务账号',
                  style: TextStyle(fontSize: 14, color: AppColors.inkSoft),
                ),
              ),
            )
          else
            for (final client in _clients)
              Padding(
                padding: const EdgeInsets.fromLTRB(24, 0, 24, 12),
                child: _ClientCard(
                  client: client,
                  onToggle: () => _toggleDisabled(client),
                  onRotate: () => _rotateSecret(client),
                ),
              ),
          const SizedBox(height: 12),
        ],
      ),
    );
  }
}

class _ClientCard extends StatelessWidget {
  const _ClientCard({
    required this.client,
    required this.onToggle,
    required this.onRotate,
  });

  final ServiceAccount client;
  final VoidCallback onToggle;
  final VoidCallback onRotate;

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
        children: [
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      client.name.isEmpty ? '未命名客户端' : client.name,
                      style: const TextStyle(
                        fontSize: 15,
                        fontWeight: FontWeight.w600,
                        color: AppColors.ink,
                      ),
                    ),
                    const SizedBox(height: 2),
                    SelectableText(
                      client.clientId,
                      style: const TextStyle(
                        fontSize: 12,
                        color: AppColors.inkSoft,
                        fontFamily: 'monospace',
                      ),
                    ),
                  ],
                ),
              ),
              _Badge(
                label: client.isPublic ? '公共客户端' : '机密客户端',
                background: AppColors.neutralSoft,
                foreground: AppColors.inkSoft,
              ),
              const SizedBox(width: 8),
              _Badge(
                label: client.disabled ? '已停用' : '启用',
                background: client.disabled
                    ? AppColors.neutralSoft
                    : AppColors.successSoft,
                foreground: client.disabled
                    ? AppColors.inkSoft
                    : AppColors.success,
              ),
            ],
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 16,
            runSpacing: 6,
            children: [
              _kv('授权类型', client.grantTypes.join(', ')),
              _kv('scopes', client.scopes.join(', ')),
              _kv('audiences', client.audiences.join(', ')),
            ],
          ),
          const SizedBox(height: 12),
          Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              OutlinedButton(
                onPressed: onRotate,
                child: const Text('轮换 secret'),
              ),
              const SizedBox(width: 8),
              OutlinedButton(
                onPressed: onToggle,
                style: client.disabled
                    ? null
                    : OutlinedButton.styleFrom(
                        foregroundColor: AppColors.danger,
                      ),
                child: Text(client.disabled ? '启用' : '停用'),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _kv(String label, String value) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          '$label：',
          style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
        ),
        Text(
          value.isEmpty ? '—' : value,
          style: const TextStyle(fontSize: 12, color: AppColors.ink),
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
  });

  final String label;
  final Color background;
  final Color foreground;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w600,
          color: foreground,
        ),
      ),
    );
  }
}

class _SecretField extends StatelessWidget {
  const _SecretField({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: const TextStyle(fontSize: 12, color: AppColors.inkSoft),
        ),
        const SizedBox(height: 4),
        Container(
          width: double.infinity,
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
          decoration: BoxDecoration(
            color: AppColors.background,
            borderRadius: BorderRadius.circular(kRadiusSm),
            border: Border.all(color: AppColors.line),
          ),
          child: Row(
            children: [
              Expanded(
                child: SelectableText(
                  value,
                  style: const TextStyle(
                    fontSize: 13,
                    fontFamily: 'monospace',
                    color: AppColors.ink,
                  ),
                ),
              ),
              IconButton(
                tooltip: '复制 $label',
                icon: const Icon(Icons.copy, size: 16),
                onPressed: () async {
                  await Clipboard.setData(ClipboardData(text: value));
                },
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _CreateFormResult {
  const _CreateFormResult({
    required this.name,
    required this.grantTypes,
    required this.scopes,
    required this.audiences,
    required this.isPublic,
  });

  final String name;
  final List<String> grantTypes;
  final List<String> scopes;
  final List<String> audiences;
  final bool isPublic;
}

class _CreateClientDialog extends StatefulWidget {
  const _CreateClientDialog();

  @override
  State<_CreateClientDialog> createState() => _CreateClientDialogState();
}

class _CreateClientDialogState extends State<_CreateClientDialog> {
  final _formKey = GlobalKey<FormState>();
  final _nameController = TextEditingController();
  final _grantsController = TextEditingController(text: 'client_credentials');
  final _scopesController = TextEditingController();
  final _audiencesController = TextEditingController();

  @override
  void dispose() {
    _nameController.dispose();
    _grantsController.dispose();
    _scopesController.dispose();
    _audiencesController.dispose();
    super.dispose();
  }

  List<String> _split(String raw) =>
      raw.split(',').map((s) => s.trim()).where((s) => s.isNotEmpty).toList();

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('创建服务账号'),
      content: SizedBox(
        width: 460,
        child: Form(
          key: _formKey,
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextFormField(
                  controller: _nameController,
                  decoration: const InputDecoration(
                    labelText: '名称',
                    hintText: '如 qtclass-provider',
                  ),
                  validator: (value) =>
                      (value == null || value.trim().isEmpty) ? '名称不能为空' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _grantsController,
                  decoration: const InputDecoration(
                    labelText: 'grant_types（逗号分隔）',
                    helperText: '服务账号通常为 client_credentials',
                  ),
                  validator: (value) =>
                      _split(value ?? '').isEmpty ? '至少填写一个授权类型' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _scopesController,
                  decoration: const InputDecoration(
                    labelText: 'scopes（逗号分隔）',
                    hintText: '如 pay:provider',
                  ),
                  validator: (value) =>
                      _split(value ?? '').isEmpty ? '至少填写一个 scope' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _audiencesController,
                  decoration: const InputDecoration(
                    labelText: 'audiences（逗号分隔）',
                    hintText: '如 qtcloud-pay',
                  ),
                  validator: (value) {
                    final grants = _split(_grantsController.text);
                    final audiences = _split(value ?? '');
                    if (grants.contains('client_credentials') &&
                        audiences.isEmpty) {
                      return 'client_credentials 客户端至少填写一个 audience';
                    }
                    return null;
                  },
                ),
              ],
            ),
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('取消'),
        ),
        FilledButton(
          onPressed: () {
            if (_formKey.currentState?.validate() != true) return;
            Navigator.pop(
              context,
              _CreateFormResult(
                name: _nameController.text.trim(),
                grantTypes: _split(_grantsController.text),
                scopes: _split(_scopesController.text),
                audiences: _split(_audiencesController.text),
                isPublic: false,
              ),
            );
          },
          child: const Text('创建'),
        ),
      ],
    );
  }
}
