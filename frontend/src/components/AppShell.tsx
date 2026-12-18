import { useEffect, useState } from "react";
import {
  Camera,
  Cloud,
  Download,
  HardDrive,
  LayoutGrid,
  LogOut,
  MapPin,
  Radar,
  Shield,
  ShieldCheck,
} from "lucide-react";
import type { Location, User } from "../types";

export type AppTab =
  | "live"
  | "nvrs"
  | "cameras"
  | "discovery"
  | "cloud"
  | "settings";

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

interface AppShellProps {
  user: User;
  activeTab: AppTab;
  onChangeTab: (tab: AppTab) => void;
  locations: Location[];
  selectedLocationId: number | "all";
  onChangeLocation: (id: number | "all") => void;
  onLogout: () => void;
  children: React.ReactNode;
}

export function AppShell({
  user,
  activeTab,
  onChangeTab,
  locations,
  selectedLocationId,
  onChangeLocation,
  onLogout,
  children,
}: AppShellProps) {
  const [installPrompt, setInstallPrompt] =
    useState<BeforeInstallPromptEvent | null>(null);

  useEffect(() => {
    const handler = (e: Event) => {
      e.preventDefault();
      setInstallPrompt(e as BeforeInstallPromptEvent);
    };
    window.addEventListener("beforeinstallprompt", handler);
    return () => window.removeEventListener("beforeinstallprompt", handler);
  }, []);

  const handleInstall = async () => {
    if (!installPrompt) return;
    await installPrompt.prompt();
    await installPrompt.userChoice;
    setInstallPrompt(null);
  };

  const navItems: Array<{
    id: AppTab;
    label: string;
    mobileLabel: string;
    icon: typeof LayoutGrid;
    adminOnly?: boolean;
  }> = [
    { id: "live", label: "Ao Vivo", mobileLabel: "Ao Vivo", icon: LayoutGrid },
    { id: "nvrs", label: "NVRs", mobileLabel: "NVRs", icon: HardDrive },
    {
      id: "cameras",
      label: "Câmeras",
      mobileLabel: "Câmeras",
      icon: Camera,
      adminOnly: true,
    },
    {
      id: "discovery",
      label: "Descobrir Rede",
      mobileLabel: "Buscar",
      icon: Radar,
      adminOnly: true,
    },
    {
      id: "cloud",
      label: "Integrações Cloud",
      mobileLabel: "Cloud",
      icon: Cloud,
      adminOnly: true,
    },
    { id: "settings", label: "Conta", mobileLabel: "Conta", icon: Shield },
  ];

  const visibleNav = navItems.filter(
    (item) => !item.adminOnly || user.role === "admin"
  );

  return (
    <div className="flex min-h-screen flex-col bg-[#0B0E14] text-slate-100">
      {/* Top Bar */}
      <header className="sticky top-0 z-30 border-b border-[#1E2636] bg-[#0B0E14]/95 backdrop-blur-md">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-2.5 px-4 py-3">
          <div className="flex items-center gap-5">
            <div className="flex items-center gap-2.5">
              <img src="/icon.svg" alt="MyCams" className="h-8 w-8" />
              <div>
                <span className="text-base font-bold tracking-tight text-slate-100">
                  MyCams
                </span>
                <span className="ml-2 hidden rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[10px] font-medium text-emerald-400 sm:inline-block">
                  Central
                </span>
              </div>
            </div>

            <nav className="hidden items-center gap-1 md:flex">
              {visibleNav.map((item) => {
                const Icon = item.icon;
                const active = activeTab === item.id;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => onChangeTab(item.id)}
                    className={`flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors ${
                      active
                        ? "bg-[#171E2C] text-sky-400 border border-[#283349]"
                        : "text-slate-400 hover:bg-white/5 hover:text-slate-100"
                    }`}
                  >
                    <Icon className="h-4 w-4" />
                    <span>{item.label}</span>
                  </button>
                );
              })}
            </nav>
          </div>

          <div className="flex items-center gap-2">
            {installPrompt && (
              <button
                type="button"
                onClick={() => void handleInstall()}
                className="flex items-center gap-1.5 rounded-lg border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-1.5 text-xs font-medium text-emerald-300 hover:bg-emerald-500/25"
                title="Instalar MyCams como aplicativo"
              >
                <Download className="h-3.5 w-3.5" />
                <span className="hidden sm:inline">Instalar App</span>
              </button>
            )}

            {activeTab === "live" && locations.length > 0 && (
              <div className="flex items-center gap-1.5 rounded-lg border border-[#1E2636] bg-[#121722] px-2.5 py-1.5">
                <MapPin className="h-3.5 w-3.5 text-sky-400" />
                <select
                  value={
                    selectedLocationId === "all"
                      ? "all"
                      : String(selectedLocationId)
                  }
                  onChange={(e) =>
                    onChangeLocation(
                      e.target.value === "all" ? "all" : Number(e.target.value)
                    )
                  }
                  className="bg-transparent text-xs font-medium text-slate-200 focus:outline-none"
                >
                  <option value="all" className="bg-[#121722]">
                    Todos os Locais
                  </option>
                  {locations.map((loc) => (
                    <option key={loc.id} value={loc.id} className="bg-[#121722]">
                      {loc.name}
                    </option>
                  ))}
                </select>
              </div>
            )}

            <button
              type="button"
              onClick={() => onChangeTab("settings")}
              className="hidden items-center gap-1.5 rounded-lg border border-[#1E2636] bg-[#121722] px-2.5 py-1.5 text-xs text-slate-300 hover:border-slate-600 sm:flex"
            >
              <ShieldCheck className="h-3.5 w-3.5 text-emerald-400" />
              <span>{user.displayName}</span>
            </button>

            <button
              type="button"
              onClick={onLogout}
              className="flex items-center gap-1.5 rounded-lg border border-[#1E2636] bg-[#121722] px-2.5 py-1.5 text-xs text-slate-300 hover:border-rose-500/40 hover:text-rose-300"
              title="Sair"
            >
              <LogOut className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">Sair</span>
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-7xl flex-1 p-4 pb-24 sm:p-6 md:pb-6">
        {children}
      </main>

      {/* Mobile Bottom App Navigation */}
      <nav className="fixed inset-x-0 bottom-0 z-40 border-t border-[#1E2636] bg-[#0B0E14]/95 px-1 pt-1.5 pb-[calc(0.375rem+env(safe-area-inset-bottom))] backdrop-blur-md md:hidden">
        <div className="flex items-center justify-around">
          {visibleNav.map((item) => {
            const Icon = item.icon;
            const active = activeTab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => onChangeTab(item.id)}
                className={`flex min-w-0 flex-1 flex-col items-center gap-0.5 rounded-lg py-1 text-[10px] font-medium ${
                  active ? "text-sky-400" : "text-slate-400"
                }`}
              >
                <Icon className="h-4 w-4 shrink-0" />
                <span className="truncate">{item.mobileLabel}</span>
              </button>
            );
          })}
        </div>
      </nav>
    </div>
  );
}
