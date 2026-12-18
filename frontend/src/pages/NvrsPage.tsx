import { useCallback, useEffect, useMemo, useState } from "react";
import {
  Activity,
  ArrowLeft,
  CheckCircle2,
  FlipHorizontal2,
  FlipVertical2,
  FolderOpen,
  Grid2X2,
  Grid3X3,
  HardDrive,
  Pencil,
  Plus,
  RefreshCw,
  Square,
  Trash2,
} from "lucide-react";
import { api } from "../lib/api";
import { CameraFormModal } from "../components/CameraFormModal";
import { CameraPlayer } from "../components/CameraPlayer";
import { NvrFormModal } from "../components/NvrFormModal";
import { PtzControls } from "../components/PtzControls";
import type {
  Camera,
  CloudAccount,
  Location,
  NVR,
  NVRProbeChannel,
  User,
} from "../types";

interface NvrsPageProps {
  user: User;
  nvrs: NVR[];
  locations: Location[];
  cloudAccounts: CloudAccount[];
  onWorkspaceRefresh: () => void;
}

interface ChannelDraft extends NVRProbeChannel {
  selected: boolean;
  ptz: boolean;
}

export function NvrsPage({
  user,
  nvrs,
  locations,
  cloudAccounts,
  onWorkspaceRefresh,
}: NvrsPageProps) {
  const [selectedNvrId, setSelectedNvrId] = useState<number | null>(null);
  const [activeNvr, setActiveNvr] = useState<NVR | null>(null);
  const [nvrCameras, setNvrCameras] = useState<Camera[]>([]);
  const [loadingDetail, setLoadingDetail] = useState(false);

  const [subTab, setSubTab] = useState<"live" | "channels">("live");
  const [grid, setGrid] = useState<1 | 2 | 3>(2);
  const [focusedCamId, setFocusedCamId] = useState<number | null>(null);
  const [qualities, setQualities] = useState<Record<number, "sub" | "main">>({});

  const [nvrModalOpen, setNvrModalOpen] = useState(false);
  const [editingNvr, setEditingNvr] = useState<NVR | null>(null);
  const [bannerMsg, setBannerMsg] = useState<string | null>(null);

  const [camModalOpen, setCamModalOpen] = useState(false);
  const [editingCam, setEditingCam] = useState<Camera | null>(null);
  const [testingCamId, setTestingCamId] = useState<number | null>(null);
  const [testResults, setTestResults] = useState<
    Record<number, { ok: boolean; details: string }>
  >({});

  // Probe & channel import drawer state
  const [probing, setProbing] = useState(false);
  const [probePanelOpen, setProbePanelOpen] = useState(false);
  const [probeDrafts, setProbeDrafts] = useState<ChannelDraft[]>([]);
  const [syncingChannels, setSyncingChannels] = useState(false);
  const [probeError, setProbeError] = useState<string | null>(null);

  const loadNvrDetail = useCallback(async (id: number) => {
    setLoadingDetail(true);
    try {
      const res = await api.getNVR(id);
      setActiveNvr(res.nvr);
      setNvrCameras(res.cameras);
    } finally {
      setLoadingDetail(false);
    }
  }, []);

  useEffect(() => {
    if (selectedNvrId !== null) {
      void loadNvrDetail(selectedNvrId);
    } else {
      setActiveNvr(null);
      setNvrCameras([]);
      setFocusedCamId(null);
      setProbePanelOpen(false);
    }
  }, [selectedNvrId, loadNvrDetail]);

  const focusedCam = useMemo(
    () => nvrCameras.find((c) => c.id === focusedCamId) ?? null,
    [nvrCameras, focusedCamId]
  );

  const handleDeleteNvr = async (nvr: NVR) => {
    if (
      !window.confirm(
        `Remover o NVR "${nvr.name}" e todas as câmeras/canais vinculados a ele?`
      )
    ) {
      return;
    }
    await api.deleteNVR(nvr.id);
    if (selectedNvrId === nvr.id) {
      setSelectedNvrId(null);
    }
    onWorkspaceRefresh();
  };

  const handleProbeNvr = async () => {
    if (!activeNvr) return;
    setProbing(true);
    setProbeError(null);
    setProbePanelOpen(true);
    try {
      const res = await api.probeNVR(activeNvr.id);
      setActiveNvr(res.nvr);
      const hasAnyConnFlag = res.channels.some((c) => c.connected !== undefined);
      const hasConnTrue = res.channels.some((c) => c.connected === true);

      setProbeDrafts(
        res.channels.map((ch) => ({
          ...ch,
          selected:
            ch.alreadyImported ||
            !hasAnyConnFlag ||
            !hasConnTrue ||
            ch.connected === true,
          ptz: res.nvr.protocol === "dvrip" || res.nvr.brand === "intelbras",
        }))
      );
      onWorkspaceRefresh();
    } catch (err) {
      setProbeError(
        err instanceof Error ? err.message : "Falha ao consultar canais do NVR"
      );
    } finally {
      setProbing(false);
    }
  };

  const handleSyncSelected = async () => {
    if (!activeNvr) return;
    const selected = probeDrafts.filter((d) => d.selected);
    if (selected.length === 0) return;
    setSyncingChannels(true);
    setProbeError(null);
    try {
      await api.syncNVRChannels(
        activeNvr.id,
        selected.map((ch) => ({
          index: ch.index,
          name: ch.name.trim() || `Canal ${ch.number}`,
          ptz: ch.ptz,
          enabled: true,
        }))
      );
      setProbePanelOpen(false);
      await loadNvrDetail(activeNvr.id);
      onWorkspaceRefresh();
    } catch (err) {
      setProbeError(
        err instanceof Error ? err.message : "Erro ao sincronizar canais"
      );
    } finally {
      setSyncingChannels(false);
    }
  };

  const handleTestCam = async (camId: number) => {
    setTestingCamId(camId);
    try {
      const res = await api.testCamera(camId);
      setTestResults((prev) => ({
        ...prev,
        [camId]: { ok: res.ok, details: res.details },
      }));
    } catch (err) {
      setTestResults((prev) => ({
        ...prev,
        [camId]: {
          ok: false,
          details: err instanceof Error ? err.message : "Erro ao testar canal",
        },
      }));
    } finally {
      setTestingCamId(null);
    }
  };

  const handleDeleteCam = async (cam: Camera) => {
    if (!window.confirm(`Remover o canal "${cam.name}"?`)) return;
    await api.deleteCamera(cam.id);
    if (activeNvr) await loadNvrDetail(activeNvr.id);
    onWorkspaceRefresh();
  };

  // ==================== INSIDE NVR VIEW ====================
  if (selectedNvrId !== null) {
    if (loadingDetail && !activeNvr) {
      return (
        <div className="rounded-xl border border-[#1E2636] bg-[#121722] p-10 text-center text-sm text-slate-400">
          Carregando NVR...
        </div>
      );
    }
    if (!activeNvr) return null;

    const gridClass =
      grid === 1
        ? "grid-cols-1"
        : grid === 2
          ? "grid-cols-1 md:grid-cols-2"
          : "grid-cols-1 md:grid-cols-2 xl:grid-cols-3";

    const enabledCameras = nvrCameras.filter((c) => c.enabled);

    return (
      <div className="space-y-5">
        {/* NVR Header */}
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#1E2636] bg-[#121722] p-4">
          <div className="flex flex-wrap items-center gap-3">
            <button
              type="button"
              onClick={() => setSelectedNvrId(null)}
              className="flex items-center gap-1.5 rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-1.5 text-xs font-medium text-slate-200 hover:bg-white/5"
            >
              <ArrowLeft className="h-4 w-4" />
              <span>NVRs</span>
            </button>
            <div>
              <div className="flex items-center gap-2">
                <span
                  className={`h-2.5 w-2.5 rounded-full ${
                    activeNvr.status === "online"
                      ? "bg-emerald-400"
                      : activeNvr.status === "offline"
                        ? "bg-rose-500"
                        : "bg-slate-500"
                  }`}
                />
                <h1 className="text-base font-semibold text-slate-100">
                  {activeNvr.name}
                </h1>
                <span className="font-mono-num rounded bg-sky-500/15 px-2 py-0.5 text-[10px] uppercase text-sky-300">
                  {activeNvr.brand} · {activeNvr.protocol}
                </span>
              </div>
              <p className="font-mono-num text-xs text-slate-400">
                {activeNvr.host}:{activeNvr.port} · {nvrCameras.length} canal(is)
                importado(s) de {activeNvr.channelCount}
                {typeof activeNvr.deviceInfo?.hardware === "string" &&
                activeNvr.deviceInfo.hardware
                  ? ` · HW ${activeNvr.deviceInfo.hardware}`
                  : ""}
              </p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="flex rounded-lg border border-[#1E2636] bg-[#0B0E14] p-0.5 text-xs">
              <button
                type="button"
                onClick={() => {
                  setSubTab("live");
                  setFocusedCamId(null);
                }}
                className={`rounded-md px-3 py-1.5 font-medium ${
                  subTab === "live"
                    ? "bg-[#171E2C] text-sky-400"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Ao Vivo
              </button>
              <button
                type="button"
                onClick={() => {
                  setSubTab("channels");
                  setFocusedCamId(null);
                }}
                className={`rounded-md px-3 py-1.5 font-medium ${
                  subTab === "channels"
                    ? "bg-[#171E2C] text-sky-400"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Canais ({nvrCameras.length})
              </button>
            </div>

            {user.role === "admin" && (
              <button
                type="button"
                onClick={() => void handleProbeNvr()}
                disabled={probing}
                className="flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3.5 py-2 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
              >
                <RefreshCw
                  className={`h-3.5 w-3.5 ${probing ? "animate-spin" : ""}`}
                />
                <span>
                  {probing ? "Detectando..." : "Detectar / Importar Canais"}
                </span>
              </button>
            )}
          </div>
        </div>

        {/* Probe & Channel Sync Panel */}
        {probePanelOpen && user.role === "admin" && (
          <div className="space-y-4 rounded-2xl border border-sky-500/30 bg-[#121722] p-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold text-slate-100">
                  Canais Encontrados no NVR
                </h2>
                <p className="text-xs text-slate-400">
                  Escolha os canais e ajuste os nomes que serão exibidos no MyCams.
                </p>
              </div>
              <button
                type="button"
                onClick={() => setProbePanelOpen(false)}
                className="text-xs text-slate-400 hover:text-slate-200"
              >
                Fechar
              </button>
            </div>

            {probeError && (
              <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 p-3 text-xs text-rose-300">
                {probeError}
              </div>
            )}

            {probing ? (
              <p className="text-xs text-slate-300">
                Consultando NVR ({activeNvr.host}:{activeNvr.controlPort})...
              </p>
            ) : probeDrafts.length > 0 ? (
              <>
                <div className="grid grid-cols-1 gap-2.5 md:grid-cols-2">
                  {probeDrafts.map((ch, idx) => (
                    <div
                      key={ch.index}
                      className="flex flex-wrap items-center gap-2.5 rounded-xl border border-[#1E2636] bg-[#0B0E14] p-3"
                    >
                      <input
                        type="checkbox"
                        checked={ch.selected}
                        onChange={(e) =>
                          setProbeDrafts((prev) =>
                            prev.map((item, i) =>
                              i === idx
                                ? { ...item, selected: e.target.checked }
                                : item
                            )
                          )
                        }
                        className="accent-emerald-500"
                      />
                      <span className="font-mono-num w-14 text-xs text-slate-400">
                        Canal {ch.number}
                      </span>
                      <input
                        value={ch.name}
                        onChange={(e) =>
                          setProbeDrafts((prev) =>
                            prev.map((item, i) =>
                              i === idx
                                ? { ...item, name: e.target.value }
                                : item
                            )
                          )
                        }
                        className="min-w-[140px] flex-1 rounded-lg border border-[#1E2636] bg-[#121722] px-2.5 py-1 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                      />
                      <label className="flex items-center gap-1 text-[11px] text-slate-400">
                        <input
                          type="checkbox"
                          checked={ch.ptz}
                          onChange={(e) =>
                            setProbeDrafts((prev) =>
                              prev.map((item, i) =>
                                i === idx
                                  ? { ...item, ptz: e.target.checked }
                                  : item
                              )
                            )
                          }
                          className="accent-sky-500"
                        />
                        PTZ
                      </label>
                      {ch.connected !== undefined && (
                        <span
                          className={`rounded px-1.5 py-0.5 text-[10px] ${
                            ch.connected
                              ? "bg-emerald-500/15 text-emerald-300"
                              : "bg-slate-700/50 text-slate-400"
                          }`}
                        >
                          {ch.connected ? "Conectado" : "Sem câmera"}
                        </span>
                      )}
                      {ch.alreadyImported && (
                        <span title="Já importado" className="inline-flex items-center">
                          <CheckCircle2 className="h-3.5 w-3.5 text-emerald-400" />
                        </span>
                      )}
                    </div>
                  ))}
                </div>

                <div className="flex justify-end gap-2">
                  <button
                    type="button"
                    onClick={() => void handleSyncSelected()}
                    disabled={
                      syncingChannels || !probeDrafts.some((d) => d.selected)
                    }
                    className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
                  >
                    {syncingChannels
                      ? "Sincronizando..."
                      : "Sincronizar Canais Selecionados"}
                  </button>
                </div>
              </>
            ) : null}
          </div>
        )}

        {/* Sub-tab: LIVE VIEW INSIDE NVR */}
        {subTab === "live" && (
          <>
            {focusedCam ? (
              <div className="space-y-4">
                <button
                  type="button"
                  onClick={() => setFocusedCamId(null)}
                  className="flex items-center gap-2 rounded-lg border border-[#1E2636] bg-[#121722] px-3 py-1.5 text-xs font-medium text-slate-200 hover:bg-white/5"
                >
                  <ArrowLeft className="h-4 w-4" />
                  <span>Voltar aos canais do NVR</span>
                </button>

                <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
                  <div
                    className={
                      focusedCam.capabilities?.ptz
                        ? "lg:col-span-2"
                        : "lg:col-span-3 space-y-3"
                    }
                  >
                    <CameraPlayer
                      camera={focusedCam}
                      quality={qualities[focusedCam.id] ?? "main"}
                      onToggleQuality={() =>
                        setQualities((p) => ({
                          ...p,
                          [focusedCam.id]:
                            (p[focusedCam.id] ?? "main") === "main"
                              ? "sub"
                              : "main",
                        }))
                      }
                      onFallbackToSub={() =>
                        setQualities((p) => ({
                          ...p,
                          [focusedCam.id]: "sub",
                        }))
                      }
                    />
                    {!focusedCam.capabilities?.ptz && user.role === "admin" && (
                      <div className="flex flex-wrap items-center gap-2 rounded-xl border border-[#1E2636] bg-[#121722] px-4 py-2.5 text-xs">
                        <span className="font-medium text-slate-300">
                          Inversão de Vídeo:
                        </span>
                        <button
                          type="button"
                          onClick={async () => {
                            const res = await api.updateCameraCapabilities(
                              focusedCam.id,
                              {
                                ...focusedCam.capabilities,
                                flipVideoHorizontal:
                                  !focusedCam.capabilities?.flipVideoHorizontal,
                              }
                            );
                            setNvrCameras((prev) =>
                              prev.map((c) =>
                                c.id === res.camera.id ? res.camera : c
                              )
                            );
                            onWorkspaceRefresh();
                          }}
                          className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1 font-medium ${
                            focusedCam.capabilities?.flipVideoHorizontal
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
                            const res = await api.updateCameraCapabilities(
                              focusedCam.id,
                              {
                                ...focusedCam.capabilities,
                                flipVideoVertical:
                                  !focusedCam.capabilities?.flipVideoVertical,
                              }
                            );
                            setNvrCameras((prev) =>
                              prev.map((c) =>
                                c.id === res.camera.id ? res.camera : c
                              )
                            );
                            onWorkspaceRefresh();
                          }}
                          className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1 font-medium ${
                            focusedCam.capabilities?.flipVideoVertical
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

                  {focusedCam.capabilities?.ptz && (
                    <div className="lg:col-span-1">
                      <PtzControls
                        camera={focusedCam}
                        canManagePresets={user.role === "admin"}
                        onCameraUpdated={(updated) => {
                          setNvrCameras((prev) =>
                            prev.map((c) => (c.id === updated.id ? updated : c))
                          );
                          onWorkspaceRefresh();
                        }}
                      />
                    </div>
                  )}
                </div>
              </div>
            ) : enabledCameras.length === 0 ? (
              <div className="rounded-xl border border-dashed border-[#1E2636] bg-[#121722]/60 p-10 text-center text-sm text-slate-400">
                Nenhum canal importado neste NVR ainda. Clique em{" "}
                <strong>Detectar / Importar Canais</strong> acima para puxar as
                câmeras do NVR.
              </div>
            ) : (
              <div className="space-y-4">
                <div className="flex items-center justify-end">
                  <div className="flex items-center gap-1 rounded-xl border border-[#1E2636] bg-[#121722] p-1">
                    <button
                      type="button"
                      onClick={() => setGrid(1)}
                      className={`flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs ${
                        grid === 1
                          ? "bg-[#171E2C] text-sky-400"
                          : "text-slate-400"
                      }`}
                    >
                      <Square className="h-3.5 w-3.5" />
                      <span>1x1</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => setGrid(2)}
                      className={`flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs ${
                        grid === 2
                          ? "bg-[#171E2C] text-sky-400"
                          : "text-slate-400"
                      }`}
                    >
                      <Grid2X2 className="h-3.5 w-3.5" />
                      <span>2x2</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => setGrid(3)}
                      className={`flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs ${
                        grid === 3
                          ? "bg-[#171E2C] text-sky-400"
                          : "text-slate-400"
                      }`}
                    >
                      <Grid3X3 className="h-3.5 w-3.5" />
                      <span>3x3</span>
                    </button>
                  </div>
                </div>

                <div className={`grid gap-4 ${gridClass}`}>
                  {enabledCameras.map((cam) => {
                    const defaultQ = grid === 1 ? "main" : "sub";
                    const q = qualities[cam.id] ?? defaultQ;
                    return (
                      <CameraPlayer
                        key={cam.id}
                        camera={cam}
                        quality={q}
                        compact={grid === 3}
                        onToggleQuality={() =>
                          setQualities((p) => ({
                            ...p,
                            [cam.id]: q === "main" ? "sub" : "main",
                          }))
                        }
                        onOpenFocus={() => setFocusedCamId(cam.id)}
                      />
                    );
                  })}
                </div>
              </div>
            )}
          </>
        )}

        {/* Sub-tab: CHANNELS MANAGEMENT */}
        {subTab === "channels" && (
          <div className="space-y-3">
            {nvrCameras.length === 0 ? (
              <div className="rounded-xl border border-[#1E2636] bg-[#121722] p-8 text-center text-sm text-slate-400">
                Nenhum canal cadastrado ainda.
              </div>
            ) : (
              nvrCameras.map((cam) => {
                const tRes = testResults[cam.id];
                return (
                  <div
                    key={cam.id}
                    className="rounded-xl border border-[#1E2636] bg-[#121722] p-4"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-3">
                      <div className="space-y-1">
                        <div className="flex items-center gap-2">
                          <span className="font-mono-num rounded bg-sky-500/15 px-2 py-0.5 text-[11px] font-medium text-sky-300">
                            Canal {cam.channel + 1}
                          </span>
                          <span className="font-semibold text-slate-100">
                            {cam.name}
                          </span>
                        </div>
                        <p className="font-mono-num text-xs text-slate-400">
                          {cam.streamProtocol} · ptz: {cam.controlProtocol}
                        </p>
                      </div>

                      {user.role === "admin" && (
                        <div className="flex items-center gap-2">
                          <button
                            type="button"
                            onClick={() => void handleTestCam(cam.id)}
                            disabled={testingCamId === cam.id}
                            className="flex items-center gap-1.5 rounded-lg border border-[#1E2636] bg-[#171E2C] px-3 py-1.5 text-xs text-slate-200 hover:border-sky-500/40"
                          >
                            <Activity className="h-3.5 w-3.5 text-sky-400" />
                            <span>
                              {testingCamId === cam.id ? "Testando..." : "Testar"}
                            </span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              setEditingCam(cam);
                              setCamModalOpen(true);
                            }}
                            className="rounded-lg border border-[#1E2636] bg-[#171E2C] p-1.5 text-slate-300 hover:text-sky-300"
                            title="Editar canal"
                          >
                            <Pencil className="h-4 w-4" />
                          </button>
                          <button
                            type="button"
                            onClick={() => void handleDeleteCam(cam)}
                            className="rounded-lg border border-[#1E2636] bg-[#171E2C] p-1.5 text-slate-300 hover:text-rose-400"
                            title="Remover canal"
                          >
                            <Trash2 className="h-4 w-4" />
                          </button>
                        </div>
                      )}
                    </div>

                    {tRes && (
                      <div
                        className={`mt-2.5 rounded-lg px-3 py-2 text-xs ${
                          tRes.ok
                            ? "border border-emerald-500/30 bg-emerald-500/10 text-emerald-300"
                            : "border border-rose-500/30 bg-rose-500/10 text-rose-300"
                        }`}
                      >
                        {tRes.details}
                      </div>
                    )}
                  </div>
                );
              })
            )}
          </div>
        )}

        <CameraFormModal
          open={camModalOpen}
          editingCamera={editingCam}
          locations={locations}
          cloudAccounts={cloudAccounts}
          onClose={() => setCamModalOpen(false)}
          onSaved={() => {
            if (activeNvr) void loadNvrDetail(activeNvr.id);
            onWorkspaceRefresh();
          }}
        />
      </div>
    );
  }

  // ==================== NVR LIST VIEW ====================
  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold text-slate-100">
            NVRs e DVRs Centralizados
          </h1>
          <p className="text-xs text-slate-400">
            Cadastre seu NVR (como o NVR iCSee) para importar os canais e abrir as
            câmeras diretamente por aqui ou na visão geral Ao Vivo.
          </p>
        </div>

        {user.role === "admin" && (
          <button
            type="button"
            onClick={() => {
              setEditingNvr(null);
              setNvrModalOpen(true);
            }}
            className="flex items-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500"
          >
            <Plus className="h-4 w-4" />
            <span>Novo NVR</span>
          </button>
        )}
      </div>

      {bannerMsg && (
        <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-3 text-xs text-amber-200">
          {bannerMsg}
        </div>
      )}

      {nvrs.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-[#1E2636] bg-[#121722]/60 px-6 py-16 text-center">
          <div className="mb-3 rounded-2xl bg-slate-800/60 p-4 text-sky-400">
            <HardDrive className="h-8 w-8" />
          </div>
          <h2 className="text-base font-semibold text-slate-100">
            Nenhum NVR cadastrado ainda
          </h2>
          <p className="mt-1 max-w-md text-xs text-slate-400">
            Adicione seu NVR iCSee (ex: <span className="font-mono-num">192.168.1.100</span>)
            para detectar e visualizar todas as câmeras ligadas a ele.
          </p>
          {user.role === "admin" && (
            <button
              type="button"
              onClick={() => {
                setEditingNvr(null);
                setNvrModalOpen(true);
              }}
              className="mt-5 flex items-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500"
            >
              <Plus className="h-4 w-4" />
              <span>Cadastrar NVR</span>
            </button>
          )}
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          {nvrs.map((nvr) => (
            <div
              key={nvr.id}
              className="flex flex-col justify-between gap-4 rounded-2xl border border-[#1E2636] bg-[#121722] p-5"
            >
              <div className="space-y-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2.5">
                    <span
                      className={`h-2.5 w-2.5 rounded-full ${
                        nvr.status === "online"
                          ? "bg-emerald-400"
                          : nvr.status === "offline"
                            ? "bg-rose-500"
                            : "bg-slate-500"
                      }`}
                    />
                    <h2 className="text-base font-semibold text-slate-100">
                      {nvr.name}
                    </h2>
                  </div>
                  <span className="font-mono-num rounded bg-sky-500/15 px-2 py-0.5 text-[11px] uppercase text-sky-300">
                    {nvr.brand} · {nvr.protocol}
                  </span>
                </div>

                <p className="font-mono-num text-xs text-slate-400">
                  {nvr.locationName || "Sem local"} · {nvr.host}:{nvr.port}
                </p>

                <div className="flex flex-wrap items-center gap-2 text-xs text-slate-300">
                  <span className="rounded bg-[#0B0E14] px-2.5 py-1 border border-[#1E2636]">
                    {nvr.cameraCount} câmera(s) ativa(s) / {nvr.channelCount} canais
                  </span>
                  {typeof nvr.deviceInfo?.hardware === "string" &&
                    nvr.deviceInfo.hardware && (
                      <span className="font-mono-num text-[11px] text-slate-400">
                        {nvr.deviceInfo.hardware}
                      </span>
                    )}
                </div>
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 border-t border-[#1E2636] pt-3">
                <button
                  type="button"
                  onClick={() => setSelectedNvrId(nvr.id)}
                  className="flex items-center gap-2 rounded-lg bg-sky-600 px-4 py-2 text-xs font-semibold text-white hover:bg-sky-500"
                >
                  <FolderOpen className="h-4 w-4" />
                  <span>Abrir NVR</span>
                </button>

                {user.role === "admin" && (
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => {
                        setEditingNvr(nvr);
                        setNvrModalOpen(true);
                      }}
                      className="rounded-lg border border-[#1E2636] bg-[#171E2C] p-2 text-slate-300 hover:text-sky-300"
                      title="Editar NVR"
                    >
                      <Pencil className="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleDeleteNvr(nvr)}
                      className="rounded-lg border border-[#1E2636] bg-[#171E2C] p-2 text-slate-300 hover:text-rose-400"
                      title="Remover NVR"
                    >
                      <Trash2 className="h-4 w-4" />
                    </button>
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      <NvrFormModal
        open={nvrModalOpen}
        editingNVR={editingNvr}
        locations={locations}
        onClose={() => setNvrModalOpen(false)}
        onSaved={(saved, syncError) => {
          onWorkspaceRefresh();
          if (syncError) {
            setBannerMsg(
              `NVR "${saved?.name}" cadastrado, mas não foi possível importar canais automaticamente agora: ${syncError}. Abra o NVR e clique em "Detectar / Importar Canais".`
            );
          } else {
            setBannerMsg(null);
          }
          if (saved && !editingNvr) {
            setSelectedNvrId(saved.id);
          }
        }}
      />
    </div>
  );
}
