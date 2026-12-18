export type UserRole = "admin" | "viewer";

export interface User {
  id: number;
  username: string;
  displayName: string;
  role: UserRole;
  totpEnabled: boolean;
}

export interface Location {
  id: number;
  name: string;
  slug: string;
  type: "local" | "remote_cloud" | "remote_edge";
  notes: string;
  sortOrder: number;
}

export interface Capabilities {
  ptz: boolean;
  twoWayAudio: boolean;
  presets: boolean;
  hdSd: boolean;
  invertPtzHorizontal?: boolean;
  invertPtzVertical?: boolean;
  flipVideoHorizontal?: boolean;
  flipVideoVertical?: boolean;
}

export interface Camera {
  id: number;
  locationId: number | null;
  locationName?: string;
  nvrId?: number | null;
  nvrName?: string;
  name: string;
  slug: string;
  brand: "icsee" | "intelbras" | "yoosee" | "tuya" | "generic" | string;
  streamProtocol: "dvrip" | "onvif" | "rtsp" | "tuya" | "xmcloud" | string;
  controlProtocol: "dvrip" | "onvif" | "tuya" | "none" | string;
  host: string;
  port: number;
  controlPort: number;
  username: string;
  hasPassword: boolean;
  mainStreamUri: string;
  subStreamUri: string;
  channel: number;
  cloudAccountId: number | null;
  cloudDeviceId: string;
  capabilities: Capabilities;
  status: "online" | "offline" | "unknown" | string;
  lastSeenAt: string | null;
  enabled: boolean;
  sortOrder: number;
}

export interface CameraPreset {
  id: number;
  cameraId: number;
  name: string;
  presetToken: string;
  sortOrder: number;
}

export interface NVR {
  id: number;
  locationId: number | null;
  locationName?: string;
  name: string;
  slug: string;
  brand: "icsee" | "intelbras" | "generic" | string;
  protocol: "dvrip" | "rtsp" | "onvif" | string;
  host: string;
  port: number;
  controlPort: number;
  username: string;
  hasPassword: boolean;
  channelCount: number;
  cameraCount: number;
  deviceInfo: Record<string, unknown>;
  status: "online" | "offline" | "unknown" | string;
  lastSeenAt: string | null;
  enabled: boolean;
}

export interface NVRProbeChannel {
  index: number;
  number: number;
  name: string;
  connected?: boolean;
  alreadyImported: boolean;
  cameraId?: number | null;
}

export interface DiscoveredDevice {
  ip: string;
  ports: number[];
  hostName?: string;
  mac?: string;
  suggestedBrand: string;
  suggestedStreamProtocol: string;
  suggestedControlProtocol: string;
  suggestedPort: number;
  suggestedControlPort: number;
  source: string;
  scopes?: string;
  alreadyAdded?: boolean;
  existingCameraId?: number | null;
}

export interface ScanResponse {
  devices: DiscoveredDevice[];
  scannedSubnets: string[];
  detectionMethod: string;
}

export interface CloudAccount {
  id: number;
  provider: "tuya" | "xmcloud" | string;
  label: string;
  region: string;
  status: string;
  createdAt: string;
}

export interface UserCameraPermission {
  cameraId: number;
  canView: boolean;
  canPtz: boolean;
}

export interface Layout {
  id: number;
  userId: number;
  name: string;
  gridConfig: {
    grid?: 1 | 2 | 3;
    locationId?: number | "all";
  };
  createdAt: string;
}

export interface AuditLog {
  id: number;
  userId: number | null;
  username?: string;
  cameraId: number | null;
  action: string;
  details: Record<string, unknown>;
  ipAddress: string;
  createdAt: string;
}

export type PtzAction =
  | "up"
  | "down"
  | "left"
  | "right"
  | "zoom_in"
  | "zoom_out"
  | "stop";
