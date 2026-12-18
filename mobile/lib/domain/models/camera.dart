/// Hardware capabilities and per-camera video/PTZ inversion flags.
class CameraCapabilities {
  const CameraCapabilities({
    this.ptz = false,
    this.twoWayAudio = false,
    this.presets = false,
    this.hdSd = true,
    this.invertPtzHorizontal = false,
    this.invertPtzVertical = false,
    this.flipVideoHorizontal = false,
    this.flipVideoVertical = false,
  });

  final bool ptz;
  final bool twoWayAudio;
  final bool presets;
  final bool hdSd;
  final bool invertPtzHorizontal;
  final bool invertPtzVertical;
  final bool flipVideoHorizontal;
  final bool flipVideoVertical;

  factory CameraCapabilities.fromJson(Map<String, dynamic>? json) {
    if (json == null) return const CameraCapabilities();
    return CameraCapabilities(
      ptz: json['ptz'] as bool? ?? false,
      twoWayAudio: json['twoWayAudio'] as bool? ?? false,
      presets: json['presets'] as bool? ?? false,
      hdSd: json['hdSd'] as bool? ?? true,
      invertPtzHorizontal: json['invertPtzHorizontal'] as bool? ?? false,
      invertPtzVertical: json['invertPtzVertical'] as bool? ?? false,
      flipVideoHorizontal: json['flipVideoHorizontal'] as bool? ?? false,
      flipVideoVertical: json['flipVideoVertical'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'ptz': ptz,
      'twoWayAudio': twoWayAudio,
      'presets': presets,
      'hdSd': hdSd,
      'invertPtzHorizontal': invertPtzHorizontal,
      'invertPtzVertical': invertPtzVertical,
      'flipVideoHorizontal': flipVideoHorizontal,
      'flipVideoVertical': flipVideoVertical,
    };
  }

  CameraCapabilities copyWith({
    bool? ptz,
    bool? twoWayAudio,
    bool? presets,
    bool? hdSd,
    bool? invertPtzHorizontal,
    bool? invertPtzVertical,
    bool? flipVideoHorizontal,
    bool? flipVideoVertical,
  }) {
    return CameraCapabilities(
      ptz: ptz ?? this.ptz,
      twoWayAudio: twoWayAudio ?? this.twoWayAudio,
      presets: presets ?? this.presets,
      hdSd: hdSd ?? this.hdSd,
      invertPtzHorizontal: invertPtzHorizontal ?? this.invertPtzHorizontal,
      invertPtzVertical: invertPtzVertical ?? this.invertPtzVertical,
      flipVideoHorizontal: flipVideoHorizontal ?? this.flipVideoHorizontal,
      flipVideoVertical: flipVideoVertical ?? this.flipVideoVertical,
    );
  }
}

/// Registered security camera or NVR channel.
class Camera {
  const Camera({
    required this.id,
    required this.locationId,
    required this.locationName,
    required this.nvrId,
    required this.nvrName,
    required this.name,
    required this.slug,
    required this.brand,
    required this.streamProtocol,
    required this.controlProtocol,
    required this.host,
    required this.port,
    required this.channel,
    required this.capabilities,
    required this.status,
    required this.enabled,
  });

  final int id;
  final int? locationId;
  final String locationName;
  final int? nvrId;
  final String nvrName;
  final String name;
  final String slug;
  final String brand;
  final String streamProtocol;
  final String controlProtocol;
  final String host;
  final int port;
  final int channel;
  final CameraCapabilities capabilities;
  final String status;
  final bool enabled;

  bool get isOnline => status == 'online';

  factory Camera.fromJson(Map<String, dynamic> json) {
    return Camera(
      id: (json['id'] as num?)?.toInt() ?? 0,
      locationId: (json['locationId'] as num?)?.toInt(),
      locationName: json['locationName'] as String? ?? '',
      nvrId: (json['nvrId'] as num?)?.toInt(),
      nvrName: json['nvrName'] as String? ?? '',
      name: json['name'] as String? ?? '',
      slug: json['slug'] as String? ?? '',
      brand: json['brand'] as String? ?? 'generic',
      streamProtocol: json['streamProtocol'] as String? ?? 'rtsp',
      controlProtocol: json['controlProtocol'] as String? ?? 'none',
      host: json['host'] as String? ?? '',
      port: (json['port'] as num?)?.toInt() ?? 554,
      channel: (json['channel'] as num?)?.toInt() ?? 0,
      capabilities: CameraCapabilities.fromJson(
        json['capabilities'] as Map<String, dynamic>?,
      ),
      status: json['status'] as String? ?? 'unknown',
      enabled: json['enabled'] as bool? ?? true,
    );
  }
}

/// Saved PTZ preset position for a camera.
class CameraPreset {
  const CameraPreset({
    required this.id,
    required this.cameraId,
    required this.name,
    required this.presetToken,
  });

  final int id;
  final int cameraId;
  final String name;
  final String presetToken;

  factory CameraPreset.fromJson(Map<String, dynamic> json) {
    return CameraPreset(
      id: (json['id'] as num?)?.toInt() ?? 0,
      cameraId: (json['cameraId'] as num?)?.toInt() ?? 0,
      name: json['name'] as String? ?? '',
      presetToken: json['presetToken'] as String? ?? '',
    );
  }
}
