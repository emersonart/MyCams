import { useState } from "react";
import { ShieldCheck } from "lucide-react";
import { api } from "../lib/api";
import type { User } from "../types";

interface SetupPageProps {
  onSuccess: (user: User) => void;
}

export function SetupPage({ onSuccess }: SetupPageProps) {
  const [username, setUsername] = useState("admin");
  const [displayName, setDisplayName] = useState("Administrador");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    if (password !== confirm) {
      setError("As senhas não conferem.");
      return;
    }
    setLoading(true);
    try {
      const res = await api.setup({ username, displayName, password });
      onSuccess(res.user);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao concluir setup");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#0B0E14] p-4">
      <div className="w-full max-w-md rounded-2xl border border-[#1E2636] bg-[#121722] p-6 shadow-2xl">
        <div className="flex items-center gap-3">
          <img src="/icon.svg" alt="MyCams" className="h-10 w-10" />
          <div>
            <h1 className="text-lg font-bold text-slate-100">
              Configuração Inicial — MyCams
            </h1>
            <p className="text-xs text-slate-400">
              Crie o primeiro usuário administrador para proteger seu painel.
            </p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-300">
              Usuário
            </label>
            <input
              required
              minLength={3}
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
            />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-300">
              Nome de Exibição
            </label>
            <input
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
            />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-300">
              Senha (mínimo 8 caracteres)
            </label>
            <input
              required
              type="password"
              minLength={8}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
            />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-300">
              Confirmar Senha
            </label>
            <input
              required
              type="password"
              minLength={8}
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
            />
          </div>

          {error && (
            <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
              {error}
            </div>
          )}

          <button
            type="submit"
            disabled={loading}
            className="flex w-full items-center justify-center gap-2 rounded-lg bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
          >
            <ShieldCheck className="h-4 w-4" />
            <span>{loading ? "Criando conta..." : "Concluir Configuração"}</span>
          </button>
        </form>
      </div>
    </div>
  );
}
