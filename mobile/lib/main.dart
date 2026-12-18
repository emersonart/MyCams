import 'package:flutter/material.dart';

import 'data/repositories/auth_repository.dart';
import 'data/repositories/camera_repository.dart';
import 'data/services/mycams_api_service.dart';
import 'data/services/storage_service.dart';
import 'ui/core/theme.dart';
import 'ui/features/auth/view_models/auth_view_model.dart';
import 'ui/features/auth/views/login_view.dart';
import 'ui/features/cameras/view_models/cameras_view_model.dart';
import 'ui/features/cameras/views/home_shell_view.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();

  final apiService = MyCamsApiService();
  final storageService = StorageService();
  final authRepo = AuthRepository(
    apiService: apiService,
    storageService: storageService,
  );
  final cameraRepo = CameraRepository(apiService: apiService);

  final authViewModel = AuthViewModel(authRepository: authRepo)..init();
  final camerasViewModel = CamerasViewModel(cameraRepository: cameraRepo);

  runApp(
    MyCamsApp(
      authViewModel: authViewModel,
      camerasViewModel: camerasViewModel,
    ),
  );
}

class MyCamsApp extends StatelessWidget {
  const MyCamsApp({
    super.key,
    required this.authViewModel,
    required this.camerasViewModel,
  });

  final AuthViewModel authViewModel;
  final CamerasViewModel camerasViewModel;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'MyCams',
      debugShowCheckedModeBanner: false,
      theme: buildMyCamsTheme(),
      home: ListenableBuilder(
        listenable: authViewModel,
        builder: (context, _) {
          if (authViewModel.initializing) {
            return const Scaffold(
              body: Center(child: CircularProgressIndicator()),
            );
          }
          if (authViewModel.user == null) {
            return LoginView(
              viewModel: authViewModel,
              onAuthenticated: () => camerasViewModel.refresh(),
            );
          }
          return HomeShellView(
            authViewModel: authViewModel,
            camerasViewModel: camerasViewModel,
          );
        },
      ),
    );
  }
}
