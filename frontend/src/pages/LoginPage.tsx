import { useState } from "react";
import { Lock, ShieldCheck } from "lucide-react";
import { api } from "../lib/api";
import type { User } from "../types";

interface LoginPageProps {
  onSuccess: (user: User) => void;
}

export function LoginPage({ onSuccess }: LoginPageProps) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [totpRequired, setTotpRequired] = useState(false);
  const [totpCode, setTotpCode] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await api.login({
        username,
        password,
        totpCode: totpRequired ? totpCode.trim() : undefined,
      });
      if (res.requiresTotp) {
        setTotpRequired(true);
        return;
      }
      if (res.user) {
        onSuccess(res.user);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha no login");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#0B0E14] p-4">
      <div className="w-full max-w-sm rounded-2xl border border-[#1E2636] bg-[#121722] p-6 shadow-2xl">
        <div className="flex items-center gap-3">
          <img src="/icon.svg" alt="MyCams" className="h-10 w-10" />
          <div>
            <h1 className="text-lg font-bold text-slate-100">MyCams</h1>
            <p className="text-xs text-slate-400">
              Acesse suas câmeras de qualquer lugar
            </p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          {!totpRequired ? (
            <>
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Usuário
                </label>
                <input
                  required
                  autoFocus
                  autoComplete="username"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>

              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Senha
                </label>
                <input
                  required
                  type="password"
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
            </>
          ) : (
            <div className="space-y-3">
              <div className="flex items-center gap-2 rounded-lg border border-sky-500/30 bg-sky-500/10 p-3 text-xs text-sky-200">
                <ShieldCheck className="h-4 w-4 shrink-0 text-sky-400" />
                <span>
                  Digite o código de 6 dígitos do seu aplicativo autenticador.
                </span>
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-slate-300">
                  Código 2FA
                </label>
                <input
                  required
                  autoFocus
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  maxLength={6}
                  value={totpCode}
                  onChange={(e) => setTotpCode(e.target.value.replace(/\D/g, ""))}
                  placeholder="000000"
                  className="font-mono-num w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2.5 text-center text-lg tracking-[0.3em] text-slate-100 focus:border-emerald-500 focus:outline-none"
                />
              </div>
              <button
                type="button"
                onClick={() => {
                  setTotpRequired(false);
                  setTotpCode("");
                  setError(null);
                }}
                className="text-xs text-slate-400 hover:text-slate-200"
              >
                Voltar para usuário e senha
              </button>
            </div>
          )}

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
            <Lock className="h-4 w-4" />
            <span>
              {loading
                ? "Verificando..."
                : totpRequired
                  ? "Confirmar Código"
                  : "Entrar"}
            </span>
          </button>
        </form>
      </div>
    </div>
  );
}
