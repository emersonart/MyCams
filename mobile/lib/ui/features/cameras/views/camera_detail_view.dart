import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:video_player/video_player.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../../../../data/repositories/camera_repository.dart';
import '../../../../domain/models/camera.dart';
import '../../../core/theme.dart';

class CameraDetailView extends StatefulWidget {
  const CameraDetailView({
    super.key,
    required this.camera,
    required this.repository,
    required this.isAdmin,
    this.onCameraUpdated,
  });

  final Camera camera;
  final CameraRepository repository;
  final bool isAdmin;
  final ValueChanged<Camera>? onCameraUpdated;

  @override
  State<CameraDetailView> createState() => _CameraDetailViewState();
}

class _CameraDetailViewState extends State<CameraDetailView> {
  late Camera _camera;
  VideoPlayerController? _controller;
  bool _initializing = true;
  String? _streamError;

  String _quality = 'main';
  bool _muted = true;
  String _lensMode = 'full'; // full | top | bottom
  bool _fullscreen = false;
  bool _triedSubFallback = false;

  int _speed = 5;
  String? _activePtzAction;
  List<CameraPreset> _presets = const [];
  String? _ptzFeedback;

  @override
  void initState() {
    super.initState();
    _camera = widget.camera;
    WakelockPlus.enable();
    _initStream();
    if (_camera.capabilities.ptz) {
      _loadPresets();
    }
  }

  @override
  void dispose() {
    if (_activePtzAction != null) {
      widget.repository
          .sendPtz(
            _camera.id,
            'stop',
            speed: _speed,
            lastAction: _activePtzAction,
          )
          .catchError((_) {});
    }
    _disposeController();
    WakelockPlus.disable();
    SystemChrome.setEnabledSystemUIMode(SystemUiMode.edgeToEdge);
    SystemChrome.setPreferredOrientations(DeviceOrientation.values);
    super.dispose();
  }

  void _disposeController() {
    final old = _controller;
    _controller = null;
    old?.dispose();
  }

  Future<void> _initStream({bool useHls = false}) async {
    _disposeController();
    setState(() {
      _initializing = true;
      _streamError = null;
    });

    final uri = useHls
        ? widget.repository.api.hlsStreamUri(_camera.id, quality: _quality)
        : widget.repository.api.mp4StreamUri(_camera.id, quality: _quality);

    final ctrl = VideoPlayerController.networkUrl(
      uri,
      httpHeaders: widget.repository.api.authHeaders,
    );
    _controller = ctrl;

    try {
      await ctrl.initialize();
      await ctrl.setVolume(_muted ? 0.0 : 1.0);
      await ctrl.play();
      if (mounted) {
        setState(() {
          _initializing = false;
        });
      }
    } catch (e) {
      if (!useHls) {
        await _initStream(useHls: true);
        return;
      }
      if (_quality == 'main' && !_triedSubFallback) {
        _triedSubFallback = true;
        _quality = 'sub';
        await _initStream();
        return;
      }
      if (mounted) {
        setState(() {
          _initializing = false;
          _streamError = 'Não foi possível carregar o vídeo: $e';
        });
      }
    }
  }

  Future<void> _loadPresets() async {
    try {
      final list = await widget.repository.listPresets(_camera.id);
      if (mounted) setState(() => _presets = list);
    } catch (_) {
      // ignore
    }
  }

  Future<void> _toggleMute() async {
    setState(() => _muted = !_muted);
    await _controller?.setVolume(_muted ? 0.0 : 1.0);
  }

  Future<void> _toggleQuality() async {
    _quality = _quality == 'main' ? 'sub' : 'main';
    await _initStream();
  }

  Future<void> _toggleFullscreen() async {
    setState(() => _fullscreen = !_fullscreen);
    if (_fullscreen) {
      await SystemChrome.setEnabledSystemUIMode(SystemUiMode.immersiveSticky);
      await SystemChrome.setPreferredOrientations([
        DeviceOrientation.landscapeLeft,
        DeviceOrientation.landscapeRight,
      ]);
    } else {
      await SystemChrome.setEnabledSystemUIMode(SystemUiMode.edgeToEdge);
      await SystemChrome.setPreferredOrientations([DeviceOrientation.portraitUp]);
    }
  }

  Future<void> _sendPtz(String action, {String? lastAction}) async {
    try {
      await widget.repository.sendPtz(
        _camera.id,
        action,
        speed: _speed,
        lastAction: lastAction,
      );
      if (mounted && _ptzFeedback != null) {
        setState(() => _ptzFeedback = null);
      }
    } catch (e) {
      if (mounted) {
        setState(() => _ptzFeedback = e.toString());
      }
    }
  }

  void _stopIfHolding() {
    final active = _activePtzAction;
    if (active == null) return;
    _activePtzAction = null;
    _sendPtz('stop', lastAction: active);
  }

  Future<void> _toggleCapability(
    CameraCapabilities Function(CameraCapabilities cur) updater,
  ) async {
    try {
      final next = updater(_camera.capabilities);
      final updated = await widget.repository.updateCapabilities(_camera.id, next);
      if (!mounted) return;
      setState(() => _camera = updated);
      widget.onCameraUpdated?.call(updated);
    } catch (e) {
      if (mounted) {
        setState(() => _ptzFeedback = e.toString());
      }
    }
  }

  Widget _buildVideoArea() {
    final ctrl = _controller;
    final transform = Matrix4.identity();
    if (_camera.capabilities.flipVideoHorizontal) {
      transform.scaleByDouble(-1.0, 1.0, 1.0, 1.0);
    }
    if (_camera.capabilities.flipVideoVertical) {
      transform.scaleByDouble(1.0, -1.0, 1.0, 1.0);
    }

    Widget videoWidget;
    if (_initializing) {
      videoWidget = const Center(
        child: CircularProgressIndicator(color: AppColors.sky),
      );
    } else if (_streamError != null || ctrl == null || !ctrl.value.isInitialized) {
      videoWidget = Center(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.wifi_off_rounded, color: AppColors.rose, size: 36),
              const SizedBox(height: 8),
              Text(
                _streamError ?? 'Stream indisponível',
                textAlign: TextAlign.center,
                style: const TextStyle(fontSize: 12, color: AppColors.textSecondary),
              ),
              const SizedBox(height: 10),
              OutlinedButton.icon(
                onPressed: () => _initStream(),
                icon: const Icon(Icons.refresh_rounded, size: 16),
                label: const Text('Tentar novamente'),
              ),
            ],
          ),
        ),
      );
    } else {
      final rawVideo = AspectRatio(
        aspectRatio: ctrl.value.aspectRatio,
        child: VideoPlayer(ctrl),
      );

      final cropped = _lensMode == 'full'
          ? Center(child: rawVideo)
          : ClipRect(
              child: FittedBox(
                fit: BoxFit.cover,
                alignment: _lensMode == 'top'
                    ? Alignment.topCenter
                    : Alignment.bottomCenter,
                child: SizedBox(
                  width: ctrl.value.size.width > 0 ? ctrl.value.size.width : 1280,
                  height: ctrl.value.size.height > 0 ? ctrl.value.size.height : 720,
                  child: VideoPlayer(ctrl),
                ),
              ),
            );

      videoWidget = Transform(
        alignment: Alignment.center,
        transform: transform,
        child: cropped,
      );
    }

    return AspectRatio(
      aspectRatio: _fullscreen
          ? MediaQuery.of(context).size.aspectRatio
          : 16 / 9,
      child: Container(
        color: Colors.black,
        child: Stack(
          fit: StackFit.expand,
          children: [
            videoWidget,
            Positioned(
              left: 8,
              right: 8,
              bottom: 8,
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                decoration: BoxDecoration(
                  color: Colors.black.withValues(alpha: 0.65),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Row(
                  children: [
                    TextButton(
                      onPressed: _toggleQuality,
                      style: TextButton.styleFrom(
                        minimumSize: Size.zero,
                        padding: const EdgeInsets.symmetric(
                          horizontal: 8,
                          vertical: 6,
                        ),
                      ),
                      child: Text(
                        _quality == 'main' ? 'HD' : 'SD',
                        style: const TextStyle(
                          fontWeight: FontWeight.bold,
                          color: AppColors.emerald,
                        ),
                      ),
                    ),
                    IconButton(
                      icon: Icon(
                        _muted ? Icons.volume_off_rounded : Icons.volume_up_rounded,
                        size: 20,
                        color: _muted ? AppColors.textSecondary : AppColors.emerald,
                      ),
                      onPressed: _toggleMute,
                    ),
                    IconButton(
                      icon: Icon(
                        Icons.splitscreen_rounded,
                        size: 20,
                        color: _lensMode == 'full'
                            ? AppColors.textSecondary
                            : AppColors.sky,
                      ),
                      tooltip: 'Lente Completa / Superior / Inferior',
                      onPressed: () {
                        setState(() {
                          _lensMode = _lensMode == 'full'
                              ? 'top'
                              : _lensMode == 'top'
                                  ? 'bottom'
                                  : 'full';
                        });
                      },
                    ),
                    if (_lensMode != 'full')
                      Text(
                        _lensMode == 'top' ? 'Sup' : 'Inf',
                        style: const TextStyle(fontSize: 11, color: AppColors.sky),
                      ),
                    const Spacer(),
                    IconButton(
                      icon: const Icon(Icons.refresh_rounded, size: 20),
                      onPressed: () => _initStream(),
                    ),
                    IconButton(
                      icon: Icon(
                        _fullscreen
                            ? Icons.fullscreen_exit_rounded
                            : Icons.fullscreen_rounded,
                        size: 22,
                      ),
                      onPressed: _toggleFullscreen,
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _ptzHoldButton(String action, IconData icon) {
    return Listener(
      onPointerDown: (_) {
        _activePtzAction = action;
        _sendPtz(action);
      },
      onPointerUp: (_) => _stopIfHolding(),
      onPointerCancel: (_) => _stopIfHolding(),
      child: Container(
        width: 54,
        height: 54,
        decoration: BoxDecoration(
          color: AppColors.surfaceAlt,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: AppColors.border),
        ),
        child: Icon(icon, color: AppColors.textPrimary),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_fullscreen) {
      return Scaffold(
        backgroundColor: Colors.black,
        body: SafeArea(
          child: Center(child: _buildVideoArea()),
        ),
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(_camera.name, style: const TextStyle(fontSize: 16)),
            Text(
              '${_camera.locationName.isNotEmpty ? _camera.locationName : 'Local'} · ${_camera.streamProtocol.toUpperCase()}',
              style: const TextStyle(fontSize: 11, color: AppColors.textSecondary),
            ),
          ],
        ),
      ),
      body: ListView(
        children: [
          _buildVideoArea(),
          if (_camera.capabilities.ptz)
            Padding(
              padding: const EdgeInsets.all(14),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          const Text(
                            'Controle PTZ',
                            style: TextStyle(
                              fontWeight: FontWeight.w600,
                              fontSize: 15,
                            ),
                          ),
                          const Spacer(),
                          Text(
                            'Vel. $_speed',
                            style: const TextStyle(
                              fontSize: 12,
                              color: AppColors.textSecondary,
                            ),
                          ),
                        ],
                      ),
                      Slider(
                        value: _speed.toDouble(),
                        min: 1,
                        max: 8,
                        divisions: 7,
                        onChanged: (v) => setState(() => _speed = v.round()),
                      ),
                      const SizedBox(height: 6),
                      Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Column(
                            children: [
                              _ptzHoldButton('up', Icons.arrow_upward_rounded),
                              const SizedBox(height: 8),
                              Row(
                                children: [
                                  _ptzHoldButton('left', Icons.arrow_back_rounded),
                                  const SizedBox(width: 8),
                                  GestureDetector(
                                    onTap: () => _sendPtz('stop'),
                                    child: Container(
                                      width: 54,
                                      height: 54,
                                      decoration: BoxDecoration(
                                        color: AppColors.rose.withValues(alpha: 0.16),
                                        borderRadius: BorderRadius.circular(14),
                                        border: Border.all(
                                          color: AppColors.rose.withValues(alpha: 0.4),
                                        ),
                                      ),
                                      child: const Icon(
                                        Icons.stop_rounded,
                                        color: AppColors.rose,
                                      ),
                                    ),
                                  ),
                                  const SizedBox(width: 8),
                                  _ptzHoldButton('right', Icons.arrow_forward_rounded),
                                ],
                              ),
                              const SizedBox(height: 8),
                              _ptzHoldButton('down', Icons.arrow_downward_rounded),
                            ],
                          ),
                          const SizedBox(width: 24),
                          Column(
                            children: [
                              _ptzHoldButton('zoom_in', Icons.zoom_in_rounded),
                              const SizedBox(height: 12),
                              _ptzHoldButton('zoom_out', Icons.zoom_out_rounded),
                            ],
                          ),
                        ],
                      ),
                      if (_presets.isNotEmpty) ...[
                        const Divider(height: 24, color: AppColors.border),
                        const Text(
                          'Presets',
                          style: TextStyle(
                            fontSize: 12,
                            color: AppColors.textSecondary,
                          ),
                        ),
                        const SizedBox(height: 8),
                        Wrap(
                          spacing: 8,
                          runSpacing: 8,
                          children: _presets
                              .map(
                                (p) => ActionChip(
                                  label: Text(p.name),
                                  onPressed: () => widget.repository
                                      .gotoPreset(_camera.id, p.id),
                                ),
                              )
                              .toList(),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ),
          if (widget.isAdmin)
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 4),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(14),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const Text(
                        'Inversão',
                        style: TextStyle(fontWeight: FontWeight.w600, fontSize: 14),
                      ),
                      const SizedBox(height: 10),
                      Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        children: [
                          if (_camera.capabilities.ptz) ...[
                            FilterChip(
                              label: const Text('PTZ Horiz.'),
                              selected: _camera.capabilities.invertPtzHorizontal,
                              onSelected: (v) => _toggleCapability(
                                (c) => c.copyWith(invertPtzHorizontal: v),
                              ),
                            ),
                            FilterChip(
                              label: const Text('PTZ Vert.'),
                              selected: _camera.capabilities.invertPtzVertical,
                              onSelected: (v) => _toggleCapability(
                                (c) => c.copyWith(invertPtzVertical: v),
                              ),
                            ),
                          ],
                          FilterChip(
                            label: const Text('Vídeo Horiz.'),
                            selected: _camera.capabilities.flipVideoHorizontal,
                            onSelected: (v) => _toggleCapability(
                              (c) => c.copyWith(flipVideoHorizontal: v),
                            ),
                          ),
                          FilterChip(
                            label: const Text('Vídeo Vert.'),
                            selected: _camera.capabilities.flipVideoVertical,
                            onSelected: (v) => _toggleCapability(
                              (c) => c.copyWith(flipVideoVertical: v),
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
            ),
          if (_ptzFeedback != null)
            Padding(
              padding: const EdgeInsets.all(14),
              child: Text(
                _ptzFeedback!,
                style: const TextStyle(color: AppColors.rose, fontSize: 12),
              ),
            ),
        ],
      ),
    );
  }
}
