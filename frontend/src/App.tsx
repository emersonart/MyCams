import { useCallback, useEffect, useState } from "react";
import { AppShell, type AppTab } from "./components/AppShell";
import { api } from "./lib/api";
import { CamerasPage } from "./pages/CamerasPage";
import { CloudAccountsPage } from "./pages/CloudAccountsPage";
import { DiscoveryPage } from "./pages/DiscoveryPage";
import { LiveViewPage } from "./pages/LiveViewPage";
import { LoginPage } from "./pages/LoginPage";
import { NvrsPage } from "./pages/NvrsPage";
import { SettingsPage } from "./pages/SettingsPage";
import { SetupPage } from "./pages/SetupPage";
import type { Camera, CloudAccount, Location, NVR, User } from "./types";

export function App() {
  const [booting, setBooting] = useState(true);
  const [needsSetup, setNeedsSetup] = useState(false);
  const [user, setUser] = useState<User | null>(null);
  const [activeTab, setActiveTab] = useState<AppTab>("live");

  const [locations, setLocations] = useState<Location[]>([]);
  const [nvrs, setNvrs] = useState<NVR[]>([]);
  const [cameras, setCameras] = useState<Camera[]>([]);
  const [cloudAccounts, setCloudAccounts] = useState<CloudAccount[]>([]);
  const [selectedLocationId, setSelectedLocationId] = useState<number | "all">(
    "all"
  );

  const loadWorkspaceData = useCallback(async (currentUser: User) => {
    const [locRes, camRes, nvrRes] = await Promise.all([
      api.listLocations(),
      api.listCameras(),
      api.listNVRs().catch(() => ({ nvrs: [] as NVR[] })),
    ]);
    setLocations(locRes.locations);
    setCameras(camRes.cameras);
    setNvrs(nvrRes.nvrs);

    if (currentUser.role === "admin") {
      try {
        const cloudRes = await api.listCloudAccounts();
        setCloudAccounts(cloudRes.accounts);
      } catch {
        setCloudAccounts([]);
      }
    }
  }, []);

  useEffect(() => {
    let mounted = true;
    const bootstrap = async () => {
      try {
        const status = await api.setupStatus();
        if (!mounted) return;
        if (status.needsSetup) {
          setNeedsSetup(true);
          return;
        }
        try {
          const me = await api.me();
          if (!mounted) return;
          setUser(me.user);
          await loadWorkspaceData(me.user);
        } catch {
          if (mounted) setUser(null);
        }
      } finally {
        if (mounted) setBooting(false);
      }
    };
    void bootstrap();
    return () => {
      mounted = false;
    };
  }, [loadWorkspaceData]);

  const handleAuthenticated = async (loggedUser: User) => {
    setNeedsSetup(false);
    setUser(loggedUser);
    await loadWorkspaceData(loggedUser);
  };

  const handleLogout = async () => {
    await api.logout().catch(() => {});
    setUser(null);
    setCameras([]);
    setNvrs([]);
    setLocations([]);
    setCloudAccounts([]);
    setActiveTab("live");
  };

  if (booting) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[#0B0E14] text-sm text-slate-400">
        Carregando MyCams...
      </div>
    );
  }

  if (needsSetup) {
    return <SetupPage onSuccess={(u) => void handleAuthenticated(u)} />;
  }

  if (!user) {
    return <LoginPage onSuccess={(u) => void handleAuthenticated(u)} />;
  }

  return (
    <AppShell
      user={user}
      activeTab={activeTab}
      onChangeTab={setActiveTab}
      locations={locations}
      selectedLocationId={selectedLocationId}
      onChangeLocation={setSelectedLocationId}
      onLogout={() => void handleLogout()}
    >
      {activeTab === "live" && (
        <LiveViewPage
          user={user}
          cameras={cameras}
          selectedLocationId={selectedLocationId}
          onChangeLocation={setSelectedLocationId}
          onGoToCameras={() => setActiveTab("cameras")}
          onGoToDiscovery={() => setActiveTab("discovery")}
          onCameraUpdated={(updated) =>
            setCameras((prev) =>
              prev.map((c) => (c.id === updated.id ? updated : c))
            )
          }
        />
      )}

      {activeTab === "nvrs" && (
        <NvrsPage
          user={user}
          nvrs={nvrs}
          locations={locations}
          cloudAccounts={cloudAccounts}
          onWorkspaceRefresh={() => void loadWorkspaceData(user)}
        />
      )}

      {activeTab === "cameras" && user.role === "admin" && (
        <CamerasPage
          cameras={cameras}
          locations={locations}
          cloudAccounts={cloudAccounts}
          onRefresh={() => void loadWorkspaceData(user)}
          onGoToDiscovery={() => setActiveTab("discovery")}
        />
      )}

      {activeTab === "discovery" && user.role === "admin" && (
        <DiscoveryPage
          locations={locations}
          cloudAccounts={cloudAccounts}
          onCameraAdded={() => {
            void loadWorkspaceData(user);
            setActiveTab("cameras");
          }}
          onNvrAdded={() => {
            void loadWorkspaceData(user);
            setActiveTab("nvrs");
          }}
        />
      )}

      {activeTab === "cloud" && user.role === "admin" && (
        <CloudAccountsPage
          accounts={cloudAccounts}
          onRefresh={() => void loadWorkspaceData(user)}
        />
      )}

      {activeTab === "settings" && (
        <SettingsPage
          user={user}
          cameras={cameras}
          onUserUpdated={setUser}
        />
      )}
    </AppShell>
  );
}

export default App;
