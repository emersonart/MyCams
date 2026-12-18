import { useCallback, useEffect, useRef, useState } from "react";
import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Bookmark,
  FlipHorizontal2,
  FlipVertical2,
  Plus,
  Square,
  Trash2,
  ZoomIn,
  ZoomOut,
} from "lucide-react";
import { api } from "../lib/api";
import type { Camera, CameraPreset, Capabilities, PtzAction } from "../types";

interface PtzControlsProps {
  camera: Camera;
  canManagePresets: boolean;
  onCameraUpdated?: (cam: Camera) => void;
}

export function PtzControls({
  camera,
  canManagePresets,
  onCameraUpdated,
}: PtzControlsProps) {
  const [speed, setSpeed] = useState(5);
  const [presets, setPresets] = useState<CameraPreset[]>([]);
  const [newPresetName, setNewPresetName] = useState("");
  const [feedback, setFeedback] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const activeActionRef = useRef<PtzAction | null>(null);
  const speedRef = useRef(speed);
  speedRef.current = speed;

  const loadPresets = useCallback(async () => {
    try {
      const res = await api.listPresets(camera.id);
      setPresets(res.presets);
    } catch {
      // ignore
    }
  }, [camera.id]);

  useEffect(() => {
    loadPresets();
  }, [loadPresets]);

  useEffect(() => {
    return () => {
      const active = activeActionRef.current;
      if (active) {
        activeActionRef.current = null;
        void api.sendPTZ(camera.id, "stop", speedRef.current, active).catch(() => {});
      }
    };
  }, [camera.id]);

  const sendAction = async (action: PtzAction, lastAction?: PtzAction) => {
    try {
      await api.sendPTZ(camera.id, action, speed, lastAction);
      setFeedback(null);
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Erro ao mover PTZ");
    }
  };

  const stopIfHolding = () => {
    const active = activeActionRef.current;
    if (!active) return;
    activeActionRef.current = null;
    void sendAction("stop", active);
  };

  const holdProps = (action: PtzAction) => ({
    onPointerDown: (e: React.PointerEvent<HTMLButtonElement>) => {
      e.preventDefault();
      try {
        e.currentTarget.setPointerCapture(e.pointerId);
      } catch {
        // ignore if unsupported
      }
      activeActionRef.current = action;
      void sendAction(action);
    },
    onPointerUp: stopIfHolding,
    onPointerCancel: stopIfHolding,
    onLostPointerCapture: stopIfHolding,
  });

  const handleSavePreset = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newPresetName.trim()) return;
    setBusy(true);
    try {
      await api.createPreset(camera.id, newPresetName.trim());
      setNewPresetName("");
      await loadPresets();
      setFeedback("Preset salvo");
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Erro ao salvar preset");
    } finally {
      setBusy(false);
    }
  };

  const handleGotoPreset = async (presetId: number) => {
    try {
      await api.gotoPreset(camera.id, presetId);
      setFeedback(null);
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Erro ao ir para preset");
    }
  };

  const handleDeletePreset = async (presetId: number) => {
    try {
      await api.deletePreset(camera.id, presetId);
      await loadPresets();
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Erro ao remover preset");
    }
  };

  const toggleInversion = async (
    key:
      | "invertPtzHorizontal"
      | "invertPtzVertical"
      | "flipVideoHorizontal"
      | "flipVideoVertical"
  ) => {
    const nextCaps: Capabilities = {
      ...camera.capabilities,
      [key]: !camera.capabilities?.[key],
    };
    try {
      const res = await api.updateCameraCapabilities(camera.id, nextCaps);
      onCameraUpdated?.(res.camera);
      setFeedback(null);
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Erro ao atualizar inversão");
    }
  };

  return (
    <div className="rounded-xl border border-[#1E2636] bg-[#121722] p-4 space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-sm font-semibold text-slate-100">Controle PTZ</h3>
          <p className="text-xs text-slate-400">
            Protocolo:{" "}
            <span className="font-mono-num uppercase text-sky-400">
              {camera.controlProtocol}
            </span>{" "}
            · Segure para mover
          </p>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-xs text-slate-400">Vel.</span>
          <input
            type="range"
            min={1}
            max={8}
            value={speed}
            onChange={(e) => setSpeed(Number(e.target.value))}
            className="w-20 accent-sky-400"
          />
          <span className="font-mono-num text-xs text-slate-200">{speed}</span>
        </div>
      </div>

      {/* D-Pad + Zoom */}
      <div className="flex flex-wrap items-center justify-center gap-6">
        <div className="grid grid-cols-3 gap-2 select-none touch-none">
          <div />
          <button
            type="button"
            {...holdProps("up")}
            className="flex h-12 w-12 items-center justify-center rounded-xl border border-[#1E2636] bg-[#171E2C] text-slate-100 active:bg-sky-500/30 hover:border-sky-500/40"
            title="Cima"
          >
            <ArrowUp className="h-5 w-5" />
          </button>
          <div />

          <button
            type="button"
            {...holdProps("left")}
            className="flex h-12 w-12 items-center justify-center rounded-xl border border-[#1E2636] bg-[#171E2C] text-slate-100 active:bg-sky-500/30 hover:border-sky-500/40"
            title="Esquerda"
          >
            <ArrowLeft className="h-5 w-5" />
          </button>
          <button
            type="button"
            onClick={() => void sendAction("stop")}
            className="flex h-12 w-12 items-center justify-center rounded-xl border border-rose-500/30 bg-rose-500/10 text-rose-300 hover:bg-rose-500/20"
            title="Parar"
          >
            <Square className="h-4 w-4 fill-current" />
          </button>
          <button
            type="button"
            {...holdProps("right")}
            className="flex h-12 w-12 items-center justify-center rounded-xl border border-[#1E2636] bg-[#171E2C] text-slate-100 active:bg-sky-500/30 hover:border-sky-500/40"
            title="Direita"
          >
            <ArrowRight className="h-5 w-5" />
          </button>

          <div />
          <button
            type="button"
            {...holdProps("down")}
            className="flex h-12 w-12 items-center justify-center rounded-xl border border-[#1E2636] bg-[#171E2C] text-slate-100 active:bg-sky-500/30 hover:border-sky-500/40"
            title="Baixo"
          >
            <ArrowDown className="h-5 w-5" />
          </button>
          <div />
        </div>

        <div className="flex flex-col gap-2 select-none touch-none">
          <button
            type="button"
            {...holdProps("zoom_in")}
            className="flex items-center gap-2 rounded-xl border border-[#1E2636] bg-[#171E2C] px-4 py-2.5 text-xs font-medium text-slate-100 active:bg-sky-500/30 hover:border-sky-500/40"
          >
            <ZoomIn className="h-4 w-4 text-sky-400" />
            <span>Zoom +</span>
          </button>
          <button
            type="button"
            {...holdProps("zoom_out")}
            className="flex items-center gap-2 rounded-xl border border-[#1E2636] bg-[#171E2C] px-4 py-2.5 text-xs font-medium text-slate-100 active:bg-sky-500/30 hover:border-sky-500/40"
          >
            <ZoomOut className="h-4 w-4 text-sky-400" />
            <span>Zoom -</span>
          </button>
        </div>
      </div>

      {/* Presets */}
      <div className="border-t border-[#1E2636] pt-3 space-y-2.5">
        <div className="flex items-center justify-between">
          <span className="flex items-center gap-1.5 text-xs font-medium text-slate-300">
            <Bookmark className="h-3.5 w-3.5 text-emerald-400" />
            Posições Salvas (Presets)
          </span>
        </div>

        {presets.length === 0 ? (
          <p className="text-xs text-slate-500">Nenhum preset salvo ainda.</p>
        ) : (
          <div className="flex flex-wrap gap-2">
            {presets.map((p) => (
              <div
                key={p.id}
                className="flex items-center rounded-lg border border-[#1E2636] bg-[#171E2C] text-xs"
              >
                <button
                  type="button"
                  onClick={() => void handleGotoPreset(p.id)}
                  className="px-2.5 py-1.5 text-slate-200 hover:text-sky-300"
                >
                  {p.name}
                </button>
                {canManagePresets && (
                  <button
                    type="button"
                    onClick={() => void handleDeletePreset(p.id)}
                    className="border-l border-[#1E2636] px-2 py-1.5 text-slate-500 hover:text-rose-400"
                    title="Remover preset"
                  >
                    <Trash2 className="h-3 w-3" />
                  </button>
                )}
              </div>
            ))}
          </div>
        )}

        {canManagePresets && (
          <form onSubmit={handleSavePreset} className="flex gap-2">
            <input
              type="text"
              value={newPresetName}
              onChange={(e) => setNewPresetName(e.target.value)}
              placeholder="Nome da posição atual (ex: Portão)"
              className="flex-1 rounded-lg border border-[#1E2636] bg-[#0B0E14] px-3 py-1.5 text-xs text-slate-100 placeholder:text-slate-500 focus:border-sky-500 focus:outline-none"
            />
            <button
              type="submit"
              disabled={busy || !newPresetName.trim()}
              className="flex items-center gap-1 rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
            >
              <Plus className="h-3.5 w-3.5" />
              <span>Salvar</span>
            </button>
          </form>
        )}
      </div>

      {/* Inversion toggles */}
      {canManagePresets && (
        <div className="border-t border-[#1E2636] pt-3 space-y-2">
          <span className="block text-xs font-medium text-slate-300">
            Inversão
          </span>
          <div className="grid grid-cols-2 gap-2 text-xs">
            <button
              type="button"
              onClick={() => void toggleInversion("invertPtzHorizontal")}
              className={`flex items-center justify-center gap-1.5 rounded-lg border px-2.5 py-1.5 font-medium transition-colors ${
                camera.capabilities?.invertPtzHorizontal
                  ? "border-sky-500/40 bg-sky-500/20 text-sky-300"
                  : "border-[#1E2636] bg-[#171E2C] text-slate-300 hover:border-slate-600"
              }`}
            >
              <FlipHorizontal2 className="h-3.5 w-3.5" />
              <span>PTZ Horiz.</span>
            </button>
            <button
              type="button"
              onClick={() => void toggleInversion("invertPtzVertical")}
              className={`flex items-center justify-center gap-1.5 rounded-lg border px-2.5 py-1.5 font-medium transition-colors ${
                camera.capabilities?.invertPtzVertical
                  ? "border-sky-500/40 bg-sky-500/20 text-sky-300"
                  : "border-[#1E2636] bg-[#171E2C] text-slate-300 hover:border-slate-600"
              }`}
            >
              <FlipVertical2 className="h-3.5 w-3.5" />
              <span>PTZ Vert.</span>
            </button>
            <button
              type="button"
              onClick={() => void toggleInversion("flipVideoHorizontal")}
              className={`flex items-center justify-center gap-1.5 rounded-lg border px-2.5 py-1.5 font-medium transition-colors ${
                camera.capabilities?.flipVideoHorizontal
                  ? "border-emerald-500/40 bg-emerald-500/20 text-emerald-300"
                  : "border-[#1E2636] bg-[#171E2C] text-slate-300 hover:border-slate-600"
              }`}
            >
              <FlipHorizontal2 className="h-3.5 w-3.5" />
              <span>Vídeo Horiz.</span>
            </button>
            <button
              type="button"
              onClick={() => void toggleInversion("flipVideoVertical")}
              className={`flex items-center justify-center gap-1.5 rounded-lg border px-2.5 py-1.5 font-medium transition-colors ${
                camera.capabilities?.flipVideoVertical
                  ? "border-emerald-500/40 bg-emerald-500/20 text-emerald-300"
                  : "border-[#1E2636] bg-[#171E2C] text-slate-300 hover:border-slate-600"
              }`}
            >
              <FlipVertical2 className="h-3.5 w-3.5" />
              <span>Vídeo Vert.</span>
            </button>
          </div>
        </div>
      )}

      {feedback && (
        <p className="rounded-lg bg-slate-800/70 px-3 py-1.5 text-xs text-amber-300">
          {feedback}
        </p>
      )}
    </div>
  );
}
