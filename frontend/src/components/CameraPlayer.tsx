import { useCallback, useEffect, useRef, useState } from "react";
import {
  Camera as CameraIcon,
  Maximize2,
  Move,
  RefreshCw,
  SplitSquareVertical,
  Volume2,
  VolumeX,
  WifiOff,
} from "lucide-react";
import type { Camera } from "../types";

interface CameraPlayerProps {
  camera: Camera;
  quality: "sub" | "main";
  onToggleQuality?: () => void;
  onFallbackToSub?: () => void;
  onOpenFocus?: () => void;
  showControls?: boolean;
  compact?: boolean;
}

type StreamState = "connecting" | "live" | "reconnecting" | "hls" | "error";

const MSE_CODECS = [
  "avc1.640029", // H.264 High 4.1
  "avc1.64002A", // H.264 High 4.2
  "avc1.4D401F", // H.264 Main 3.1
  "avc1.42E01E", // H.264 Baseline 3.0
  "hvc1.1.6.L153.B0", // H.265 / HEVC L5.1
  "hvc1.1.6.L93.B0", // H.265 / HEVC Main L3.1
  "hev1.1.6.L153.B0",
  "mp4a.40.2", // AAC-LC
  "mp4a.40.5",
  "opus",
];

function getSupportedMseCodecs(): string {
  if (typeof MediaSource === "undefined") return "";
  return MSE_CODECS.filter((codec) =>
    MediaSource.isTypeSupported(`video/mp4; codecs="${codec}"`)
  ).join(",");
}

export function CameraPlayer({
  camera,
  quality,
  onToggleQuality,
  onFallbackToSub,
  onOpenFocus,
  showControls = true,
  compact = false,
}: CameraPlayerProps) {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const containerRef = useRef<HTMLDivElement | null>(null);
  const onFallbackRef = useRef(onFallbackToSub);
  onFallbackRef.current = onFallbackToSub;
  const fallbackAttemptedCamRef = useRef<number | null>(null);
  const [state, setState] = useState<StreamState>("connecting");
  const [reconnectSeed, setReconnectSeed] = useState(0);
  const [muted, setMuted] = useState(true);
  const [lensMode, setLensMode] = useState<"full" | "top" | "bottom">("full");

  useEffect(() => {
    const v = videoRef.current;
    if (!v) return;
    v.muted = muted;
    v.volume = 1;
    if (!muted) {
      v.play().catch(() => {});
    }
  }, [muted]);

  const forceReconnect = useCallback(() => {
    setReconnectSeed((n) => n + 1);
  }, []);

  useEffect(() => {
    const video = videoRef.current;
    if (!video || !camera.enabled) return;

    let disposed = false;
    let ws: WebSocket | null = null;
    let mediaSource: MediaSource | null = null;
    let sourceBuffer: SourceBuffer | null = null;
    let objectURL = "";
    let reconnectTimer: number | null = null;
    let attempt = 0;

    const queue: ArrayBuffer[] = [];

    const cleanup = () => {
      if (reconnectTimer !== null) {
        window.clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      if (ws) {
        ws.onopen = null;
        ws.onmessage = null;
        ws.onerror = null;
        ws.onclose = null;
        if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
          ws.close(1000);
        }
        ws = null;
      }
      if (objectURL) {
        URL.revokeObjectURL(objectURL);
        objectURL = "";
      }
      sourceBuffer = null;
      mediaSource = null;
      queue.length = 0;
    };

    const canUseMSE =
      typeof MediaSource !== "undefined" && getSupportedMseCodecs().length > 0;

    if (!canUseMSE) {
      // Fallback HLS (ex.: Safari iOS antigo)
      setState("hls");
      video.src = `/api/cameras/${camera.id}/hls?quality=${quality}`;
      video.play().catch(() => {});
      return () => {
        video.removeAttribute("src");
        video.load();
      };
    }

    const flushQueue = () => {
      if (!sourceBuffer || sourceBuffer.updating || queue.length === 0) return;
      if (mediaSource?.readyState !== "open") return;
      const chunk = queue.shift();
      if (!chunk) return;
      try {
        sourceBuffer.appendBuffer(chunk);
      } catch {
        // Ignore transient quota errors and trim buffer below
      }
    };

    const trimBufferAndSyncLive = () => {
      if (!video || !sourceBuffer || sourceBuffer.updating) return;
      try {
        const buffered = video.buffered;
        if (buffered.length === 0) return;
        const end = buffered.end(buffered.length - 1);
        const start = buffered.start(0);
        if (end - video.currentTime > 2.5) {
          video.currentTime = Math.max(0, end - 0.25);
        }
        if (video.currentTime - start > 15) {
          sourceBuffer.remove(start, video.currentTime - 8);
        }
      } catch {
        // Ignore buffer trim errors
      }
    };

    const connect = () => {
      if (disposed) return;
      setState(attempt === 0 ? "connecting" : "reconnecting");

      mediaSource = new MediaSource();
      objectURL = URL.createObjectURL(mediaSource);
      video.src = objectURL;

      mediaSource.addEventListener("sourceopen", () => {
        if (disposed) return;
        const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
        const wsUrl = `${proto}//${window.location.host}/api/cameras/${camera.id}/ws?quality=${quality}`;
        ws = new WebSocket(wsUrl);
        ws.binaryType = "arraybuffer";

        ws.onopen = () => {
          const codecs = getSupportedMseCodecs();
          ws?.send(JSON.stringify({ type: "mse", value: codecs }));
        };

        ws.onmessage = (ev) => {
          if (disposed) return;
          if (typeof ev.data === "string") {
            try {
              const msg = JSON.parse(ev.data) as { type: string; value?: string };
              if (msg.type === "mse" && msg.value && mediaSource?.readyState === "open") {
                if (!sourceBuffer) {
                  sourceBuffer = mediaSource.addSourceBuffer(msg.value);
                  sourceBuffer.mode = "segments";
                  sourceBuffer.addEventListener("updateend", () => {
                    trimBufferAndSyncLive();
                    flushQueue();
                  });
                }
                attempt = 0;
                setState("live");
                video.play().catch(() => {});
              } else if (msg.type === "error") {
                if (
                  quality === "main" &&
                  onFallbackRef.current &&
                  fallbackAttemptedCamRef.current !== camera.id
                ) {
                  fallbackAttemptedCamRef.current = camera.id;
                  onFallbackRef.current();
                  return;
                }
                setState("error");
              }
            } catch {
              // ignore non-JSON control message
            }
            return;
          }

          if (ev.data instanceof ArrayBuffer) {
            if (queue.length > 60) {
              queue.splice(0, queue.length - 20);
            }
            queue.push(ev.data);
            flushQueue();
          }
        };

        ws.onerror = () => {
          if (!disposed) {
            setState("reconnecting");
          }
        };

        ws.onclose = () => {
          if (disposed) return;
          cleanup();
          attempt += 1;
          const delay = Math.min(15000, 1000 * Math.pow(2, Math.min(attempt - 1, 4)));
          setState("reconnecting");
          reconnectTimer = window.setTimeout(connect, delay);
        };
      });
    };

    connect();

    return () => {
      disposed = true;
      cleanup();
    };
  }, [camera.id, camera.enabled, quality, reconnectSeed]);

  const handleSnapshot = () => {
    const a = document.createElement("a");
    a.href = `/api/cameras/${camera.id}/snapshot?quality=${quality}&t=${Date.now()}`;
    a.download = `${camera.slug}-${Date.now()}.jpg`;
    a.target = "_blank";
    a.click();
  };

  const handleFullscreen = () => {
    const el = containerRef.current;
    if (!el) return;
    if (document.fullscreenElement) {
      document.exitFullscreen().catch(() => {});
    } else {
      el.requestFullscreen().catch(() => {});
    }
  };

  const transforms: string[] = [];
  if (camera.capabilities?.flipVideoHorizontal) transforms.push("scaleX(-1)");
  if (camera.capabilities?.flipVideoVertical) transforms.push("scaleY(-1)");

  const videoObjectClass =
    lensMode === "top"
      ? "object-cover object-top"
      : lensMode === "bottom"
        ? "object-cover object-bottom"
        : "object-contain";

  return (
    <div
      ref={containerRef}
      className="group relative flex aspect-video w-full flex-col overflow-hidden rounded-xl border border-[#1E2636] bg-[#07090D]"
    >
      <video
        ref={videoRef}
        autoPlay
        muted={muted}
        playsInline
        style={transforms.length > 0 ? { transform: transforms.join(" ") } : undefined}
        className={`h-full w-full ${videoObjectClass} bg-black transition-transform duration-150`}
      />

      {/* Top overlay: Camera title + live status */}
      <div className="pointer-events-none absolute inset-x-0 top-0 flex items-center justify-between bg-gradient-to-b from-black/80 via-black/35 to-transparent px-3 py-2">
        <div className="flex min-w-0 items-center gap-2">
          <span
            className={`h-2 w-2 shrink-0 rounded-full ${
              state === "live" || state === "hls"
                ? "bg-emerald-400 shadow-[0_0_8px_#10B981]"
                : state === "error"
                  ? "bg-rose-500"
                  : "bg-amber-400 animate-pulse"
            }`}
          />
          <span className="truncate text-xs font-semibold text-slate-100 sm:text-sm">
            {camera.name}
          </span>
          {!compact && camera.locationName && (
            <span className="hidden rounded bg-white/10 px-1.5 py-0.5 text-[10px] text-slate-300 sm:inline">
              {camera.locationName}
            </span>
          )}
        </div>

        <div className="flex items-center gap-1.5">
          <span className="font-mono-num rounded bg-black/60 px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wider text-slate-200 border border-white/10">
            {state === "live"
              ? `AO VIVO · ${quality === "main" ? "HD" : "SD"}`
              : state === "hls"
                ? "HLS"
                : state === "reconnecting"
                  ? "RECONECTANDO"
                  : state === "error"
                    ? "ERRO"
                    : "CONECTANDO"}
          </span>
        </div>
      </div>

      {/* Center status indicator when not yet live */}
      {state !== "live" && state !== "hls" && (
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center gap-2 bg-black/40 text-slate-300">
          {state === "error" ? (
            <WifiOff className="h-7 w-7 text-rose-400" />
          ) : (
            <RefreshCw className="h-6 w-6 animate-spin text-sky-400" />
          )}
          <span className="text-xs text-slate-300">
            {state === "error"
              ? "Stream indisponível"
              : state === "reconnecting"
                ? "Reconectando stream..."
                : "Abrindo conexão..."}
          </span>
        </div>
      )}

      {/* Bottom controls overlay */}
      {showControls && (
        <div
          className={`absolute inset-x-0 bottom-0 flex items-center justify-between bg-gradient-to-t from-black/85 via-black/40 to-transparent px-3 py-2 transition-opacity ${
            state === "error"
              ? "opacity-100"
              : "opacity-100 sm:opacity-0 sm:group-hover:opacity-100"
          }`}
        >
          <div className="flex items-center gap-1.5">
            {onToggleQuality && camera.capabilities?.hdSd !== false && (
              <button
                type="button"
                onClick={onToggleQuality}
                className="font-mono-num rounded-md bg-white/10 px-2 py-1 text-[11px] font-medium text-slate-100 hover:bg-white/20"
                title="Alternar qualidade SD / HD"
              >
                {quality === "main" ? "HD" : "SD"}
              </button>
            )}
            <button
              type="button"
              onClick={() => setMuted((m) => !m)}
              className={`rounded-md p-1.5 transition-colors ${
                muted
                  ? "bg-white/10 text-slate-300 hover:bg-white/20"
                  : "bg-emerald-500/25 text-emerald-300 hover:bg-emerald-500/35"
              }`}
              title={muted ? "Ativar áudio" : "Silenciar áudio"}
            >
              {muted ? (
                <VolumeX className="h-3.5 w-3.5" />
              ) : (
                <Volume2 className="h-3.5 w-3.5" />
              )}
            </button>
            <button
              type="button"
              onClick={() =>
                setLensMode((m) =>
                  m === "full" ? "top" : m === "top" ? "bottom" : "full"
                )
              }
              className={`flex items-center gap-1 rounded-md px-1.5 py-1 text-[10px] font-medium transition-colors ${
                lensMode !== "full"
                  ? "bg-sky-500/25 text-sky-300"
                  : "bg-white/10 text-slate-300 hover:bg-white/20"
              }`}
              title="Alternar visão (Completa / Lente Superior / Lente Inferior)"
            >
              <SplitSquareVertical className="h-3.5 w-3.5" />
              {lensMode !== "full" && (
                <span>{lensMode === "top" ? "Sup" : "Inf"}</span>
              )}
            </button>
            <button
              type="button"
              onClick={handleSnapshot}
              className="rounded-md bg-white/10 p-1.5 text-slate-100 hover:bg-white/20"
              title="Capturar foto (Snapshot)"
            >
              <CameraIcon className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={forceReconnect}
              className="rounded-md bg-white/10 p-1.5 text-slate-100 hover:bg-white/20"
              title="Recarregar stream"
            >
              <RefreshCw className="h-3.5 w-3.5" />
            </button>
          </div>

          <div className="flex items-center gap-1.5">
            {camera.capabilities?.ptz && onOpenFocus && (
              <button
                type="button"
                onClick={onOpenFocus}
                className="flex items-center gap-1 rounded-md bg-sky-500/20 px-2 py-1 text-[11px] font-medium text-sky-300 border border-sky-500/30 hover:bg-sky-500/30"
                title="Abrir controle PTZ"
              >
                <Move className="h-3.5 w-3.5" />
                <span>PTZ</span>
              </button>
            )}
            {onOpenFocus ? (
              <button
                type="button"
                onClick={onOpenFocus}
                className="rounded-md bg-white/10 p-1.5 text-slate-100 hover:bg-white/20"
                title="Abrir em foco"
              >
                <Maximize2 className="h-3.5 w-3.5" />
              </button>
            ) : (
              <button
                type="button"
                onClick={handleFullscreen}
                className="rounded-md bg-white/10 p-1.5 text-slate-100 hover:bg-white/20"
                title="Tela cheia"
              >
                <Maximize2 className="h-3.5 w-3.5" />
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
