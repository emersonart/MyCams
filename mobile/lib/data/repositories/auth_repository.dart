import '../../domain/models/user.dart';
import '../services/mycams_api_service.dart';
import '../services/storage_service.dart';

class AuthRepository {
  AuthRepository({
    required MyCamsApiService apiService,
    required StorageService storageService,
  })  : _api = apiService,
        _storage = storageService;

  final MyCamsApiService _api;
  final StorageService _storage;

  Future<String?> savedServerUrl() => _storage.readServerUrl();

  Future<({User user, String serverUrl})?> restoreSession() async {
    final serverUrl = await _storage.readServerUrl();
    final token = await _storage.readToken();
    if (serverUrl == null || serverUrl.isEmpty || token == null || token.isEmpty) {
      return null;
    }
    _api.configure(serverUrl: serverUrl, token: token);
    try {
      final user = await _api.me();
      return (user: user, serverUrl: _api.baseUrl);
    } on ApiException catch (e) {
      if (e.statusCode == 401) {
        await _storage.clearToken();
      }
      return null;
    } catch (_) {
      return null;
    }
  }

  Future<LoginResult> login({
    required String serverUrl,
    required String username,
    required String password,
    String? totpCode,
  }) async {
    final res = await _api.login(
      serverUrl: serverUrl,
      username: username,
      password: password,
      totpCode: totpCode,
    );
    if (!res.requiresTotp && res.token != null && res.user != null) {
      await _storage.saveSession(
        serverUrl: _api.baseUrl,
        token: res.token!,
      );
    }
    return res;
  }

  Future<void> logout() async {
    await _storage.clearToken();
    _api.configure(serverUrl: _api.baseUrl, token: '');
  }
}
