import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:mycams_mobile/data/repositories/auth_repository.dart';
import 'package:mycams_mobile/data/services/mycams_api_service.dart';
import 'package:mycams_mobile/data/services/storage_service.dart';
import 'package:mycams_mobile/ui/core/theme.dart';
import 'package:mycams_mobile/ui/features/auth/view_models/auth_view_model.dart';
import 'package:mycams_mobile/ui/features/auth/views/login_view.dart';

void main() {
  testWidgets('LoginView renders server URL and credential fields', (
    WidgetTester tester,
  ) async {
    final authRepo = AuthRepository(
      apiService: MyCamsApiService(),
      storageService: StorageService(),
    );
    final authVm = AuthViewModel(authRepository: authRepo);

    await tester.pumpWidget(
      MaterialApp(
        theme: buildMyCamsTheme(),
        home: LoginView(
          viewModel: authVm,
          onAuthenticated: () {},
        ),
      ),
    );

    expect(find.text('MyCams'), findsOneWidget);
    expect(find.byType(TextFormField), findsAtLeastNWidgets(3));
    expect(find.text('Entrar'), findsOneWidget);
  });
}
