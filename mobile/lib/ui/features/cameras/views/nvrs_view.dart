import 'package:flutter/material.dart';

import '../../../../domain/models/camera.dart';
import '../../../../domain/models/nvr.dart';
import '../../../core/theme.dart';
import '../view_models/cameras_view_model.dart';
import 'camera_detail_view.dart';

class NvrsView extends StatelessWidget {
  const NvrsView({
    super.key,
    required this.viewModel,
    required this.isAdmin,
  });

  final CamerasViewModel viewModel;
  final bool isAdmin;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: viewModel,
      builder: (context, _) {
        final nvrs = viewModel.nvrs;
        return RefreshIndicator(
          onRefresh: viewModel.refresh,
          child: nvrs.isEmpty
              ? ListView(
                  children: const [
                    Padding(
                      padding: EdgeInsets.all(32),
                      child: Center(
                        child: Text(
                          'Nenhum NVR cadastrado no servidor.',
                          style: TextStyle(color: AppColors.textSecondary),
                        ),
                      ),
                    ),
                  ],
                )
              : ListView.separated(
                  padding: const EdgeInsets.all(12),
                  itemCount: nvrs.length,
                  separatorBuilder: (_, _) => const SizedBox(height: 10),
                  itemBuilder: (context, idx) {
                    final nvr = nvrs[idx];
                    return Card(
                      child: ListTile(
                        contentPadding: const EdgeInsets.symmetric(
                          horizontal: 16,
                          vertical: 8,
                        ),
                        leading: CircleAvatar(
                          backgroundColor: AppColors.surfaceAlt,
                          child: Icon(
                            Icons.dns_rounded,
                            color: nvr.isOnline
                                ? AppColors.emerald
                                : AppColors.textSecondary,
                          ),
                        ),
                        title: Text(
                          nvr.name,
                          style: const TextStyle(fontWeight: FontWeight.w600),
                        ),
                        subtitle: Text(
                          '${nvr.host}:${nvr.port} · ${nvr.cameraCount}/${nvr.channelCount} canais',
                          style: const TextStyle(
                            fontSize: 12,
                            color: AppColors.textSecondary,
                          ),
                        ),
                        trailing: const Icon(Icons.chevron_right_rounded),
                        onTap: () {
                          Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) => _NvrChannelsView(
                                nvr: nvr,
                                viewModel: viewModel,
                                isAdmin: isAdmin,
                              ),
                            ),
                          );
                        },
                      ),
                    );
                  },
                ),
        );
      },
    );
  }
}

class _NvrChannelsView extends StatefulWidget {
  const _NvrChannelsView({
    required this.nvr,
    required this.viewModel,
    required this.isAdmin,
  });

  final Nvr nvr;
  final CamerasViewModel viewModel;
  final bool isAdmin;

  @override
  State<_NvrChannelsView> createState() => _NvrChannelsViewState();
}

class _NvrChannelsViewState extends State<_NvrChannelsView> {
  late Future<({Nvr nvr, List<Camera> cameras})> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.viewModel.repository.fetchNvrDetail(widget.nvr.id);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(widget.nvr.name)),
      body: FutureBuilder(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.connectionState == ConnectionState.waiting) {
            return const Center(child: CircularProgressIndicator());
          }
          if (snapshot.hasError) {
            return Center(
              child: Text(
                'Erro ao carregar canais: ${snapshot.error}',
                style: const TextStyle(color: AppColors.rose),
              ),
            );
          }
          final cams = snapshot.data?.cameras ?? const <Camera>[];
          if (cams.isEmpty) {
            return const Center(
              child: Text(
                'Nenhum canal importado neste NVR.',
                style: TextStyle(color: AppColors.textSecondary),
              ),
            );
          }
          return ListView.separated(
            padding: const EdgeInsets.all(12),
            itemCount: cams.length,
            separatorBuilder: (_, _) => const SizedBox(height: 10),
            itemBuilder: (context, i) {
              final cam = cams[i];
              return Card(
                child: ListTile(
                  leading: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 4,
                    ),
                    decoration: BoxDecoration(
                      color: AppColors.sky.withValues(alpha: 0.15),
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: Text(
                      'CH ${cam.channel + 1}',
                      style: const TextStyle(
                        fontSize: 11,
                        fontWeight: FontWeight.bold,
                        color: AppColors.sky,
                      ),
                    ),
                  ),
                  title: Text(
                    cam.name,
                    style: const TextStyle(fontWeight: FontWeight.w600),
                  ),
                  subtitle: Text(
                    '${cam.streamProtocol.toUpperCase()} · ${cam.capabilities.ptz ? "Com PTZ" : "Fixa"}',
                    style: const TextStyle(
                      fontSize: 12,
                      color: AppColors.textSecondary,
                    ),
                  ),
                  trailing: const Icon(Icons.play_circle_outline_rounded),
                  onTap: () {
                    Navigator.of(context).push(
                      MaterialPageRoute(
                        builder: (_) => CameraDetailView(
                          camera: cam,
                          repository: widget.viewModel.repository,
                          isAdmin: widget.isAdmin,
                          onCameraUpdated: (updated) {
                            widget.viewModel.replaceCamera(updated);
                            setState(() {
                              _future = widget.viewModel.repository
                                  .fetchNvrDetail(widget.nvr.id);
                            });
                          },
                        ),
                      ),
                    );
                  },
                ),
              );
            },
          );
        },
      ),
    );
  }
}
