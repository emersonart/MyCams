import 'package:flutter_test/flutter_test.dart';

import 'package:mycams_mobile/domain/models/camera.dart';
import 'package:mycams_mobile/domain/models/nvr.dart';
import 'package:mycams_mobile/domain/models/user.dart';

void main() {
  test('Camera and CameraCapabilities deserialize correctly', () {
    final cam = Camera.fromJson({
      'id': 5,
      'locationId': 1,
      'locationName': 'Minha Casa',
      'nvrId': 2,
      'nvrName': 'Casa',
      'name': 'Frente Esquerda',
      'slug': 'frente-esquerda',
      'brand': 'icsee',
      'streamProtocol': 'dvrip',
      'controlProtocol': 'dvrip',
      'host': '192.168.1.100',
      'port': 34567,
      'channel': 0,
      'status': 'online',
      'enabled': true,
      'capabilities': {
        'ptz': true,
        'invertPtzHorizontal': true,
        'flipVideoVertical': true,
      },
    });

    expect(cam.id, 5);
    expect(cam.isOnline, isTrue);
    expect(cam.nvrName, 'Casa');
    expect(cam.capabilities.ptz, isTrue);
    expect(cam.capabilities.invertPtzHorizontal, isTrue);
    expect(cam.capabilities.flipVideoVertical, isTrue);
    expect(cam.capabilities.invertPtzVertical, isFalse);
  });

  test('Nvr and User deserialize correctly', () {
    final nvr = Nvr.fromJson({
      'id': 1,
      'name': 'Casa',
      'brand': 'icsee',
      'protocol': 'dvrip',
      'host': '192.168.1.100',
      'port': 34567,
      'channelCount': 10,
      'cameraCount': 3,
      'status': 'online',
      'enabled': true,
      'deviceInfo': {'hardware': 'NBD90S08N-UW6'},
    });

    expect(nvr.hardware, 'NBD90S08N-UW6');
    expect(nvr.cameraCount, 3);
    expect(nvr.isOnline, isTrue);

    final user = User.fromJson({
      'id': 1,
      'username': 'alice',
      'displayName': 'Alice',
      'role': 'admin',
      'totpEnabled': true,
    });
    expect(user.isAdmin, isTrue);
    expect(user.totpEnabled, isTrue);
  });
}
