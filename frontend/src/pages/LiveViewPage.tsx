import { useCallback, useEffect, useMemo, useState } from "react";
import {
  ArrowLeft,
  Bookmark,
  FlipHorizontal2,
  FlipVertical2,
  Grid2X2,
  Grid3X3,
  Plus,
  Radar,
  Square,
  Trash2,
  Video,
} from "lucide-react";
import { CameraPlayer } from "../components/CameraPlayer";
import { PtzControls } from "../components/PtzControls";
import { api } from "../lib/api";
import type { Camera, Layout, User } from "../types";

interface LiveViewPageProps {
  user: User;
  cameras: Camera[];
  selectedLocationId: number | "all";
  onChangeLocation?: (id: number | "all") => void;
  onGoToCameras: () => void;
  onGoToDiscovery: () => void;
  onCameraUpdated?: (cam: Camera) => void;
}

type GridMode = 1 | 2 | 3;

export function LiveViewPage({
  user,
  cameras,
  selectedLocationId,
  onChangeLocation,
  onGoToCameras,
  onGoToDiscovery,
  onCameraUpdated,
}: LiveViewPageProps) {
  const [grid, setGrid] = useState<GridMode>(2);
  const [focusedCameraId, setFocusedCameraId] = useState<number | null>(null);
  const [qualities, setQualities] = useState<Record<number, "sub" | "main">>({});
  const [layouts, setLayouts] = useState<Layout[]>([]);
  const [savingLayout, setSavingLayout] = useState(false);

  const loadLayouts = useCallback(async () => {
    try {
      const res = await api.listLayouts();
      setLayouts(res.layouts);
    } catch {
      // ignore
    }
  }, []);

  useEffect(() => {
    void loadLayouts();
  }, [loadLayouts]);

  const handleSaveLayout = async () => {
    const name = window.prompt("Nome do mosaico (ex: Área Externa 2x2):");
    if (!name || !name.trim()) return;
    setSavingLayout(true);
    try {
      await api.createLayout(name.trim(), {
        grid,
        locationId: selectedLocationId,
      });
      await loadLayouts();
    } finally {
      setSavingLayout(false);
    }
  };

  const handleApplyLayout = (layout: Layout) => {
    if (layout.gridConfig?.grid) {
      setGrid(layout.gridConfig.grid);
    }
    if (layout.gridConfig?.locationId !== undefined && onChangeLocation) {
      onChangeLocation(layout.gridConfig.locationId);
    }
  };

  const handleDeleteLayout = async (id: number) => {
    await api.deleteLayout(id);
    await loadLayouts();
  };

  const visibleCameras = useMemo(() => {
    return cameras.filter((c) => {
      if (!c.enabled) return false;
      if (selectedLocationId !== "all" && c.locationId !== selectedLocationId) {
        return false;
      }
      return true;
    });
  }, [cameras, selectedLocationId]);

  const focusedCamera = useMemo(
    () => visibleCameras.find((c) => c.id === focusedCameraId) ?? null,
    [visibleCameras, focusedCameraId]
  );

  const toggleQuality = (cameraId: number, defaultQuality: "sub" | "main") => {
    setQualities((prev) => {
      const cur = prev[cameraId] ?? defaultQuality;
      return { ...prev, [cameraId]: cur === "main" ? "sub" : "main" };
    });
  };

  if (visibleCameras.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-[#1E2636] bg-[#121722]/60 px-6 py-16 text-center">
        <div className="mb-3 rounded-2xl bg-slate-800/60 p-4 text-sky-400">
          <Video className="h-8 w-8" />
        </div>
        <h2 className="text-base font-semibold text-slate-100">
          Nenhuma câmera ativa para exibir
        </h2>
        <p className="mt-1 max-w-md text-xs text-slate-400">
          Cadastre uma câmera iCSee, Intelbras, Yoosee, RTSP ou Tuya/Nova Digital, ou
          use o scanner de rede para detectar câmeras locais automaticamente.
        </p>
        {user.role === "admin" && (
          <div className="mt-5 flex flex-wrap items-center justify-center gap-3">
            <button
              type="button"
              onClick={onGoToDiscovery}
              className="flex items-center gap-2 rounded-lg bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-500"
            >
              <Radar className="h-4 w-4" />
              <span>Buscar na Rede</span>
            </button>
            <button
              type="button"
              onClick={onGoToCameras}
              className="flex items-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500"
            >
              <Plus className="h-4 w-4" />
              <span>Adicionar Manualmente</span>
            </button>
          </div>
        )}
      </div>
    );
  }

  if (focusedCamera) {
    const q = qualities[focusedCamera.id] ?? "main";
    return (
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <button
            type="button"
            onClick={() => setFocusedCameraId(null)}
            className="flex items-center gap-2 rounded-lg border border-[#1E2636] bg-[#121722] px-3 py-1.5 text-xs font-medium text-slate-200 hover:bg-white/5"
          >
            <ArrowLeft className="h-4 w-4" />
            <span>Voltar para o mosaico</span>
          </button>

          <div className="flex items-center gap-2">
            <span className="text-xs text-slate-400">
              {focusedCamera.locationName || "Sem local"} ·{" "}
              <span className="font-mono-num uppercase text-slate-300">
                {focusedCamera.streamProtocol}
              </span>
            </span>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <div className={focusedCamera.capabilities?.ptz ? "lg:col-span-2" : "lg:col-span-3 space-y-3"}>
            <CameraPlayer
              camera={focusedCamera}
              quality={q}
              onToggleQuality={() => toggleQuality(focusedCamera.id, "main")}
              onFallbackToSub={() =>
                setQualities((prev) => ({
                  ...prev,
                  [focusedCamera.id]: "sub",
                }))
              }
            />

            {!focusedCamera.capabilities?.ptz && user.role === "admin" && (
              <div className="flex flex-wrap items-center gap-2 rounded-xl border border-[#1E2636] bg-[#121722] px-4 py-2.5 text-xs">
                <span className="font-medium text-slate-300">Inversão de Vídeo:</span>
                <button
                  type="button"
                  onClick={async () => {
                    const res = await api.updateCameraCapabilities(focusedCamera.id, {
                      ...focusedCamera.capabilities,
                      flipVideoHorizontal: !focusedCamera.capabilities?.flipVideoHorizontal,
                    });
                    onCameraUpdated?.(res.camera);
                  }}
                  className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1 font-medium ${
                    focusedCamera.capabilities?.flipVideoHorizontal
                      ? "border-emerald-500/40 bg-emerald-500/20 text-emerald-300"
                      : "border-[#1E2636] bg-[#171E2C] text-slate-300"
                  }`}
                >
                  <FlipHorizontal2 className="h-3.5 w-3.5" />
                  <span>Horizontal</span>
                </button>
                <button
                  type="button"
                  onClick={async () => {
                    const res = await api.updateCameraCapabilities(focusedCamera.id, {
                      ...focusedCamera.capabilities,
                      flipVideoVertical: !focusedCamera.capabilities?.flipVideoVertical,
                    });
                    onCameraUpdated?.(res.camera);
                  }}
                  className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1 font-medium ${
                    focusedCamera.capabilities?.flipVideoVertical
                      ? "border-emerald-500/40 bg-emerald-500/20 text-emerald-300"
                      : "border-[#1E2636] bg-[#171E2C] text-slate-300"
                  }`}
                >
                  <FlipVertical2 className="h-3.5 w-3.5" />
                  <span>Vertical</span>
                </button>
              </div>
            )}
          </div>

          {focusedCamera.capabilities?.ptz && (
            <div className="lg:col-span-1">
              <PtzControls
                camera={focusedCamera}
                canManagePresets={user.role === "admin"}
                onCameraUpdated={onCameraUpdated}
              />
            </div>
          )}
        </div>
      </div>
    );
  }

  const gridClass =
    grid === 1
      ? "grid-cols-1"
      : grid === 2
        ? "grid-cols-1 md:grid-cols-2"
        : "grid-cols-1 md:grid-cols-2 xl:grid-cols-3";

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold text-slate-100">
            Monitoramento Ao Vivo
          </h1>
          <p className="text-xs text-slate-400">
            {visibleCameras.length} câmera(s) · Mosaico em SD para economia de banda
            (HD automático ao abrir em foco)
          </p>
        </div>

        <div className="flex items-center gap-1 rounded-xl border border-[#1E2636] bg-[#121722] p-1">
          <button
            type="button"
            onClick={() => setGrid(1)}
            className={`flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium ${
              grid === 1
                ? "bg-[#171E2C] text-sky-400"
                : "text-slate-400 hover:text-slate-200"
            }`}
            title="Grade 1x1"
          >
            <Square className="h-3.5 w-3.5" />
            <span>1x1</span>
          </button>
          <button
            type="button"
            onClick={() => setGrid(2)}
            className={`flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium ${
              grid === 2
                ? "bg-[#171E2C] text-sky-400"
                : "text-slate-400 hover:text-slate-200"
            }`}
            title="Grade 2x2"
          >
            <Grid2X2 className="h-3.5 w-3.5" />
            <span>2x2</span>
          </button>
          <button
            type="button"
            onClick={() => setGrid(3)}
            className={`flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium ${
              grid === 3
                ? "bg-[#171E2C] text-sky-400"
                : "text-slate-400 hover:text-slate-200"
            }`}
            title="Grade 3x3"
          >
            <Grid3X3 className="h-3.5 w-3.5" />
            <span>3x3</span>
          </button>
        </div>
      </div>

      {/* Saved layouts bar */}
      <div className="flex flex-wrap items-center gap-2">
        <span className="flex items-center gap-1 text-xs text-slate-400">
          <Bookmark className="h-3.5 w-3.5 text-sky-400" />
          <span>Mosaicos:</span>
        </span>
        {layouts.map((l) => (
          <div
            key={l.id}
            className="flex items-center rounded-lg border border-[#1E2636] bg-[#121722] text-xs"
          >
            <button
              type="button"
              onClick={() => handleApplyLayout(l)}
              className="px-2.5 py-1 text-slate-200 hover:text-sky-300"
            >
              {l.name}
            </button>
            <button
              type="button"
              onClick={() => void handleDeleteLayout(l.id)}
              className="border-l border-[#1E2636] px-1.5 py-1 text-slate-500 hover:text-rose-400"
              title="Remover mosaico"
            >
              <Trash2 className="h-3 w-3" />
            </button>
          </div>
        ))}
        <button
          type="button"
          onClick={() => void handleSaveLayout()}
          disabled={savingLayout}
          className="flex items-center gap-1 rounded-lg border border-dashed border-[#283349] px-2.5 py-1 text-xs text-slate-300 hover:border-sky-500/50 hover:text-sky-300"
        >
          <Plus className="h-3 w-3" />
          <span>Salvar view</span>
        </button>
      </div>

      <div className={`grid gap-4 ${gridClass}`}>
        {visibleCameras.map((cam) => {
          const defaultQ = grid === 1 ? "main" : "sub";
          const q = qualities[cam.id] ?? defaultQ;
          return (
            <CameraPlayer
              key={cam.id}
              camera={cam}
              quality={q}
              compact={grid === 3}
              onToggleQuality={() => toggleQuality(cam.id, defaultQ)}
              onOpenFocus={() => setFocusedCameraId(cam.id)}
            />
          );
        })}
      </div>
    </div>
  );
}
