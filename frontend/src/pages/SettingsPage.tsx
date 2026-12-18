import { useCallback, useEffect, useState } from "react";
import QRCode from "qrcode";
import {
  History,
  KeyRound,
  Plus,
  ShieldAlert,
  ShieldCheck,
  SlidersHorizontal,
  Trash2,
  Users,
} from "lucide-react";
import { api } from "../lib/api";
import type { AuditLog, Camera, User, UserCameraPermission } from "../types";

interface SettingsPageProps {
  user: User;
  cameras: Camera[];
  onUserUpdated: (user: User) => void;
}

export function SettingsPage({
  user,
  cameras,
  onUserUpdated,
}: SettingsPageProps) {
  // 2FA state
  const [totpSecret, setTotpSecret] = useState("");
  const [totpQrDataUrl, setTotpQrDataUrl] = useState("");
  const [totpCode, setTotpCode] = useState("");
  const [disablePassword, setDisablePassword] = useState("");
  const [totpMsg, setTotpMsg] = useState<string | null>(null);
  const [totpErr, setTotpErr] = useState<string | null>(null);
  const [totpBusy, setTotpBusy] = useState(false);

  // Change password state
  const [curPass, setCurPass] = useState("");
  const [newPass, setNewPass] = useState("");
  const [passMsg, setPassMsg] = useState<string | null>(null);
  const [passErr, setPassErr] = useState<string | null>(null);

  // Users & permissions (admin)
  const [users, setUsers] = useState<User[]>([]);
  const [newUser, setNewUser] = useState("");
  const [newDisplay, setNewDisplay] = useState("");
  const [newUserPass, setNewUserPass] = useState("");
  const [newRole, setNewRole] = useState<"viewer" | "admin">("viewer");
  const [userErr, setUserErr] = useState<string | null>(null);

  const [permTarget, setPermTarget] = useState<User | null>(null);
  const [permMap, setPermMap] = useState<
    Record<number, { canView: boolean; canPtz: boolean }>
  >({});
  const [savingPerms, setSavingPerms] = useState(false);

  // Audit logs (admin)
  const [logs, setLogs] = useState<AuditLog[]>([]);

  const loadAdminData = useCallback(async () => {
    if (user.role !== "admin") return;
    const [uRes, lRes] = await Promise.all([
      api.listUsers().catch(() => ({ users: [] as User[] })),
      api.listAuditLogs().catch(() => ({ logs: [] as AuditLog[] })),
    ]);
    setUsers(uRes.users);
    setLogs(lRes.logs);
  }, [user.role]);

  useEffect(() => {
    void loadAdminData();
  }, [loadAdminData]);

  const handleStart2FA = async () => {
    setTotpErr(null);
    setTotpMsg(null);
    setTotpBusy(true);
    try {
      const res = await api.setup2FA();
      setTotpSecret(res.secret);
      const dataUrl = await QRCode.toDataURL(res.otpauthUrl, {
        width: 192,
        margin: 1,
        color: { dark: "#0B0E14", light: "#FFFFFF" },
      });
      setTotpQrDataUrl(dataUrl);
    } catch (err) {
      setTotpErr(err instanceof Error ? err.message : "Erro ao gerar QR Code");
    } finally {
      setTotpBusy(false);
    }
  };

  const handleEnable2FA = async (e: React.FormEvent) => {
    e.preventDefault();
    setTotpErr(null);
    setTotpBusy(true);
    try {
      const res = await api.enable2FA(totpCode);
      onUserUpdated(res.user);
      setTotpSecret("");
      setTotpQrDataUrl("");
      setTotpCode("");
      setTotpMsg("Autenticação em 2 fatores ativada!");
    } catch (err) {
      setTotpErr(err instanceof Error ? err.message : "Código inválido");
    } finally {
      setTotpBusy(false);
    }
  };

  const handleDisable2FA = async (e: React.FormEvent) => {
    e.preventDefault();
    setTotpErr(null);
    setTotpBusy(true);
    try {
      const res = await api.disable2FA(disablePassword);
      onUserUpdated(res.user);
      setDisablePassword("");
      setTotpMsg("2FA desativado.");
    } catch (err) {
      setTotpErr(err instanceof Error ? err.message : "Senha incorreta");
    } finally {
      setTotpBusy(false);
    }
  };

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setPassErr(null);
    setPassMsg(null);
    try {
      await api.changePassword({ currentPassword: curPass, newPassword: newPass });
      setCurPass("");
      setNewPass("");
      setPassMsg("Senha atualizada com sucesso.");
    } catch (err) {
      setPassErr(err instanceof Error ? err.message : "Erro ao alterar senha");
    }
  };

  const handleCreateUser = async (e: React.FormEvent) => {
    e.preventDefault();
    setUserErr(null);
    try {
      await api.createUser({
        username: newUser,
        displayName: newDisplay || newUser,
        password: newUserPass,
        role: newRole,
      });
      setNewUser("");
      setNewDisplay("");
      setNewUserPass("");
      await loadAdminData();
    } catch (err) {
      setUserErr(err instanceof Error ? err.message : "Erro ao criar usuário");
    }
  };

  const handleDeleteUser = async (u: User) => {
    if (!window.confirm(`Remover usuário "${u.username}"?`)) return;
    await api.deleteUser(u.id);
    if (permTarget?.id === u.id) setPermTarget(null);
    await loadAdminData();
  };

  const openPermissions = async (u: User) => {
    setPermTarget(u);
    const res = await api.getUserPermissions(u.id);
    const map: Record<number, { canView: boolean; canPtz: boolean }> = {};
    if (res.permissions.length === 0) {
      for (const cam of cameras) {
        map[cam.id] = { canView: true, canPtz: false };
      }
    } else {
      for (const cam of cameras) {
        const found = res.permissions.find((p) => p.cameraId === cam.id);
        map[cam.id] = found
          ? { canView: found.canView, canPtz: found.canPtz }
          : { canView: false, canPtz: false };
      }
    }
    setPermMap(map);
  };

  const handleSavePermissions = async () => {
    if (!permTarget) return;
    setSavingPerms(true);
    try {
      const payload: UserCameraPermission[] = cameras.map((cam) => ({
        cameraId: cam.id,
        canView: Boolean(permMap[cam.id]?.canView),
        canPtz: Boolean(permMap[cam.id]?.canView && permMap[cam.id]?.canPtz),
      }));
      await api.setUserPermissions(permTarget.id, payload);
      setPermTarget(null);
    } finally {
      setSavingPerms(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-lg font-semibold text-slate-100">
          Conta, Segurança e Acesso Familiar
        </h1>
        <p className="text-xs text-slate-400">
          Proteja o acesso externo via Cloudflare Tunnel com 2FA e gerencie quais
          câmeras outros usuários podem assistir ou mover.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* 2FA TOTP */}
        <section className="space-y-4 rounded-2xl border border-[#1E2636] bg-[#121722] p-5">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              {user.totpEnabled ? (
                <ShieldCheck className="h-5 w-5 text-emerald-400" />
              ) : (
                <ShieldAlert className="h-5 w-5 text-amber-400" />
              )}
              <div>
                <h2 className="text-sm font-semibold text-slate-100">
                  Autenticação em 2 Fatores (2FA)
                </h2>
                <p className="text-xs text-slate-400">
                  Status:{" "}
                  <span
                    className={
                      user.totpEnabled ? "text-emerald-400" : "text-amber-300"
                    }
                  >
                    {user.totpEnabled ? "Ativado" : "Desativado"}
                  </span>
                </p>
              </div>
            </div>
          </div>

          {!user.totpEnabled ? (
            !totpSecret ? (
              <div className="space-y-3">
                <p className="text-xs text-slate-400">
                  Recomendado antes de expor o painel via{" "}
                  <span className="font-mono-num">cloudflared</span>. Compatível
                  com Google Authenticator, Authy e Bitwarden.
                </p>
                <button
                  type="button"
                  onClick={() => void handleStart2FA()}
                  disabled={totpBusy}
                  className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
                >
                  Configurar 2FA Agora
                </button>
              </div>
            ) : (
              <form onSubmit={handleEnable2FA} className="space-y-4">
                <div className="flex flex-col items-center gap-3 rounded-xl border border-[#1E2636] bg-[#0B0E14] p-4 sm:flex-row">
                  {totpQrDataUrl && (
                    <img
                      src={totpQrDataUrl}
                      alt="QR Code 2FA"
                      className="h-36 w-36 rounded-lg bg-white p-1.5"
                    />
                  )}
                  <div className="min-w-0 space-y-2 text-xs">
                    <p className="text-slate-300">
                      1. Escaneie o QR Code no seu app autenticador (ou copie a
                      chave abaixo):
                    </p>
                    <p className="font-mono-num break-all rounded bg-[#121722] px-2.5 py-1.5 text-sky-300 border border-[#1E2636]">
                      {totpSecret}
                    </p>
                  </div>
                </div>

                <div className="flex gap-2">
                  <input
                    required
                    inputMode="numeric"
                    maxLength={6}
                    value={totpCode}
                    onChange={(e) =>
                      setTotpCode(e.target.value.replace(/\D/g, ""))
                    }
                    placeholder="Código de 6 dígitos"
                    className="font-mono-num flex-1 rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                  />
                  <button
                    type="submit"
                    disabled={totpBusy || totpCode.length !== 6}
                    className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
                  >
                    Ativar 2FA
                  </button>
                </div>
              </form>
            )
          ) : (
            <form onSubmit={handleDisable2FA} className="space-y-3">
              <p className="text-xs text-slate-400">
                Sua conta está protegida por 2FA. Para desativar, confirme sua
                senha atual:
              </p>
              <div className="flex gap-2">
                <input
                  required
                  type="password"
                  value={disablePassword}
                  onChange={(e) => setDisablePassword(e.target.value)}
                  placeholder="Senha atual"
                  className="flex-1 rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-rose-500 focus:outline-none"
                />
                <button
                  type="submit"
                  disabled={totpBusy}
                  className="rounded-lg border border-rose-500/40 bg-rose-500/15 px-3 py-2 text-xs font-medium text-rose-300 hover:bg-rose-500/25"
                >
                  Desativar
                </button>
              </div>
            </form>
          )}

          {totpMsg && (
            <p className="rounded-lg bg-emerald-500/10 px-3 py-2 text-xs text-emerald-300">
              {totpMsg}
            </p>
          )}
          {totpErr && (
            <p className="rounded-lg bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
              {totpErr}
            </p>
          )}
        </section>

        {/* Change Password */}
        <section className="space-y-4 rounded-2xl border border-[#1E2636] bg-[#121722] p-5">
          <div className="flex items-center gap-2">
            <KeyRound className="h-5 w-5 text-sky-400" />
            <div>
              <h2 className="text-sm font-semibold text-slate-100">
                Alterar Senha
              </h2>
              <p className="text-xs text-slate-400">
                Usuário logado:{" "}
                <span className="font-mono-num text-slate-200">
                  {user.username}
                </span>
              </p>
            </div>
          </div>

          <form onSubmit={handleChangePassword} className="space-y-3">
            <div>
              <label className="mb-1 block text-xs text-slate-300">
                Senha Atual
              </label>
              <input
                required
                type="password"
                value={curPass}
                onChange={(e) => setCurPass(e.target.value)}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs text-slate-300">
                Nova Senha (mín. 8 caracteres)
              </label>
              <input
                required
                minLength={8}
                type="password"
                value={newPass}
                onChange={(e) => setNewPass(e.target.value)}
                className="w-full rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-sm text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <button
              type="submit"
              className="rounded-lg bg-sky-600 px-4 py-2 text-xs font-medium text-white hover:bg-sky-500"
            >
              Atualizar Senha
            </button>
          </form>

          {passMsg && (
            <p className="rounded-lg bg-emerald-500/10 px-3 py-2 text-xs text-emerald-300">
              {passMsg}
            </p>
          )}
          {passErr && (
            <p className="rounded-lg bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
              {passErr}
            </p>
          )}
        </section>
      </div>

      {/* Admin: Users & Permissions */}
      {user.role === "admin" && (
        <section className="space-y-4 rounded-2xl border border-[#1E2636] bg-[#121722] p-5">
          <div className="flex items-center gap-2">
            <Users className="h-5 w-5 text-emerald-400" />
            <div>
              <h2 className="text-sm font-semibold text-slate-100">
                Usuários e Permissões por Câmera
              </h2>
              <p className="text-xs text-slate-400">
                Crie contas para familiares e defina quais câmeras cada um pode
                visualizar ou mover (PTZ).
              </p>
            </div>
          </div>

          <form
            onSubmit={handleCreateUser}
            className="grid grid-cols-1 gap-2.5 sm:grid-cols-5"
          >
            <input
              required
              minLength={3}
              value={newUser}
              onChange={(e) => setNewUser(e.target.value)}
              placeholder="Usuário"
              className="rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
            />
            <input
              value={newDisplay}
              onChange={(e) => setNewDisplay(e.target.value)}
              placeholder="Nome (ex: Mãe)"
              className="rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
            />
            <input
              required
              minLength={8}
              type="password"
              value={newUserPass}
              onChange={(e) => setNewUserPass(e.target.value)}
              placeholder="Senha (mín. 8)"
              className="rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
            />
            <select
              value={newRole}
              onChange={(e) =>
                setNewRole(e.target.value as "viewer" | "admin")
              }
              className="rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-2 text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
            >
              <option value="viewer">Visualizador</option>
              <option value="admin">Administrador</option>
            </select>
            <button
              type="submit"
              className="flex items-center justify-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-2 text-xs font-medium text-white hover:bg-emerald-500"
            >
              <Plus className="h-3.5 w-3.5" />
              <span>Criar</span>
            </button>
          </form>

          {userErr && (
            <p className="rounded-lg bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
              {userErr}
            </p>
          )}

          <div className="space-y-2">
            {users.map((u) => (
              <div
                key={u.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[#1E2636] bg-[#0B0E14] px-3.5 py-2.5 text-xs"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-semibold text-slate-100">
                    {u.displayName}
                  </span>
                  <span className="font-mono-num text-slate-400">
                    @{u.username}
                  </span>
                  <span
                    className={`rounded px-2 py-0.5 text-[10px] uppercase ${
                      u.role === "admin"
                        ? "bg-sky-500/15 text-sky-300"
                        : "bg-slate-700/60 text-slate-300"
                    }`}
                  >
                    {u.role}
                  </span>
                  {u.totpEnabled && (
                    <span className="rounded bg-emerald-500/15 px-2 py-0.5 text-[10px] text-emerald-300">
                      2FA
                    </span>
                  )}
                </div>

                <div className="flex items-center gap-2">
                  {u.role !== "admin" && (
                    <button
                      type="button"
                      onClick={() => void openPermissions(u)}
                      className="flex items-center gap-1 rounded-lg border border-[#1E2636] bg-[#121722] px-2.5 py-1 text-slate-200 hover:border-sky-500/40"
                    >
                      <SlidersHorizontal className="h-3.5 w-3.5 text-sky-400" />
                      <span>Permissões</span>
                    </button>
                  )}
                  {u.id !== user.id && (
                    <button
                      type="button"
                      onClick={() => void handleDeleteUser(u)}
                      className="rounded-lg p-1.5 text-slate-400 hover:text-rose-400"
                      title="Remover usuário"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>

          {permTarget && (
            <div className="space-y-3 rounded-xl border border-sky-500/30 bg-[#0B0E14] p-4">
              <div className="flex items-center justify-between">
                <h3 className="text-xs font-semibold text-slate-100">
                  Permissões de {permTarget.displayName} (@{permTarget.username})
                </h3>
                <button
                  type="button"
                  onClick={() => setPermTarget(null)}
                  className="text-xs text-slate-400 hover:text-slate-200"
                >
                  Cancelar
                </button>
              </div>
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                {cameras.map((cam) => {
                  const p = permMap[cam.id] ?? { canView: false, canPtz: false };
                  return (
                    <div
                      key={cam.id}
                      className="flex items-center justify-between rounded-lg border border-[#1E2636] bg-[#121722] px-3 py-2 text-xs"
                    >
                      <span className="truncate text-slate-200">{cam.name}</span>
                      <div className="flex items-center gap-3 shrink-0">
                        <label className="flex items-center gap-1 text-slate-300">
                          <input
                            type="checkbox"
                            checked={p.canView}
                            onChange={(e) =>
                              setPermMap((prev) => ({
                                ...prev,
                                [cam.id]: {
                                  ...p,
                                  canView: e.target.checked,
                                },
                              }))
                            }
                            className="accent-emerald-500"
                          />
                          Ver
                        </label>
                        {cam.capabilities?.ptz && (
                          <label className="flex items-center gap-1 text-slate-300">
                            <input
                              type="checkbox"
                              checked={p.canPtz}
                              disabled={!p.canView}
                              onChange={(e) =>
                                setPermMap((prev) => ({
                                  ...prev,
                                  [cam.id]: {
                                    ...p,
                                    canPtz: e.target.checked,
                                  },
                                }))
                              }
                              className="accent-sky-500"
                            />
                            PTZ
                          </label>
                        )}
                      </div>
                    </div>
                  );
                })}
              </div>
              <div className="flex justify-end">
                <button
                  type="button"
                  onClick={() => void handleSavePermissions()}
                  disabled={savingPerms}
                  className="rounded-lg bg-emerald-600 px-4 py-1.5 text-xs font-medium text-white hover:bg-emerald-500"
                >
                  {savingPerms ? "Salvando..." : "Salvar Permissões"}
                </button>
              </div>
            </div>
          )}
        </section>
      )}

      {/* Admin: Audit Logs */}
      {user.role === "admin" && logs.length > 0 && (
        <section className="space-y-3 rounded-2xl border border-[#1E2636] bg-[#121722] p-5">
          <div className="flex items-center gap-2">
            <History className="h-4 w-4 text-slate-400" />
            <h2 className="text-sm font-semibold text-slate-100">
              Registro de Acessos e Alterações (Últimos eventos)
            </h2>
          </div>
          <div className="max-h-56 overflow-y-auto space-y-1.5 pr-1">
            {logs.slice(0, 25).map((log) => (
              <div
                key={log.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-[#0B0E14] px-3 py-1.5 text-[11px] text-slate-300"
              >
                <div className="flex items-center gap-2">
                  <span className="font-mono-num text-sky-300">{log.action}</span>
                  {log.username && (
                    <span className="text-slate-400">@{log.username}</span>
                  )}
                </div>
                <div className="font-mono-num flex items-center gap-3 text-slate-500">
                  <span>{log.ipAddress}</span>
                  <span>
                    {new Date(log.createdAt).toLocaleString("pt-BR")}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
