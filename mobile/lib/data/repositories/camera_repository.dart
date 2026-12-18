import '../../domain/models/camera.dart';
import '../../domain/models/location.dart';
import '../../domain/models/nvr.dart';
import '../services/mycams_api_service.dart';

class CameraRepository {
  CameraRepository({required MyCamsApiService apiService}) : _api = apiService;

  final MyCamsApiService _api;

  MyCamsApiService get api => _api;

  Future<({List<Location> locations, List<Camera> cameras, List<Nvr> nvrs})>
      fetchWorkspace() async {
    final results = await Future.wait([
      _api.listLocations(),
      _api.listCameras(),
      _api.listNvrs(),
    ]);
    return (
      locations: results[0] as List<Location>,
      cameras: results[1] as List<Camera>,
      nvrs: results[2] as List<Nvr>,
    );
  }

  Future<({Nvr nvr, List<Camera> cameras})> fetchNvrDetail(int nvrId) {
    return _api.getNvr(nvrId);
  }

  Future<void> sendPtz(
    int cameraId,
    String action, {
    int speed = 5,
    String? lastAction,
  }) {
    return _api.sendPtz(cameraId, action, speed: speed, lastAction: lastAction);
  }

  Future<List<CameraPreset>> listPresets(int cameraId) =>
      _api.listPresets(cameraId);

  Future<void> gotoPreset(int cameraId, int presetId) =>
      _api.gotoPreset(cameraId, presetId);

  Future<CameraPreset> createPreset(int cameraId, String name) =>
      _api.createPreset(cameraId, name);

  Future<Camera> updateCapabilities(int cameraId, CameraCapabilities caps) =>
      _api.updateCapabilities(cameraId, caps);
}
