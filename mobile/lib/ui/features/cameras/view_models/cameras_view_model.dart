import 'package:flutter/foundation.dart';

import '../../../../data/repositories/camera_repository.dart';
import '../../../../domain/models/camera.dart';
import '../../../../domain/models/location.dart';
import '../../../../domain/models/nvr.dart';

class CamerasViewModel extends ChangeNotifier {
  CamerasViewModel({required CameraRepository cameraRepository})
      : _repo = cameraRepository;

  final CameraRepository _repo;

  CameraRepository get repository => _repo;

  bool _loading = false;
  bool get loading => _loading;

  String? _error;
  String? get error => _error;

  List<Location> _locations = const [];
  List<Location> get locations => _locations;

  List<Camera> _cameras = const [];
  List<Camera> get cameras => _cameras;

  List<Nvr> _nvrs = const [];
  List<Nvr> get nvrs => _nvrs;

  int? _selectedLocationId;
  int? get selectedLocationId => _selectedLocationId;

  List<Camera> get visibleCameras {
    return _cameras.where((c) {
      if (!c.enabled) return false;
      if (_selectedLocationId != null && c.locationId != _selectedLocationId) {
        return false;
      }
      return true;
    }).toList();
  }

  void selectLocation(int? locationId) {
    _selectedLocationId = locationId;
    notifyListeners();
  }

  void replaceCamera(Camera updated) {
    _cameras = _cameras.map((c) => c.id == updated.id ? updated : c).toList();
    notifyListeners();
  }

  Future<void> refresh() async {
    _loading = true;
    _error = null;
    notifyListeners();

    try {
      final data = await _repo.fetchWorkspace();
      _locations = data.locations;
      _cameras = data.cameras;
      _nvrs = data.nvrs;
    } catch (e) {
      _error = e.toString();
    } finally {
      _loading = false;
      notifyListeners();
    }
  }
}
