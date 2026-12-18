import { useState } from "react";
import {
  Activity,
  MapPin,
  Pencil,
  Plus,
  Radar,
  Trash2,
} from "lucide-react";
import { api } from "../lib/api";
import type { Camera, CloudAccount, Location } from "../types";
import { CameraFormModal } from "../components/CameraFormModal";

interface CamerasPageProps {
  cameras: Camera[];
  locations: Location[];
  cloudAccounts: CloudAccount[];
  onRefresh: () => void;
  onGoToDiscovery: () => void;
}

export function CamerasPage({
  cameras,
  locations,
  cloudAccounts,
  onRefresh,
  onGoToDiscovery,
}: CamerasPageProps) {
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Camera | null>(null);
  const [testingId, setTestingId] = useState<number | null>(null);
  const [testResults, setTestResults] = useState<
    Record<number, { ok: boolean; details: string }>
  >({});

  const [newLocName, setNewLocName] = useState("");
  const [newLocType, setNewLocType] = useState<Location["type"]>("local");
  const [locBusy, setLocBusy] = useState(false);

  const handleTest = async (id: number) => {
    setTestingId(id);
    try {
      const res = await api.testCamera(id);
      setTestResults((prev) => ({
        ...prev,
        [id]: {
          ok: res.ok,
          details: res.discoveredStreamUri
            ? `${res.details} · URI: ${res.discoveredStreamUri}`
            : res.details,
        },
      }));
      onRefresh();
    } catch (err) {
      setTestResults((prev) => ({
        ...prev,
        [id]: {
          ok: false,
          details: err instanceof Error ? err.message : "Erro ao testar câmera",
        },
      }));
    } finally {
      setTestingId(null);
    }
  };

  const handleDelete = async (cam: Camera) => {
    if (!window.confirm(`Remover a câmera "${cam.name}"?`)) return;
    await api.deleteCamera(cam.id);
    onRefresh();
  };

  const handleCreateLocation = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newLocName.trim()) return;
    setLocBusy(true);
    try {
      await api.createLocation({ name: newLocName.trim(), type: newLocType });
      setNewLocName("");
      onRefresh();
    } finally {
      setLocBusy(false);
    }
  };

  const handleDeleteLocation = async (loc: Location) => {
    if (!window.confirm(`Remover o local "${loc.name}"?`)) return;
    await api.deleteLocation(loc.id);
    onRefresh();
  };

  return (
    <div className="space-y-8">
      {/* Cameras section */}
      <section className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 className="text-lg font-semibold text-slate-100">
              Câmeras Cadastradas
            </h1>
            <p className="text-xs text-slate-400">
              Credenciais armazenadas no PostgreSQL com criptografia AES-256-GCM e
              sincronizadas no gateway go2rtc.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={onGoToDiscovery}
              className="flex items-center gap-2 rounded-lg border border-[#1E2636] bg-[#171E2C] px-3.5 py-2 text-sm font-medium text-sky-300 hover:border-sky-500/40"
            >
              <Radar className="h-4 w-4" />
              <span>Buscar na Rede</span>
            </button>
            <button
              type="button"
              onClick={() => {
                setEditing(null);
                setModalOpen(true);
              }}
              className="flex items-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500"
            >
              <Plus className="h-4 w-4" />
              <span>Nova Câmera</span>
            </button>
          </div>
        </div>

        {cameras.length === 0 ? (
          <div className="rounded-xl border border-[#1E2636] bg-[#121722] p-8 text-center text-sm text-slate-400">
            Nenhuma câmera cadastrada ainda. Clique em <strong>Nova Câmera</strong>{" "}
            ou use <strong>Descobrir Rede</strong>.
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-3">
            {cameras.map((cam) => {
              const testRes = testResults[cam.id];
              return (
                <div
                  key={cam.id}
                  className="rounded-xl border border-[#1E2636] bg-[#121722] p-4"
                >
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span
                          className={`h-2.5 w-2.5 rounded-full ${
                            cam.status === "online"
                              ? "bg-emerald-400"
                              : cam.status === "offline"
                                ? "bg-rose-500"
                                : "bg-slate-500"
                          }`}
                        />
                        <span className="font-semibold text-slate-100">
                          {cam.name}
                        </span>
                        <span className="rounded bg-white/5 px-2 py-0.5 text-[11px] uppercase text-sky-300">
                          {cam.brand}
                        </span>
                        <span className="font-mono-num rounded bg-[#0B0E14] px-2 py-0.5 text-[11px] text-slate-300 border border-[#1E2636]">
                          {cam.streamProtocol} / ptz:{cam.controlProtocol}
                        </span>
                        {cam.nvrName && (
                          <span className="font-mono-num rounded bg-emerald-500/15 px-2 py-0.5 text-[11px] text-emerald-300">
                            {cam.nvrName} · Canal {cam.channel + 1}
                          </span>
                        )}
                        {!cam.enabled && (
                          <span className="rounded bg-amber-500/15 px-2 py-0.5 text-[11px] text-amber-300">
                            Desativada
                          </span>
                        )}
                      </div>

                      <p className="font-mono-num text-xs text-slate-400">
                        {cam.locationName || "Sem local"} ·{" "}
                        {cam.streamProtocol === "tuya"
                          ? `Tuya ID: ${cam.cloudDeviceId}`
                          : `${cam.host || "URI manual"}:${cam.port}`}
                      </p>
                    </div>

                    <div className="flex items-center gap-2">
                      <button
                        type="button"
                        onClick={() => void handleTest(cam.id)}
                        disabled={testingId === cam.id}
                        className="flex items-center gap-1.5 rounded-lg border border-[#1E2636] bg-[#171E2C] px-3 py-1.5 text-xs font-medium text-slate-200 hover:border-sky-500/40 disabled:opacity-50"
                      >
                        <Activity className="h-3.5 w-3.5 text-sky-400" />
                        <span>
                          {testingId === cam.id ? "Testando..." : "Testar"}
                        </span>
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          setEditing(cam);
                          setModalOpen(true);
                        }}
                        className="rounded-lg border border-[#1E2636] bg-[#171E2C] p-1.5 text-slate-300 hover:text-sky-300"
                        title="Editar"
                      >
                        <Pencil className="h-4 w-4" />
                      </button>
                      <button
                        type="button"
                        onClick={() => void handleDelete(cam)}
                        className="rounded-lg border border-[#1E2636] bg-[#171E2C] p-1.5 text-slate-300 hover:border-rose-500/40 hover:text-rose-400"
                        title="Remover"
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
                    </div>
                  </div>

                  {testRes && (
                    <div
                      className={`mt-3 rounded-lg px-3 py-2 text-xs ${
                        testRes.ok
                          ? "border border-emerald-500/30 bg-emerald-500/10 text-emerald-300"
                          : "border border-rose-500/30 bg-rose-500/10 text-rose-300"
                      }`}
                    >
                      {testRes.details}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </section>

      {/* Locations section */}
      <section className="space-y-4 rounded-2xl border border-[#1E2636] bg-[#121722] p-5">
        <div>
          <h2 className="flex items-center gap-2 text-base font-semibold text-slate-100">
            <MapPin className="h-4 w-4 text-sky-400" />
            <span>Locais / Ambientes</span>
          </h2>
          <p className="text-xs text-slate-400">
            Organize câmeras por casa ou localização (ex: Minha Casa, Casa da Mãe,
            Casa da Irmã).
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          {locations.map((loc) => (
            <div
              key={loc.id}
              className="flex items-center gap-2 rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-1.5 text-xs"
            >
              <span className="font-medium text-slate-200">{loc.name}</span>
              <span className="text-[10px] uppercase text-slate-500">
                {loc.type}
              </span>
              {locations.length > 1 && (
                <button
                  type="button"
                  onClick={() => void handleDeleteLocation(loc)}
                  className="text-slate-500 hover:text-rose-400"
                  title="Remover local"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              )}
            </div>
          ))}
        </div>

        <form onSubmit={handleCreateLocation} className="flex flex-wrap gap-2 pt-1">
          <input
            value={newLocName}
            onChange={(e) => setNewLocName(e.target.value)}
            placeholder="Novo local (ex: Casa da Irmã)"
            className="min-w-[200px] flex-1 rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
          />
          <select
            value={newLocType}
            onChange={(e) => setNewLocType(e.target.value as Location["type"])}
            className="rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
          >
            <option value="local">Rede Local</option>
            <option value="remote_cloud">Remoto (Cloud Tuya/P2P)</option>
            <option value="remote_edge">Remoto (Edge Agent)</option>
          </select>
          <button
            type="submit"
            disabled={locBusy || !newLocName.trim()}
            className="rounded-lg bg-sky-600 px-4 py-2 text-xs font-medium text-white hover:bg-sky-500 disabled:opacity-50"
          >
            Adicionar Local
          </button>
        </form>
      </section>

      <CameraFormModal
        open={modalOpen}
        editingCamera={editing}
        locations={locations}
        cloudAccounts={cloudAccounts}
        onClose={() => setModalOpen(false)}
        onSaved={onRefresh}
      />
    </div>
  );
}
