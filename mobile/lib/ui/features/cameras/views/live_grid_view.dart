import 'dart:async';

import 'package:flutter/material.dart';

import '../../../../domain/models/camera.dart';
import '../../../core/theme.dart';
import '../view_models/cameras_view_model.dart';
import 'camera_detail_view.dart';

class LiveGridView extends StatefulWidget {
  const LiveGridView({
    super.key,
    required this.viewModel,
    required this.isAdmin,
  });

  final CamerasViewModel viewModel;
  final bool isAdmin;

  @override
  State<LiveGridView> createState() => _LiveGridViewState();
}

class _LiveGridViewState extends State<LiveGridView> {
  int _columns = 1;
  int _tick = 0;
  Timer? _snapshotTimer;

  @override
  void initState() {
    super.initState();
    _snapshotTimer = Timer.periodic(const Duration(seconds: 4), (_) {
      if (mounted) setState(() => _tick++);
    });
  }

  @override
  void dispose() {
    _snapshotTimer?.cancel();
    super.dispose();
  }

  void _openCamera(Camera cam) {
    Navigator.of(context).push(
      MaterialPageRoute(
        builder: (_) => CameraDetailView(
          camera: cam,
          repository: widget.viewModel.repository,
          isAdmin: widget.isAdmin,
          onCameraUpdated: widget.viewModel.replaceCamera,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.viewModel,
      builder: (context, _) {
        final vm = widget.viewModel;
        final cams = vm.visibleCameras;

        return Column(
          children: [
            // Location filter chips + grid toggle
            SizedBox(
              height: 48,
              child: Row(
                children: [
                  Expanded(
                    child: ListView(
                      scrollDirection: Axis.horizontal,
                      padding: const EdgeInsets.symmetric(horizontal: 12),
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(right: 8),
                          child: FilterChip(
                            label: const Text('Todos'),
                            selected: vm.selectedLocationId == null,
                            onSelected: (_) => vm.selectLocation(null),
                          ),
                        ),
                        ...vm.locations.map(
                          (loc) => Padding(
                            padding: const EdgeInsets.only(right: 8),
                            child: FilterChip(
                              label: Text(loc.name),
                              selected: vm.selectedLocationId == loc.id,
                              onSelected: (_) => vm.selectLocation(loc.id),
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                  IconButton(
                    icon: Icon(
                      _columns == 1
                          ? Icons.grid_view_rounded
                          : Icons.view_agenda_outlined,
                    ),
                    tooltip: _columns == 1 ? 'Grade 2 colunas' : 'Lista 1 coluna',
                    onPressed: () =>
                        setState(() => _columns = _columns == 1 ? 2 : 1),
                  ),
                ],
              ),
            ),

            Expanded(
              child: RefreshIndicator(
                onRefresh: vm.refresh,
                child: vm.loading && cams.isEmpty
                    ? const Center(child: CircularProgressIndicator())
                    : vm.error != null && cams.isEmpty
                        ? ListView(
                            children: [
                              Padding(
                                padding: const EdgeInsets.all(24),
                                child: Text(
                                  'Erro: ${vm.error}',
                                  style: const TextStyle(color: AppColors.rose),
                                ),
                              ),
                            ],
                          )
                        : cams.isEmpty
                            ? ListView(
                                children: const [
                                  Padding(
                                    padding: EdgeInsets.all(32),
                                    child: Center(
                                      child: Text(
                                        'Nenhuma câmera ativa encontrada.',
                                        style: TextStyle(
                                          color: AppColors.textSecondary,
                                        ),
                                      ),
                                    ),
                                  ),
                                ],
                              )
                            : GridView.builder(
                                padding: const EdgeInsets.all(12),
                                gridDelegate:
                                    SliverGridDelegateWithFixedCrossAxisCount(
                                  crossAxisCount: _columns,
                                  mainAxisSpacing: 12,
                                  crossAxisSpacing: 12,
                                  childAspectRatio: _columns == 1 ? 16 / 10 : 16 / 12,
                                ),
                                itemCount: cams.length,
                                itemBuilder: (context, index) {
                                  final cam = cams[index];
                                  return _CameraTile(
                                    camera: cam,
                                    snapshotUrl: vm.repository.api.snapshotUrl(
                                      cam.id,
                                      quality: 'sub',
                                      cacheBust: _tick,
                                    ),
                                    headers: vm.repository.api.authHeaders,
                                    onTap: () => _openCamera(cam),
                                  );
                                },
                              ),
              ),
            ),
          ],
        );
      },
    );
  }
}

class _CameraTile extends StatelessWidget {
  const _CameraTile({
    required this.camera,
    required this.snapshotUrl,
    required this.headers,
    required this.onTap,
  });

  final Camera camera;
  final String snapshotUrl;
  final Map<String, String> headers;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final transform = Matrix4.identity();
    if (camera.capabilities.flipVideoHorizontal) {
      transform.scaleByDouble(-1.0, 1.0, 1.0, 1.0);
    }
    if (camera.capabilities.flipVideoVertical) {
      transform.scaleByDouble(1.0, -1.0, 1.0, 1.0);
    }

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(14),
      child: Card(
        clipBehavior: Clip.antiAlias,
        child: Stack(
          fit: StackFit.expand,
          children: [
            Container(
              color: Colors.black,
              child: Transform(
                alignment: Alignment.center,
                transform: transform,
                child: Image.network(
                  snapshotUrl,
                  headers: headers,
                  fit: BoxFit.cover,
                  gaplessPlayback: true,
                  errorBuilder: (_, _, _) => const Center(
                    child: Icon(
                      Icons.videocam_off_outlined,
                      color: AppColors.textSecondary,
                      size: 32,
                    ),
                  ),
                ),
              ),
            ),
            Positioned(
              left: 0,
              right: 0,
              bottom: 0,
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    begin: Alignment.bottomCenter,
                    end: Alignment.topCenter,
                    colors: [
                      Colors.black.withValues(alpha: 0.85),
                      Colors.transparent,
                    ],
                  ),
                ),
                child: Row(
                  children: [
                    Container(
                      width: 8,
                      height: 8,
                      decoration: BoxDecoration(
                        shape: BoxShape.circle,
                        color: camera.isOnline
                            ? AppColors.emerald
                            : AppColors.textSecondary,
                      ),
                    ),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text(
                        camera.name,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 13,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                    if (camera.capabilities.ptz)
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 6,
                          vertical: 2,
                        ),
                        decoration: BoxDecoration(
                          color: AppColors.sky.withValues(alpha: 0.2),
                          borderRadius: BorderRadius.circular(6),
                        ),
                        child: const Text(
                          'PTZ',
                          style: TextStyle(
                            fontSize: 10,
                            fontWeight: FontWeight.bold,
                            color: AppColors.sky,
                          ),
                        ),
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
}
