import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

import '../../domain/models/camera.dart';
import '../../domain/models/location.dart';
import '../../domain/models/nvr.dart';
import '../../domain/models/user.dart';

class ApiException implements Exception {
  ApiException(this.message, {this.statusCode});

  final String message;
  final int? statusCode;

  @override
  String toString() => message;
}

class LoginResult {
  const LoginResult({
    this.user,
    this.token,
    this.requiresTotp = false,
  });

  final User? user;
  final String? token;
  final bool requiresTotp;
}

/// HTTP client communicating with the MyCams Go backend via Bearer JWT.
class MyCamsApiService {
  MyCamsApiService({http.Client? client}) : _client = client ?? http.Client();

  final http.Client _client;

  String _baseUrl = '';
  String _token = '';

  String get baseUrl => _baseUrl;
  String get token => _token;

  void configure({required String serverUrl, required String token}) {
    _baseUrl = normalizeBaseUrl(serverUrl);
    _token = token;
  }

  static String normalizeBaseUrl(String raw) {
    var trimmed = raw.trim();
    while (trimmed.endsWith('/')) {
      trimmed = trimmed.substring(0, trimmed.length - 1);
    }
    if (!trimmed.startsWith('http://') && !trimmed.startsWith('https://')) {
      trimmed = 'https://$trimmed';
    }
    return trimmed;
  }

  Map<String, String> get authHeaders => {
        if (_token.isNotEmpty) HttpHeaders.authorizationHeader: 'Bearer $_token',
        HttpHeaders.acceptHeader: 'application/json',
      };

  Future<Map<String, dynamic>> _requestJson(
    String method,
    String path, {
    Object? body,
    bool includeAuth = true,
  }) async {
    final uri = Uri.parse('$_baseUrl$path');
    final headers = <String, String>{
      HttpHeaders.acceptHeader: 'application/json',
      if (body != null) HttpHeaders.contentTypeHeader: 'application/json; charset=UTF-8',
      if (includeAuth && _token.isNotEmpty)
        HttpHeaders.authorizationHeader: 'Bearer $_token',
    };

    late http.Response res;
    final encoded = body != null ? jsonEncode(body) : null;

    switch (method) {
      case 'GET':
        res = await _client.get(uri, headers: headers).timeout(const Duration(seconds: 12));
      case 'POST':
        res = await _client
            .post(uri, headers: headers, body: encoded)
            .timeout(const Duration(seconds: 15));
      case 'PATCH':
        res = await _client
            .patch(uri, headers: headers, body: encoded)
            .timeout(const Duration(seconds: 12));
      case 'PUT':
        res = await _client
            .put(uri, headers: headers, body: encoded)
            .timeout(const Duration(seconds: 12));
      case 'DELETE':
        res = await _client.delete(uri, headers: headers).timeout(const Duration(seconds: 12));
      default:
        throw ApiException('Método HTTP não suportado: $method');
    }

    Map<String, dynamic> decoded = {};
    if (res.body.isNotEmpty) {
      final raw = jsonDecode(res.body);
      if (raw is Map<String, dynamic>) {
        decoded = raw;
      }
    }

    if (res.statusCode < 200 || res.statusCode >= 300) {
      final errMsg = decoded['error'] as String? ?? 'Erro HTTP ${res.statusCode}';
      throw ApiException(errMsg, statusCode: res.statusCode);
    }

    return decoded;
  }

  Future<LoginResult> login({
    required String serverUrl,
    required String username,
    required String password,
    String? totpCode,
  }) async {
    _baseUrl = normalizeBaseUrl(serverUrl);
    final data = await _requestJson(
      'POST',
      '/api/auth/login',
      includeAuth: false,
      body: {
        'username': username.trim(),
        'password': password,
        if (totpCode != null && totpCode.isNotEmpty) 'totpCode': totpCode.trim(),
      },
    );

    if (data['requiresTotp'] == true) {
      return const LoginResult(requiresTotp: true);
    }

    final userJson = data['user'] as Map<String, dynamic>?;
    final tok = data['token'] as String?;
    if (userJson == null || tok == null || tok.isEmpty) {
      throw ApiException('Resposta de autenticação incompleta do servidor');
    }
    _token = tok;
    return LoginResult(user: User.fromJson(userJson), token: tok);
  }

  Future<User> me() async {
    final data = await _requestJson('GET', '/api/auth/me');
    final userJson = data['user'] as Map<String, dynamic>?;
    if (userJson == null) throw ApiException('Sessão inválida');
    return User.fromJson(userJson);
  }

  Future<List<Location>> listLocations() async {
    final data = await _requestJson('GET', '/api/locations');
    final list = (data['locations'] as List<dynamic>? ?? []);
    return list
        .cast<Map<String, dynamic>>()
        .map(Location.fromJson)
        .toList();
  }

  Future<List<Camera>> listCameras() async {
    final data = await _requestJson('GET', '/api/cameras');
    final list = (data['cameras'] as List<dynamic>? ?? []);
    return list.cast<Map<String, dynamic>>().map(Camera.fromJson).toList();
  }

  Future<List<Nvr>> listNvrs() async {
    final data = await _requestJson('GET', '/api/nvrs');
    final list = (data['nvrs'] as List<dynamic>? ?? []);
    return list.cast<Map<String, dynamic>>().map(Nvr.fromJson).toList();
  }

  Future<({Nvr nvr, List<Camera> cameras})> getNvr(int id) async {
    final data = await _requestJson('GET', '/api/nvrs/$id');
    final nvr = Nvr.fromJson(data['nvr'] as Map<String, dynamic>);
    final cams = (data['cameras'] as List<dynamic>? ?? [])
        .cast<Map<String, dynamic>>()
        .map(Camera.fromJson)
        .toList();
    return (nvr: nvr, cameras: cams);
  }

  Future<void> sendPtz(
    int cameraId,
    String action, {
    int speed = 5,
    String? lastAction,
  }) async {
    await _requestJson(
      'POST',
      '/api/cameras/$cameraId/ptz',
      body: {
        'action': action,
        'speed': speed,
        if (lastAction != null && lastAction.isNotEmpty) 'lastAction': lastAction,
      },
    );
  }

  Future<List<CameraPreset>> listPresets(int cameraId) async {
    final data = await _requestJson('GET', '/api/cameras/$cameraId/presets');
    final list = (data['presets'] as List<dynamic>? ?? []);
    return list
        .cast<Map<String, dynamic>>()
        .map(CameraPreset.fromJson)
        .toList();
  }

  Future<void> gotoPreset(int cameraId, int presetId) async {
    await _requestJson('POST', '/api/cameras/$cameraId/presets/$presetId/goto');
  }

  Future<CameraPreset> createPreset(int cameraId, String name) async {
    final data = await _requestJson(
      'POST',
      '/api/cameras/$cameraId/presets',
      body: {'name': name},
    );
    return CameraPreset.fromJson(data['preset'] as Map<String, dynamic>);
  }

  Future<Camera> updateCapabilities(int cameraId, CameraCapabilities caps) async {
    final data = await _requestJson(
      'PATCH',
      '/api/cameras/$cameraId/capabilities',
      body: caps.toJson(),
    );
    return Camera.fromJson(data['camera'] as Map<String, dynamic>);
  }

  String snapshotUrl(int cameraId, {String quality = 'sub', int? cacheBust}) {
    final ts = cacheBust ?? DateTime.now().millisecondsSinceEpoch;
    return '$_baseUrl/api/cameras/$cameraId/snapshot?quality=$quality&t=$ts';
  }

  Uri hlsStreamUri(int cameraId, {String quality = 'sub'}) {
    final tok = Uri.encodeQueryComponent(_token);
    return Uri.parse('$_baseUrl/api/cameras/$cameraId/hls?quality=$quality&token=$tok');
  }

  Uri mp4StreamUri(int cameraId, {String quality = 'sub'}) {
    final tok = Uri.encodeQueryComponent(_token);
    return Uri.parse('$_baseUrl/api/cameras/$cameraId/mp4?quality=$quality&token=$tok');
  }
}
