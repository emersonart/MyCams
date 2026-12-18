import { useCallback, useEffect, useState } from "react";
import {
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  HardDrive,
  Plus,
  Radar,
  Search,
} from "lucide-react";
import { api } from "../lib/api";
import type { CloudAccount, DiscoveredDevice, Location } from "../types";
import { CameraFormModal } from "../components/CameraFormModal";
import { NvrFormModal } from "../components/NvrFormModal";

interface DiscoveryPageProps {
  locations: Location[];
  cloudAccounts: CloudAccount[];
  onCameraAdded: () => void;
  onNvrAdded?: () => void;
}

const METHOD_LABELS: Record<string, string> = {
  interface: "Interface de rede local",
  "gateway-probe": "Detecção automática de roteador",
  env: "Configuração LAN_SUBNET",
  manual: "Faixa manual",
  none: "Broadcast / Multicast apenas",
};

export function DiscoveryPage({
  locations,
  cloudAccounts,
  onCameraAdded,
  onNvrAdded,
}: DiscoveryPageProps) {
  const [cidr, setCidr] = useState("");
  const [showAdvanced, setShowAdvanced] = useState(false);
  const [scanning, setScanning] = useState(false);
  const [devices, setDevices] = useState<DiscoveredDevice[]>([]);
  const [scannedSubnets, setScannedSubnets] = useState<string[]>([]);
  const [detectionMethod, setDetectionMethod] = useState<string>("");
  const [searched, setSearched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [prefill, setPrefill] = useState<DiscoveredDevice | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [nvrPrefill, setNvrPrefill] = useState<DiscoveredDevice | null>(null);
  const [nvrModalOpen, setNvrModalOpen] = useState(false);

  const runScan = useCallback(async (manualCidr?: string) => {
    setScanning(true);
    setError(null);
    try {
      const res = await api.scanNetwork(manualCidr ?? "");
      setDevices(res.devices ?? []);
      setScannedSubnets(res.scannedSubnets ?? []);
      setDetectionMethod(res.detectionMethod ?? "");
      setSearched(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao varrer rede");
    } finally {
      setScanning(false);
    }
  }, []);

  useEffect(() => {
    void runScan("");
  }, [runScan]);

  const handleManualScan = (e: React.FormEvent) => {
    e.preventDefault();
    void runScan(cidr.trim());
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold text-slate-100">
            Busca Automática de Câmeras
          </h1>
          <p className="text-xs text-slate-400">
            Broadcast nativo iCSee (<span className="font-mono-num">UDP 34569</span>),
            ONVIF WS-Discovery (<span className="font-mono-num">UDP 3702</span>) e
            varredura TCP automática na sua LAN.
          </p>
        </div>

        <button
          type="button"
          onClick={() => void runScan("")}
          disabled={scanning}
          className="flex items-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
        >
          {scanning ? (
            <Radar className="h-4 w-4 animate-spin" />
          ) : (
            <Search className="h-4 w-4" />
          )}
          <span>{scanning ? "Buscando na rede..." : "Buscar Automaticamente"}</span>
        </button>
      </div>

      {/* Auto-detection status */}
      {searched && (
        <div className="rounded-xl border border-[#1E2636] bg-[#121722] px-4 py-3 text-xs text-slate-300">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <span className="text-slate-400">Sub-redes varridas: </span>
              {scannedSubnets.length > 0 ? (
                <span className="font-mono-num text-sky-300">
                  {scannedSubnets.join(", ")}
                </span>
              ) : (
                <span className="text-amber-300">
                  Nenhuma sub-rede LAN detectada automaticamente
                </span>
              )}
            </div>
            {detectionMethod && (
              <span className="rounded bg-white/5 px-2 py-0.5 text-[11px] text-slate-400">
                {METHOD_LABELS[detectionMethod] ?? detectionMethod}
              </span>
            )}
          </div>

          {scannedSubnets.length === 0 && (
            <p className="mt-2 text-[11px] text-slate-400">
              Dica: se estiver rodando em Docker <span className="font-mono-num">bridge</span>,
              defina <span className="font-mono-num">LAN_SUBNET=192.168.X.0/24</span> no{" "}
              <span className="font-mono-num">.env</span> ou suba com{" "}
              <span className="font-mono-num">docker-compose.lan.yml</span> para liberar
              broadcast UDP direto.
            </p>
          )}
        </div>
      )}

      {/* Collapsible manual CIDR option */}
      <div className="rounded-xl border border-[#1E2636] bg-[#121722]/70">
        <button
          type="button"
          onClick={() => setShowAdvanced((v) => !v)}
          className="flex w-full items-center gap-2 px-4 py-2.5 text-left text-xs font-medium text-slate-400 hover:text-slate-200"
        >
          {showAdvanced ? (
            <ChevronDown className="h-3.5 w-3.5" />
          ) : (
            <ChevronRight className="h-3.5 w-3.5" />
          )}
          <span>Avançado: especificar faixa manual (CIDR)</span>
        </button>

        {showAdvanced && (
          <form
            onSubmit={handleManualScan}
            className="flex flex-wrap items-end gap-3 border-t border-[#1E2636] p-4"
          >
            <div className="min-w-[220px] flex-1">
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Sub-rede CIDR manual
              </label>
              <input
                value={cidr}
                onChange={(e) => setCidr(e.target.value)}
                placeholder="Ex: 192.168.15.0/24"
                className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <button
              type="submit"
              disabled={scanning || !cidr.trim()}
              className="rounded-lg bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-500 disabled:opacity-50"
            >
              Varrer Faixa Manual
            </button>
          </form>
        )}
      </div>

      {error && (
        <div className="rounded-xl border border-rose-500/30 bg-rose-500/10 p-3 text-xs text-rose-300">
          {error}
        </div>
      )}

      {scanning && devices.length === 0 && (
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl border border-[#1E2636] bg-[#121722] p-10 text-sm text-slate-300">
          <Radar className="h-7 w-7 animate-spin text-sky-400" />
          <span>Procurando câmeras iCSee, Intelbras, Yoosee e ONVIF na rede...</span>
        </div>
      )}

      {!scanning && searched && devices.length === 0 && (
        <div className="rounded-xl border border-[#1E2636] bg-[#121722] p-8 text-center text-sm text-slate-400">
          Nenhuma câmera encontrada nesta busca. Verifique se as câmeras estão ligadas
          na mesma rede do servidor ou informe sua faixa CIDR na opção avançada acima.
        </div>
      )}

      {devices.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
          {devices.map((dev) => (
            <div
              key={dev.ip}
              className="flex items-center justify-between gap-3 rounded-xl border border-[#1E2636] bg-[#121722] p-4"
            >
              <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono-num text-sm font-semibold text-slate-100">
                    {dev.ip}
                  </span>
                  {dev.hostName && (
                    <span className="truncate text-xs text-slate-300">
                      ({dev.hostName})
                    </span>
                  )}
                  <span className="rounded bg-sky-500/15 px-2 py-0.5 text-[10px] font-medium uppercase text-sky-300">
                    {dev.suggestedBrand}
                  </span>
                  {dev.alreadyAdded && (
                    <span className="flex items-center gap-1 rounded bg-emerald-500/15 px-2 py-0.5 text-[10px] font-medium text-emerald-300">
                      <CheckCircle2 className="h-3 w-3" />
                      <span>Já cadastrada</span>
                    </span>
                  )}
                </div>
                <p className="font-mono-num text-xs text-slate-400">
                  Portas: {dev.ports.join(", ")} · {dev.suggestedStreamProtocol} /{" "}
                  {dev.suggestedControlProtocol}
                  {dev.mac ? ` · MAC ${dev.mac}` : ""}
                </p>
              </div>

              {!dev.alreadyAdded && (
                <div className="flex shrink-0 items-center gap-1.5">
                  {(dev.ports.includes(34567) || dev.ports.includes(554)) && (
                    <button
                      type="button"
                      onClick={() => {
                        setNvrPrefill(dev);
                        setNvrModalOpen(true);
                      }}
                      className="flex items-center gap-1.5 rounded-lg border border-sky-500/40 bg-sky-500/15 px-3 py-2 text-xs font-medium text-sky-300 hover:bg-sky-500/25"
                      title="Cadastrar como NVR com múltiplos canais"
                    >
                      <HardDrive className="h-3.5 w-3.5" />
                      <span>NVR</span>
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => {
                      setPrefill(dev);
                      setModalOpen(true);
                    }}
                    className="flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-2 text-xs font-medium text-white hover:bg-emerald-500"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    <span>Câmera</span>
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      <CameraFormModal
        open={modalOpen}
        prefillDevice={prefill}
        locations={locations}
        cloudAccounts={cloudAccounts}
        onClose={() => setModalOpen(false)}
        onSaved={onCameraAdded}
      />

      <NvrFormModal
        open={nvrModalOpen}
        prefillDevice={nvrPrefill}
        locations={locations}
        onClose={() => setNvrModalOpen(false)}
        onSaved={() => {
          onNvrAdded?.();
        }}
      />
    </div>
  );
}
