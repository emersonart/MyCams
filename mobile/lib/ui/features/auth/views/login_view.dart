import 'package:flutter/material.dart';

import '../../../core/theme.dart';
import '../view_models/auth_view_model.dart';

class LoginView extends StatefulWidget {
  const LoginView({
    super.key,
    required this.viewModel,
    required this.onAuthenticated,
  });

  final AuthViewModel viewModel;
  final VoidCallback onAuthenticated;

  @override
  State<LoginView> createState() => _LoginViewState();
}

class _LoginViewState extends State<LoginView> {
  final _formKey = GlobalKey<FormState>();
  late final TextEditingController _serverCtrl;
  final _userCtrl = TextEditingController();
  final _passCtrl = TextEditingController();
  final _totpCtrl = TextEditingController();

  @override
  void initState() {
    super.initState();
    _serverCtrl = TextEditingController(
      text: widget.viewModel.serverUrl.isNotEmpty
          ? widget.viewModel.serverUrl
          : 'https://',
    );
  }

  @override
  void dispose() {
    _serverCtrl.dispose();
    _userCtrl.dispose();
    _passCtrl.dispose();
    _totpCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    final ok = await widget.viewModel.login(
      serverUrl: _serverCtrl.text,
      username: _userCtrl.text,
      password: _passCtrl.text,
      totpCode: _totpCtrl.text,
    );
    if (ok && mounted) {
      widget.onAuthenticated();
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 400),
              child: ListenableBuilder(
                listenable: widget.viewModel,
                builder: (context, _) {
                  final vm = widget.viewModel;
                  return Card(
                    child: Padding(
                      padding: const EdgeInsets.all(24),
                      child: Form(
                        key: _formKey,
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Row(
                              children: [
                                Container(
                                  width: 44,
                                  height: 44,
                                  decoration: BoxDecoration(
                                    color: AppColors.bg,
                                    borderRadius: BorderRadius.circular(12),
                                    border: Border.all(color: AppColors.emerald),
                                  ),
                                  child: const Icon(
                                    Icons.videocam_rounded,
                                    color: AppColors.emerald,
                                  ),
                                ),
                                const SizedBox(width: 12),
                                const Expanded(
                                  child: Column(
                                    crossAxisAlignment: CrossAxisAlignment.start,
                                    children: [
                                      Text(
                                        'MyCams',
                                        style: TextStyle(
                                          fontSize: 20,
                                          fontWeight: FontWeight.bold,
                                        ),
                                      ),
                                      Text(
                                        'Central de Câmeras',
                                        style: TextStyle(
                                          fontSize: 12,
                                          color: AppColors.textSecondary,
                                        ),
                                      ),
                                    ],
                                  ),
                                ),
                              ],
                            ),
                            const SizedBox(height: 24),
                            if (!vm.requiresTotp) ...[
                              TextFormField(
                                controller: _serverCtrl,
                                keyboardType: TextInputType.url,
                                decoration: const InputDecoration(
                                  labelText: 'URL do Servidor',
                                  hintText: 'https://cams.seudominio.com.br',
                                  helperText: 'Domínio Cloudflare ou IP:porta local',
                                ),
                                validator: (v) {
                                  final s = v?.trim() ?? '';
                                  if (s.isEmpty || s == 'https://' || s == 'http://') {
                                    return 'Informe a URL do seu servidor MyCams';
                                  }
                                  return null;
                                },
                              ),
                              const SizedBox(height: 14),
                              TextFormField(
                                controller: _userCtrl,
                                textInputAction: TextInputAction.next,
                                decoration: const InputDecoration(
                                  labelText: 'Usuário',
                                ),
                                validator: (v) => (v == null || v.trim().isEmpty)
                                    ? 'Informe o usuário'
                                    : null,
                              ),
                              const SizedBox(height: 14),
                              TextFormField(
                                controller: _passCtrl,
                                obscureText: true,
                                onFieldSubmitted: (_) => _submit(),
                                decoration: const InputDecoration(
                                  labelText: 'Senha',
                                ),
                                validator: (v) => (v == null || v.isEmpty)
                                    ? 'Informe a senha'
                                    : null,
                              ),
                            ] else ...[
                              Container(
                                padding: const EdgeInsets.all(12),
                                decoration: BoxDecoration(
                                  color: AppColors.sky.withValues(alpha: 0.1),
                                  borderRadius: BorderRadius.circular(10),
                                  border: Border.all(
                                    color: AppColors.sky.withValues(alpha: 0.35),
                                  ),
                                ),
                                child: const Text(
                                  'Digite o código de 6 dígitos do seu app autenticador.',
                                  style: TextStyle(fontSize: 13),
                                ),
                              ),
                              const SizedBox(height: 14),
                              TextFormField(
                                controller: _totpCtrl,
                                keyboardType: TextInputType.number,
                                maxLength: 6,
                                autofocus: true,
                                textAlign: TextAlign.center,
                                style: const TextStyle(
                                  fontSize: 22,
                                  letterSpacing: 8,
                                ),
                                decoration: const InputDecoration(
                                  labelText: 'Código 2FA',
                                  counterText: '',
                                ),
                                validator: (v) =>
                                    (v == null || v.trim().length != 6)
                                        ? 'Informe os 6 dígitos'
                                        : null,
                              ),
                              Align(
                                alignment: Alignment.centerLeft,
                                child: TextButton(
                                  onPressed: vm.cancelTotp,
                                  child: const Text('Voltar para usuário/senha'),
                                ),
                              ),
                            ],
                            if (vm.error != null) ...[
                              const SizedBox(height: 12),
                              Container(
                                padding: const EdgeInsets.all(10),
                                decoration: BoxDecoration(
                                  color: AppColors.rose.withValues(alpha: 0.12),
                                  borderRadius: BorderRadius.circular(8),
                                  border: Border.all(
                                    color: AppColors.rose.withValues(alpha: 0.4),
                                  ),
                                ),
                                child: Text(
                                  vm.error!,
                                  style: const TextStyle(
                                    fontSize: 12,
                                    color: AppColors.rose,
                                  ),
                                ),
                              ),
                            ],
                            const SizedBox(height: 18),
                            FilledButton.icon(
                              onPressed: vm.loading ? null : _submit,
                              style: FilledButton.styleFrom(
                                backgroundColor: AppColors.emerald,
                                foregroundColor: Colors.white,
                                padding: const EdgeInsets.symmetric(vertical: 14),
                              ),
                              icon: vm.loading
                                  ? const SizedBox(
                                      width: 16,
                                      height: 16,
                                      child: CircularProgressIndicator(
                                        strokeWidth: 2,
                                        color: Colors.white,
                                      ),
                                    )
                                  : const Icon(Icons.lock_open_rounded),
                              label: Text(
                                vm.loading
                                    ? 'Conectando...'
                                    : vm.requiresTotp
                                        ? 'Confirmar 2FA'
                                        : 'Entrar',
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                },
              ),
            ),
          ),
        ),
      ),
    );
  }
}
