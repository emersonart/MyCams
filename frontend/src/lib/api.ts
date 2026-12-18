import type {
  AuditLog,
  Camera,
  CameraPreset,
  Capabilities,
  CloudAccount,
  Layout,
  Location,
  NVR,
  NVRProbeChannel,
  PtzAction,
  ScanResponse,
  User,
  UserCameraPermission,
} from "../types";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
    ...init,
  });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Erro HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  setupStatus: () => request<{ needsSetup: boolean }>("/api/auth/setup-status"),
  setup: (payload: { username: string; displayName: string; password: string }) =>
    request<{ user: User }>("/api/auth/setup", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  login: (payload: { username: string; password: string; totpCode?: string }) =>
    request<{ user?: User; requiresTotp?: boolean }>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  logout: () => request<{ ok: boolean }>("/api/auth/logout", { method: "POST" }),
  me: () => request<{ user: User }>("/api/auth/me"),
  changePassword: (payload: { currentPassword: string; newPassword: string }) =>
    request<{ ok: boolean }>("/api/auth/change-password", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  setup2FA: () =>
    request<{ secret: string; otpauthUrl: string }>("/api/auth/2fa/setup", {
      method: "POST",
    }),
  enable2FA: (code: string) =>
    request<{ user: User }>("/api/auth/2fa/enable", {
      method: "POST",
      body: JSON.stringify({ code }),
    }),
  disable2FA: (password: string) =>
    request<{ user: User }>("/api/auth/2fa/disable", {
      method: "POST",
      body: JSON.stringify({ password }),
    }),

  listLayouts: () => request<{ layouts: Layout[] }>("/api/layouts"),
  createLayout: (name: string, gridConfig: Layout["gridConfig"]) =>
    request<{ layout: Layout }>("/api/layouts", {
      method: "POST",
      body: JSON.stringify({ name, gridConfig }),
    }),
  deleteLayout: (id: number) =>
    request<{ ok: boolean }>(`/api/layouts/${id}`, { method: "DELETE" }),

  listUsers: () => request<{ users: User[] }>("/api/users"),
  createUser: (payload: {
    username: string;
    displayName: string;
    password: string;
    role: "admin" | "viewer";
  }) =>
    request<{ user: User }>("/api/users", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  deleteUser: (id: number) =>
    request<{ ok: boolean }>(`/api/users/${id}`, { method: "DELETE" }),
  getUserPermissions: (id: number) =>
    request<{ permissions: UserCameraPermission[] }>(`/api/users/${id}/permissions`),
  setUserPermissions: (id: number, permissions: UserCameraPermission[]) =>
    request<{ permissions: UserCameraPermission[] }>(`/api/users/${id}/permissions`, {
      method: "PUT",
      body: JSON.stringify({ permissions }),
    }),
  listAuditLogs: () => request<{ logs: AuditLog[] }>("/api/audit-logs"),

  listLocations: () => request<{ locations: Location[] }>("/api/locations"),
  createLocation: (payload: {
    name: string;
    type: Location["type"];
    notes?: string;
    sortOrder?: number;
  }) =>
    request<{ location: Location }>("/api/locations", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  deleteLocation: (id: number) =>
    request<{ ok: boolean }>(`/api/locations/${id}`, { method: "DELETE" }),

  listCameras: () => request<{ cameras: Camera[] }>("/api/cameras"),
  createCamera: (payload: Record<string, unknown>) =>
    request<{ camera: Camera }>("/api/cameras", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateCamera: (id: number, payload: Record<string, unknown>) =>
    request<{ camera: Camera }>(`/api/cameras/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  updateCameraCapabilities: (id: number, capabilities: Capabilities) =>
    request<{ camera: Camera }>(`/api/cameras/${id}/capabilities`, {
      method: "PATCH",
      body: JSON.stringify(capabilities),
    }),
  deleteCamera: (id: number) =>
    request<{ ok: boolean }>(`/api/cameras/${id}`, { method: "DELETE" }),
  testCamera: (id: number) =>
    request<{
      ok: boolean;
      details: string;
      discoveredStreamUri?: string;
      deviceInfo?: Record<string, unknown>;
    }>(`/api/cameras/${id}/test`, { method: "POST" }),

  sendPTZ: (
    id: number,
    action: PtzAction,
    speed = 5,
    lastAction?: PtzAction
  ) =>
    request<{ ok: boolean }>(`/api/cameras/${id}/ptz`, {
      method: "POST",
      body: JSON.stringify({ action, speed, lastAction: lastAction || "" }),
    }),
  listPresets: (id: number) =>
    request<{ presets: CameraPreset[] }>(`/api/cameras/${id}/presets`),
  createPreset: (id: number, name: string, presetToken?: string) =>
    request<{ preset: CameraPreset }>(`/api/cameras/${id}/presets`, {
      method: "POST",
      body: JSON.stringify({ name, presetToken }),
    }),
  gotoPreset: (id: number, presetId: number) =>
    request<{ ok: boolean }>(`/api/cameras/${id}/presets/${presetId}/goto`, {
      method: "POST",
    }),
  deletePreset: (id: number, presetId: number) =>
    request<{ ok: boolean }>(`/api/cameras/${id}/presets/${presetId}`, {
      method: "DELETE",
    }),

  scanNetwork: (cidr?: string) =>
    request<ScanResponse>("/api/discovery/scan", {
      method: "POST",
      body: JSON.stringify({ cidr: cidr || "" }),
    }),

  listCloudAccounts: () =>
    request<{ accounts: CloudAccount[] }>("/api/cloud-accounts"),
  createCloudAccount: (payload: Record<string, unknown>) =>
    request<{ account: CloudAccount }>("/api/cloud-accounts", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  deleteCloudAccount: (id: number) =>
    request<{ ok: boolean }>(`/api/cloud-accounts/${id}`, { method: "DELETE" }),

  listNVRs: () => request<{ nvrs: NVR[] }>("/api/nvrs"),
  getNVR: (id: number) =>
    request<{ nvr: NVR; cameras: Camera[] }>(`/api/nvrs/${id}`),
  createNVR: (payload: Record<string, unknown>) =>
    request<{ nvr: NVR; cameras: Camera[]; syncError?: string }>("/api/nvrs", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateNVR: (id: number, payload: Record<string, unknown>) =>
    request<{ nvr: NVR }>(`/api/nvrs/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  deleteNVR: (id: number) =>
    request<{ ok: boolean }>(`/api/nvrs/${id}`, { method: "DELETE" }),
  probeNVR: (id: number) =>
    request<{
      ok: boolean;
      nvr: NVR;
      channels: NVRProbeChannel[];
    }>(`/api/nvrs/${id}/probe`, { method: "POST" }),
  syncNVRChannels: (
    id: number,
    channels: Array<{ index: number; name: string; ptz?: boolean; enabled?: boolean }>
  ) =>
    request<{ cameras: Camera[]; syncedCount: number }>(
      `/api/nvrs/${id}/sync-channels`,
      {
        method: "POST",
        body: JSON.stringify({ channels }),
      }
    ),
};
