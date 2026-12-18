import 'package:flutter/foundation.dart';

import '../../../../data/repositories/auth_repository.dart';
import '../../../../domain/models/user.dart';

class AuthViewModel extends ChangeNotifier {
  AuthViewModel({required AuthRepository authRepository})
      : _authRepo = authRepository;

  final AuthRepository _authRepo;

  bool _initializing = true;
  bool get initializing => _initializing;

  bool _loading = false;
  bool get loading => _loading;

  bool _requiresTotp = false;
  bool get requiresTotp => _requiresTotp;

  String? _error;
  String? get error => _error;

  User? _user;
  User? get user => _user;

  String _serverUrl = '';
  String get serverUrl => _serverUrl;

  Future<void> init() async {
    _initializing = true;
    notifyListeners();
    try {
      _serverUrl = await _authRepo.savedServerUrl() ?? '';
      final restored = await _authRepo.restoreSession();
      if (restored != null) {
        _user = restored.user;
        _serverUrl = restored.serverUrl;
      }
    } finally {
      _initializing = false;
      notifyListeners();
    }
  }

  Future<bool> login({
    required String serverUrl,
    required String username,
    required String password,
    String? totpCode,
  }) async {
    _loading = true;
    _error = null;
    notifyListeners();

    try {
      final res = await _authRepo.login(
        serverUrl: serverUrl,
        username: username,
        password: password,
        totpCode: _requiresTotp ? totpCode : null,
      );
      if (res.requiresTotp) {
        _requiresTotp = true;
        return false;
      }
      _user = res.user;
      _serverUrl = serverUrl.trim();
      _requiresTotp = false;
      return true;
    } catch (e) {
      _error = e.toString();
      return false;
    } finally {
      _loading = false;
      notifyListeners();
    }
  }

  void cancelTotp() {
    _requiresTotp = false;
    _error = null;
    notifyListeners();
  }

  Future<void> logout() async {
    await _authRepo.logout();
    _user = null;
    _requiresTotp = false;
    _error = null;
    notifyListeners();
  }
}
