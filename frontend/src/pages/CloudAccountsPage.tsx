import { useState } from "react";
import { Cloud, Info, Plus, Trash2 } from "lucide-react";
import { api } from "../lib/api";
import type { CloudAccount } from "../types";

interface CloudAccountsPageProps {
  accounts: CloudAccount[];
  onRefresh: () => void;
}

export function CloudAccountsPage({
  accounts,
  onRefresh,
}: CloudAccountsPageProps) {
  const [label, setLabel] = useState("");
  const [region, setRegion] = useState("us");
  const [mode, setMode] = useState<"cloud" | "smart">("cloud");
  const [uid, setUid] = useState("");
  const [clientId, setClientId] = useState("");
  const [clientSecret, setClientSecret] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    try {
      await api.createCloudAccount({
        provider: "tuya",
        label,
        region,
        mode,
        uid,
        clientId,
        clientSecret,
        email,
        password,
      });
      setLabel("");
      setUid("");
      setClientId("");
      setClientSecret("");
      setEmail("");
      setPassword("");
      onRefresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao salvar conta");
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (acc: CloudAccount) => {
    if (!window.confirm(`Remover integração "${acc.label}"?`)) return;
    await api.deleteCloudAccount(acc.id);
    onRefresh();
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-lg font-semibold text-slate-100">
          Integrações Cloud (Câmeras Fora de Casa)
        </h1>
        <p className="text-xs text-slate-400">
          Conecte contas Tuya / Smart Life (como Nova Digital) para puxar vídeo
          remoto sem precisar de servidor local na outra residência.
        </p>
      </div>

      <div className="flex items-start gap-3 rounded-xl border border-sky-500/30 bg-sky-500/10 p-4 text-xs text-sky-200">
        <Info className="mt-0.5 h-4 w-4 shrink-0 text-sky-400" />
        <div className="space-y-1">
          <p className="font-semibold">
            Dica para Nova Digital / Smart Life / Tuya:
          </p>
          <p className="text-sky-200/85">
            Se a câmera estiver no app <strong>Smart Life</strong> ou{" "}
            <strong>Nova Digital</strong>, use o modo{" "}
            <strong>Tuya Developer Cloud API</strong> (iot.tuya.com com o serviço{" "}
            <em>IoT Video Live Stream</em> ativo). Se preferir login direto sem
            projeto Developer, pareie a câmera no app oficial{" "}
            <strong>Tuya Smart</strong> e use o modo <strong>Tuya Smart App</strong>.
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* Form */}
        <form
          onSubmit={handleSubmit}
          className="space-y-4 rounded-2xl border border-[#1E2636] bg-[#121722] p-5"
        >
          <h2 className="text-sm font-semibold text-slate-100">
            Nova Conta Tuya / Nova Digital
          </h2>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Rótulo *
              </label>
              <input
                required
                value={label}
                onChange={(e) => setLabel(e.target.value)}
                placeholder="Ex: Tuya Casa da Irmã"
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-300">
                Região
              </label>
              <select
                value={region}
                onChange={(e) => setRegion(e.target.value)}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              >
                <option value="us">Américas (US)</option>
                <option value="eu">Europa (EU)</option>
                <option value="cn">China (CN)</option>
                <option value="in">Índia (IN)</option>
              </select>
            </div>
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-300">
              Método de Autenticação
            </label>
            <select
              value={mode}
              onChange={(e) => setMode(e.target.value as "cloud" | "smart")}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
            >
              <option value="cloud">Tuya Developer Cloud API (Smart Life / Nova Digital)</option>
              <option value="smart">Tuya Smart App (E-mail e Senha)</option>
            </select>
          </div>

          {mode === "cloud" ? (
            <div className="space-y-3">
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  User UID
                </label>
                <input
                  required
                  value={uid}
                  onChange={(e) => setUid(e.target.value)}
                  className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Client ID (Access ID)
                </label>
                <input
                  required
                  value={clientId}
                  onChange={(e) => setClientId(e.target.value)}
                  className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Client Secret (Access Secret)
                </label>
                <input
                  required
                  type="password"
                  value={clientSecret}
                  onChange={(e) => setClientSecret(e.target.value)}
                  className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
            </div>
          ) : (
            <div className="space-y-3">
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  E-mail Tuya Smart
                </label>
                <input
                  required
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Senha Tuya Smart
                </label>
                <input
                  required
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
            </div>
          )}

          {error && (
            <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
              {error}
            </div>
          )}

          <button
            type="submit"
            disabled={saving}
            className="flex items-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
          >
            <Plus className="h-4 w-4" />
            <span>{saving ? "Salvando..." : "Conectar Conta"}</span>
          </button>
        </form>

        {/* List */}
        <div className="space-y-3 rounded-2xl border border-[#1E2636] bg-[#121722] p-5">
          <h2 className="text-sm font-semibold text-slate-100">
            Contas Conectadas
          </h2>

          {accounts.length === 0 ? (
            <p className="text-xs text-slate-400">
              Nenhuma integração cloud cadastrada ainda.
            </p>
          ) : (
            <div className="space-y-2.5">
              {accounts.map((acc) => (
                <div
                  key={acc.id}
                  className="flex items-center justify-between rounded-xl border border-[#1E2636] bg-[#0B0E14] p-3"
                >
                  <div className="flex items-center gap-3">
                    <div className="rounded-lg bg-sky-500/10 p-2 text-sky-400">
                      <Cloud className="h-4 w-4" />
                    </div>
                    <div>
                      <p className="text-sm font-medium text-slate-100">
                        {acc.label}
                      </p>
                      <p className="font-mono-num text-xs uppercase text-slate-400">
                        {acc.provider} · {acc.region} · {acc.status}
                      </p>
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={() => void handleDelete(acc)}
                    className="rounded-lg p-1.5 text-slate-400 hover:text-rose-400"
                    title="Remover conta"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              ))}
            </div>
          )}

          <div className="mt-4 rounded-xl border border-[#1E2636] bg-[#0B0E14]/60 p-3 text-xs text-slate-400">
            <p className="font-semibold text-slate-300">
              Sobre câmeras iCSee externas (ex: Casa da Mãe):
            </p>
            <p className="mt-1">
              O acesso via <em>Device Serial ID</em> usa o protocolo P2P fechado da
              Xiongmai (planejado para a Fase 4 via{" "}
              <span className="font-mono-num">MyCams Edge Agent</span> ou sidecar{" "}
              <span className="font-mono-num">xmcloud-bridge</span>).
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
