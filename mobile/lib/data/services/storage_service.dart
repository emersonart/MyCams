import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Persists server URL and JWT token securely on the device.
class StorageService {
  StorageService({FlutterSecureStorage? storage})
      : _storage = storage ?? const FlutterSecureStorage();

  final FlutterSecureStorage _storage;

  static const _keyServerUrl = 'mycams_server_url';
  static const _keyToken = 'mycams_jwt_token';

  Future<String?> readServerUrl() => _storage.read(key: _keyServerUrl);

  Future<String?> readToken() => _storage.read(key: _keyToken);

  Future<void> saveSession({
    required String serverUrl,
    required String token,
  }) async {
    await _storage.write(key: _keyServerUrl, value: serverUrl);
    await _storage.write(key: _keyToken, value: token);
  }

  Future<void> saveServerUrl(String serverUrl) =>
      _storage.write(key: _keyServerUrl, value: serverUrl);

  Future<void> clearToken() => _storage.delete(key: _keyToken);
}
