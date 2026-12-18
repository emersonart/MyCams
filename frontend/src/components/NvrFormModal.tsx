import { useEffect, useState } from "react";
import { X } from "lucide-react";
import { api } from "../lib/api";
import type { DiscoveredDevice, Location, NVR } from "../types";

interface NvrFormModalProps {
  open: boolean;
  editingNVR?: NVR | null;
  prefillDevice?: DiscoveredDevice | null;
  locations: Location[];
  onClose: () => void;
  onSaved: (createdOrUpdated?: NVR, syncError?: string) => void;
}

const NVR_PRESETS: Record<
  string,
  {
    label: string;
    protocol: string;
    port: number;
    controlPort: number;
    hint: string;
  }
> = {
  icsee: {
    label: "iCSee / XMEye NVR (DVRIP 34567)",
    protocol: "dvrip",
    port: 34567,
    controlPort: 34567,
    hint: "Detecta automaticamente a quantidade de canais, títulos configurados e status das câmeras.",
  },
  intelbras: {
    label: "Intelbras NVR / DVR (RTSP + ONVIF)",
    protocol: "rtsp",
    port: 554,
    controlPort: 80,
    hint: "Gera streams RTSP por canal (/cam/realmonitor?channel=N&subtype=0|1).",
  },
  generic: {
    label: "Genérico (RTSP / ONVIF)",
    protocol: "rtsp",
    port: 554,
    controlPort: 80,
    hint: "Informe a quantidade de canais do NVR/DVR.",
  },
};

export function NvrFormModal({
  open,
  editingNVR,
  prefillDevice,
  locations,
  onClose,
  onSaved,
}: NvrFormModalProps) {
  const [name, setName] = useState("");
  const [locationId, setLocationId] = useState("");
  const [brand, setBrand] = useState("icsee");
  const [protocol, setProtocol] = useState("dvrip");
  const [host, setHost] = useState("");
  const [port, setPort] = useState(34567);
  const [controlPort, setControlPort] = useState(34567);
  const [username, setUsername] = useState("admin");
  const [password, setPassword] = useState("");
  const [channelCount, setChannelCount] = useState(4);
  const [autoSyncChannels, setAutoSyncChannels] = useState(true);
  const [enabled, setEnabled] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const applyPreset = (nextBrand: string) => {
    setBrand(nextBrand);
    const p = NVR_PRESETS[nextBrand] ?? NVR_PRESETS.generic;
    setProtocol(p.protocol);
    setPort(p.port);
    setControlPort(p.controlPort);
  };

  useEffect(() => {
    if (!open) return;
    setError(null);
    if (editingNVR) {
      setName(editingNVR.name);
      setLocationId(editingNVR.locationId ? String(editingNVR.locationId) : "");
      setBrand(editingNVR.brand || "icsee");
      setProtocol(editingNVR.protocol || "dvrip");
      setHost(editingNVR.host);
      setPort(editingNVR.port);
      setControlPort(editingNVR.controlPort);
      setUsername(editingNVR.username);
      setPassword("");
      setChannelCount(editingNVR.channelCount || 4);
      setAutoSyncChannels(false);
      setEnabled(editingNVR.enabled);
    } else if (prefillDevice) {
      const b = prefillDevice.suggestedBrand === "intelbras" ? "intelbras" : "icsee";
      setName(prefillDevice.hostName || `NVR ${prefillDevice.ip}`);
      setLocationId(locations[0] ? String(locations[0].id) : "");
      applyPreset(b);
      setHost(prefillDevice.ip);
      setUsername("admin");
      setPassword("");
      setChannelCount(4);
      setAutoSyncChannels(true);
      setEnabled(true);
    } else {
      setName("");
      setLocationId(locations[0] ? String(locations[0].id) : "");
      applyPreset("icsee");
      setHost("");
      setUsername("admin");
      setPassword("");
      setChannelCount(4);
      setAutoSyncChannels(true);
      setEnabled(true);
    }
  }, [open, editingNVR, prefillDevice, locations]);

  if (!open) return null;

  const hint = NVR_PRESETS[brand]?.hint ?? NVR_PRESETS.generic.hint;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    try {
      const payload: Record<string, unknown> = {
        locationId: locationId ? Number(locationId) : null,
        name: name.trim(),
        brand,
        protocol,
        host: host.trim(),
        port: Number(port) || 34567,
        controlPort: Number(controlPort) || 34567,
        username: username.trim() || "admin",
        channelCount: Number(channelCount) || 4,
        enabled,
      };
      if (!editingNVR || password !== "") {
        payload.password = password;
      }
      if (!editingNVR) {
        payload.autoSyncChannels = autoSyncChannels;
      }

      if (editingNVR) {
        const res = await api.updateNVR(editingNVR.id, payload);
        onSaved(res.nvr);
      } else {
        const res = await api.createNVR(payload);
        onSaved(res.nvr, res.syncError);
      }
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao salvar NVR");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-xs">
      <div className="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-2xl border border-[#1E2636] bg-[#121722] p-5 shadow-2xl">
        <div className="flex items-center justify-between border-b border-[#1E2636] pb-3">
          <h2 className="text-base font-semibold text-slate-100">
            {editingNVR ? `Editar NVR: ${editingNVR.name}` : "Adicionar NVR / DVR"}
          </h2>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1.5 text-slate-400 hover:bg-white/5 hover:text-slate-100"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="mt-4 space-y-4">
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Nome do NVR *
              </label>
              <input
                required
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Ex: NVR Principal"
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Local
              </label>
              <select
                value={locationId}
                onChange={(e) => setLocationId(e.target.value)}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              >
                <option value="">Sem local</option>
                {locations.map((l) => (
                  <option key={l.id} value={l.id}>
                    {l.name}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-300">
              Marca / Protocolo
            </label>
            <select
              value={brand}
              onChange={(e) => applyPreset(e.target.value)}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
            >
              {Object.entries(NVR_PRESETS).map(([k, v]) => (
                <option key={k} value={k}>
                  {v.label}
                </option>
              ))}
            </select>
            <p className="mt-1.5 text-xs text-sky-400/90">{hint}</p>
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-4">
            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-medium text-slate-300">
                IP ou Hostname *
              </label>
              <input
                required
                value={host}
                onChange={(e) => setHost(e.target.value)}
                placeholder="192.168.1.100"
                className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Porta Stream
              </label>
              <input
                type="number"
                value={port}
                onChange={(e) => setPort(Number(e.target.value))}
                className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Porta Controle
              </label>
              <input
                type="number"
                value={controlPort}
                onChange={(e) => setControlPort(Number(e.target.value))}
                className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Usuário
              </label>
              <input
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="admin"
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Senha {editingNVR?.hasPassword ? "(manter em branco)" : ""}
              </label>
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder={editingNVR?.hasPassword ? "••••••••" : "Senha do NVR"}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Qtd. Canais
              </label>
              <input
                type="number"
                min={1}
                max={64}
                value={channelCount}
                onChange={(e) => setChannelCount(Number(e.target.value))}
                className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-6 pt-1">
            {!editingNVR && (
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={autoSyncChannels}
                  onChange={(e) => setAutoSyncChannels(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-emerald-500"
                />
                Detectar e importar canais automaticamente ao salvar
              </label>
            )}
            <label className="flex items-center gap-2 text-xs text-slate-300">
              <input
                type="checkbox"
                checked={enabled}
                onChange={(e) => setEnabled(e.target.checked)}
                className="rounded border-slate-600 bg-[#0B0E14] accent-emerald-500"
              />
              NVR ativo
            </label>
          </div>

          {error && (
            <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
              {error}
            </div>
          )}

          <div className="flex justify-end gap-2 border-t border-[#1E2636] pt-4">
            <button
              type="button"
              onClick={onClose}
              className="rounded-lg border border-[#1E2636] px-4 py-2 text-sm text-slate-300 hover:bg-white/5"
            >
              Cancelar
            </button>
            <button
              type="submit"
              disabled={saving}
              className="rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
            >
              {saving ? "Salvando..." : editingNVR ? "Salvar Alterações" : "Cadastrar NVR"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
