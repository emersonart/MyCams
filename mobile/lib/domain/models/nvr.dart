/// Network Video Recorder grouping multiple channels.
class Nvr {
  const Nvr({
    required this.id,
    required this.locationId,
    required this.locationName,
    required this.name,
    required this.brand,
    required this.protocol,
    required this.host,
    required this.port,
    required this.channelCount,
    required this.cameraCount,
    required this.hardware,
    required this.status,
    required this.enabled,
  });

  final int id;
  final int? locationId;
  final String locationName;
  final String name;
  final String brand;
  final String protocol;
  final String host;
  final int port;
  final int channelCount;
  final int cameraCount;
  final String hardware;
  final String status;
  final bool enabled;

  bool get isOnline => status == 'online';

  factory Nvr.fromJson(Map<String, dynamic> json) {
    final devInfo = json['deviceInfo'] as Map<String, dynamic>?;
    return Nvr(
      id: (json['id'] as num?)?.toInt() ?? 0,
      locationId: (json['locationId'] as num?)?.toInt(),
      locationName: json['locationName'] as String? ?? '',
      name: json['name'] as String? ?? '',
      brand: json['brand'] as String? ?? 'icsee',
      protocol: json['protocol'] as String? ?? 'dvrip',
      host: json['host'] as String? ?? '',
      port: (json['port'] as num?)?.toInt() ?? 34567,
      channelCount: (json['channelCount'] as num?)?.toInt() ?? 4,
      cameraCount: (json['cameraCount'] as num?)?.toInt() ?? 0,
      hardware: devInfo?['hardware'] as String? ?? '',
      status: json['status'] as String? ?? 'unknown',
      enabled: json['enabled'] as bool? ?? true,
    );
  }
}
