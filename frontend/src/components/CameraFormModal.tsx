import { useEffect, useState } from "react";
import { X } from "lucide-react";
import { api } from "../lib/api";
import type { Camera, CloudAccount, DiscoveredDevice, Location } from "../types";

interface CameraFormModalProps {
  open: boolean;
  editingCamera?: Camera | null;
  prefillDevice?: DiscoveredDevice | null;
  locations: Location[];
  cloudAccounts: CloudAccount[];
  onClose: () => void;
  onSaved: () => void;
}

const BRAND_PRESETS: Record<
  string,
  {
    label: string;
    streamProtocol: string;
    controlProtocol: string;
    port: number;
    controlPort: number;
    hint: string;
  }
> = {
  icsee: {
    label: "iCSee / XMEye (DVRIP)",
    streamProtocol: "dvrip",
    controlProtocol: "dvrip",
    port: 34567,
    controlPort: 34567,
    hint: "Usa porta TCP 34567 nativa para vídeo HD/SD e PTZ sem depender de ONVIF.",
  },
  intelbras: {
    label: "Intelbras (RTSP + ONVIF)",
    streamProtocol: "rtsp",
    controlProtocol: "onvif",
    port: 554,
    controlPort: 80,
    hint: "URI típica Intelbras: rtsp://IP:554/cam/realmonitor?channel=1&subtype=0",
  },
  yoosee: {
    label: "Yoosee (RTSP + ONVIF)",
    streamProtocol: "rtsp",
    controlProtocol: "onvif",
    port: 554,
    controlPort: 5000,
    hint: "URI típica Yoosee: rtsp://IP:554/onvif1 (HD) e /onvif2 (SD).",
  },
  tuya: {
    label: "Nova Digital / Smart Life / Tuya (Remota)",
    streamProtocol: "tuya",
    controlProtocol: "none",
    port: 443,
    controlPort: 0,
    hint: "Puxa direto da nuvem Tuya sem precisar de PC na casa remota.",
  },
  generic: {
    label: "Genérica (RTSP / ONVIF)",
    streamProtocol: "rtsp",
    controlProtocol: "onvif",
    port: 554,
    controlPort: 80,
    hint: "Informe manualmente as URIs RTSP ou conecte via ONVIF.",
  },
};

export function CameraFormModal({
  open,
  editingCamera,
  prefillDevice,
  locations,
  cloudAccounts,
  onClose,
  onSaved,
}: CameraFormModalProps) {
  const [name, setName] = useState("");
  const [locationId, setLocationId] = useState<string>("");
  const [brand, setBrand] = useState("icsee");
  const [streamProtocol, setStreamProtocol] = useState("dvrip");
  const [controlProtocol, setControlProtocol] = useState("dvrip");
  const [host, setHost] = useState("");
  const [port, setPort] = useState(34567);
  const [controlPort, setControlPort] = useState(34567);
  const [username, setUsername] = useState("admin");
  const [password, setPassword] = useState("");
  const [mainStreamUri, setMainStreamUri] = useState("");
  const [subStreamUri, setSubStreamUri] = useState("");
  const [channel, setChannel] = useState(0);
  const [cloudAccountId, setCloudAccountId] = useState<string>("");
  const [cloudDeviceId, setCloudDeviceId] = useState("");
  const [ptzEnabled, setPtzEnabled] = useState(true);
  const [invertPtzH, setInvertPtzH] = useState(false);
  const [invertPtzV, setInvertPtzV] = useState(false);
  const [flipVideoH, setFlipVideoH] = useState(false);
  const [flipVideoV, setFlipVideoV] = useState(false);
  const [enabled, setEnabled] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setError(null);
    if (editingCamera) {
      setName(editingCamera.name);
      setLocationId(editingCamera.locationId ? String(editingCamera.locationId) : "");
      setBrand(editingCamera.brand || "generic");
      setStreamProtocol(editingCamera.streamProtocol);
      setControlProtocol(editingCamera.controlProtocol);
      setHost(editingCamera.host);
      setPort(editingCamera.port);
      setControlPort(editingCamera.controlPort);
      setUsername(editingCamera.username);
      setPassword("");
      setMainStreamUri(editingCamera.mainStreamUri);
      setSubStreamUri(editingCamera.subStreamUri);
      setChannel(editingCamera.channel);
      setCloudAccountId(
        editingCamera.cloudAccountId ? String(editingCamera.cloudAccountId) : ""
      );
      setCloudDeviceId(editingCamera.cloudDeviceId);
      setPtzEnabled(editingCamera.capabilities?.ptz ?? false);
      setInvertPtzH(editingCamera.capabilities?.invertPtzHorizontal ?? false);
      setInvertPtzV(editingCamera.capabilities?.invertPtzVertical ?? false);
      setFlipVideoH(editingCamera.capabilities?.flipVideoHorizontal ?? false);
      setFlipVideoV(editingCamera.capabilities?.flipVideoVertical ?? false);
      setEnabled(editingCamera.enabled);
    } else if (prefillDevice) {
      const b = prefillDevice.suggestedBrand || "generic";
      setName(prefillDevice.hostName || `Câmera ${prefillDevice.ip}`);
      setLocationId(locations[0] ? String(locations[0].id) : "");
      setBrand(b);
      setStreamProtocol(prefillDevice.suggestedStreamProtocol || "rtsp");
      setControlProtocol(prefillDevice.suggestedControlProtocol || "onvif");
      setHost(prefillDevice.ip);
      setPort(prefillDevice.suggestedPort || 554);
      setControlPort(prefillDevice.suggestedControlPort || 80);
      setUsername("admin");
      setPassword("");
      setMainStreamUri("");
      setSubStreamUri("");
      setChannel(0);
      setCloudAccountId("");
      setCloudDeviceId("");
      setPtzEnabled(prefillDevice.suggestedControlProtocol !== "none");
      setInvertPtzH(false);
      setInvertPtzV(false);
      setFlipVideoH(false);
      setFlipVideoV(false);
      setEnabled(true);
    } else {
      setName("");
      setLocationId(locations[0] ? String(locations[0].id) : "");
      applyBrandPreset("icsee");
      setHost("");
      setUsername("admin");
      setPassword("");
      setMainStreamUri("");
      setSubStreamUri("");
      setChannel(0);
      setCloudAccountId(cloudAccounts[0] ? String(cloudAccounts[0].id) : "");
      setCloudDeviceId("");
      setInvertPtzH(false);
      setInvertPtzV(false);
      setFlipVideoH(false);
      setFlipVideoV(false);
      setEnabled(true);
    }
  }, [open, editingCamera, prefillDevice, locations, cloudAccounts]);

  const applyBrandPreset = (nextBrand: string) => {
    setBrand(nextBrand);
    const preset = BRAND_PRESETS[nextBrand] ?? BRAND_PRESETS.generic;
    setStreamProtocol(preset.streamProtocol);
    setControlProtocol(preset.controlProtocol);
    setPort(preset.port);
    setControlPort(preset.controlPort);
    setPtzEnabled(preset.controlProtocol !== "none");
  };

  if (!open) return null;

  const isTuya = streamProtocol === "tuya";
  const hint = BRAND_PRESETS[brand]?.hint ?? BRAND_PRESETS.generic.hint;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    try {
      const payload: Record<string, unknown> = {
        locationId: locationId ? Number(locationId) : null,
        name: name.trim(),
        brand,
        streamProtocol,
        controlProtocol,
        host: host.trim(),
        port: Number(port) || 554,
        controlPort: Number(controlPort) || 0,
        username: username.trim(),
        mainStreamUri: mainStreamUri.trim(),
        subStreamUri: subStreamUri.trim(),
        channel: Number(channel) || 0,
        cloudAccountId: cloudAccountId ? Number(cloudAccountId) : null,
        cloudDeviceId: cloudDeviceId.trim(),
        capabilities: {
          ptz: ptzEnabled,
          twoWayAudio: streamProtocol === "dvrip" || streamProtocol === "tuya",
          presets: ptzEnabled && (controlProtocol === "dvrip" || controlProtocol === "onvif"),
          hdSd: !isTuya,
          invertPtzHorizontal: invertPtzH,
          invertPtzVertical: invertPtzV,
          flipVideoHorizontal: flipVideoH,
          flipVideoVertical: flipVideoV,
        },
        enabled,
      };
      if (!editingCamera || password !== "") {
        payload.password = password;
      }

      if (editingCamera) {
        await api.updateCamera(editingCamera.id, payload);
      } else {
        await api.createCamera(payload);
      }
      onSaved();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao salvar câmera");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-xs">
      <div className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl border border-[#1E2636] bg-[#121722] p-5 shadow-2xl">
        <div className="flex items-center justify-between border-b border-[#1E2636] pb-3">
          <h2 className="text-base font-semibold text-slate-100">
            {editingCamera ? `Editar: ${editingCamera.name}` : "Adicionar Câmera"}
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
                Nome da Câmera *
              </label>
              <input
                required
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Ex: Garagem Frente"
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
              Marca / Perfil
            </label>
            <select
              value={brand}
              onChange={(e) => applyBrandPreset(e.target.value)}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
            >
              {Object.entries(BRAND_PRESETS).map(([key, item]) => (
                <option key={key} value={key}>
                  {item.label}
                </option>
              ))}
            </select>
            <p className="mt-1.5 text-xs text-sky-400/90">{hint}</p>
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Protocolo de Mídia
              </label>
              <select
                value={streamProtocol}
                onChange={(e) => setStreamProtocol(e.target.value)}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              >
                <option value="dvrip">DVRIP (iCSee / XMEye)</option>
                <option value="rtsp">RTSP</option>
                <option value="onvif">ONVIF</option>
                <option value="tuya">Tuya / Smart Life (Cloud)</option>
              </select>
            </div>

            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Protocolo de Controle (PTZ)
              </label>
              <select
                value={controlProtocol}
                onChange={(e) => {
                  setControlProtocol(e.target.value);
                  setPtzEnabled(e.target.value !== "none");
                }}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              >
                <option value="dvrip">DVRIP (TCP 34567)</option>
                <option value="onvif">ONVIF PTZ</option>
                <option value="none">Sem PTZ</option>
              </select>
            </div>
          </div>

          {isTuya ? (
            <div className="grid grid-cols-1 gap-4 rounded-xl border border-[#1E2636] bg-[#0B0E14]/60 p-3 sm:grid-cols-2">
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Conta Cloud Tuya
                </label>
                <select
                  value={cloudAccountId}
                  onChange={(e) => setCloudAccountId(e.target.value)}
                  className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                >
                  <option value="">Selecione uma conta...</option>
                  {cloudAccounts.map((acc) => (
                    <option key={acc.id} value={acc.id}>
                      {acc.label} ({acc.region.toUpperCase()})
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Device ID (Tuya)
                </label>
                <input
                  value={cloudDeviceId}
                  onChange={(e) => setCloudDeviceId(e.target.value)}
                  placeholder="Ex: eb1234abcd5678ef"
                  className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
            </div>
          ) : (
            <>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-4">
                <div className="sm:col-span-2">
                  <label className="mb-1 block text-xs font-medium text-slate-300">
                    IP ou Hostname *
                  </label>
                  <input
                    required={!mainStreamUri}
                    value={host}
                    onChange={(e) => setHost(e.target.value)}
                    placeholder="192.168.1.120"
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
                    Senha {editingCamera?.hasPassword ? "(manter em branco)" : ""}
                  </label>
                  <input
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder={editingCamera?.hasPassword ? "••••••••" : "Senha da câmera"}
                    className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-medium text-slate-300">
                    Canal (DVR/NVR)
                  </label>
                  <input
                    type="number"
                    min={0}
                    value={channel}
                    onChange={(e) => setChannel(Number(e.target.value))}
                    className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label className="mb-1 block text-xs font-medium text-slate-300">
                    URI Stream Principal HD (opcional)
                  </label>
                  <input
                    value={mainStreamUri}
                    onChange={(e) => setMainStreamUri(e.target.value)}
                    placeholder="rtsp://192.168.1.120:554/..."
                    className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-medium text-slate-300">
                    URI Sub-stream SD (opcional)
                  </label>
                  <input
                    value={subStreamUri}
                    onChange={(e) => setSubStreamUri(e.target.value)}
                    placeholder="rtsp://192.168.1.120:554/..."
                    className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                  />
                </div>
              </div>
            </>
          )}

          <div className="space-y-2.5 pt-1">
            <div className="flex flex-wrap items-center gap-6">
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={ptzEnabled}
                  onChange={(e) => setPtzEnabled(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-emerald-500"
                />
                Habilitar controle PTZ na interface
              </label>
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={enabled}
                  onChange={(e) => setEnabled(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-emerald-500"
                />
                Câmera ativa
              </label>
            </div>

            <div className="grid grid-cols-1 gap-2 rounded-xl border border-[#1E2636] bg-[#0B0E14]/60 p-3 sm:grid-cols-2">
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={invertPtzH}
                  onChange={(e) => setInvertPtzH(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-sky-500"
                />
                Inverter PTZ Horizontal (Esq ↔ Dir)
              </label>
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={invertPtzV}
                  onChange={(e) => setInvertPtzV(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-sky-500"
                />
                Inverter PTZ Vertical (Cima ↔ Baixo)
              </label>
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={flipVideoH}
                  onChange={(e) => setFlipVideoH(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-sky-500"
                />
                Inverter Vídeo Horizontal (Espelhar)
              </label>
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={flipVideoV}
                  onChange={(e) => setFlipVideoV(e.target.checked)}
                  className="rounded border-slate-600 bg-[#0B0E14] accent-sky-500"
                />
                Inverter Vídeo Vertical (Virar 180°)
              </label>
            </div>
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
              {saving ? "Salvando..." : editingCamera ? "Salvar Alterações" : "Cadastrar Câmera"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
