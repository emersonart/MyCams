import 'package:flutter/material.dart';

import '../../account/views/account_view.dart';
import '../../auth/view_models/auth_view_model.dart';
import '../view_models/cameras_view_model.dart';
import 'live_grid_view.dart';
import 'nvrs_view.dart';

class HomeShellView extends StatefulWidget {
  const HomeShellView({
    super.key,
    required this.authViewModel,
    required this.camerasViewModel,
  });

  final AuthViewModel authViewModel;
  final CamerasViewModel camerasViewModel;

  @override
  State<HomeShellView> createState() => _HomeShellViewState();
}

class _HomeShellViewState extends State<HomeShellView> {
  int _index = 0;

  @override
  void initState() {
    super.initState();
    widget.camerasViewModel.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final isAdmin = widget.authViewModel.user?.isAdmin ?? false;
    final titles = ['Ao Vivo', 'NVRs', 'Conta'];

    return Scaffold(
      appBar: AppBar(
        title: Text(
          'MyCams · ${titles[_index]}',
          style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
        ),
        actions: [
          if (_index < 2)
            IconButton(
              icon: const Icon(Icons.refresh_rounded),
              onPressed: widget.camerasViewModel.refresh,
            ),
        ],
      ),
      body: IndexedStack(
        index: _index,
        children: [
          LiveGridView(
            viewModel: widget.camerasViewModel,
            isAdmin: isAdmin,
          ),
          NvrsView(
            viewModel: widget.camerasViewModel,
            isAdmin: isAdmin,
          ),
          AccountView(authViewModel: widget.authViewModel),
        ],
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (i) => setState(() => _index = i),
        destinations: const [
          NavigationDestination(
            icon: Icon(Icons.grid_view_outlined),
            selectedIcon: Icon(Icons.grid_view_rounded),
            label: 'Ao Vivo',
          ),
          NavigationDestination(
            icon: Icon(Icons.dns_outlined),
            selectedIcon: Icon(Icons.dns_rounded),
            label: 'NVRs',
          ),
          NavigationDestination(
            icon: Icon(Icons.shield_outlined),
            selectedIcon: Icon(Icons.shield_rounded),
            label: 'Conta',
          ),
        ],
      ),
    );
  }
}
