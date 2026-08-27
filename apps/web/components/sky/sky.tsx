"use client";

import { useEffect, useRef, useState } from "react";

import {
  createSkyRenderer,
  prefersLightweight,
  prefersReducedMotion,
  supportsWebgl2,
  type SkyRenderer,
} from "@/lib/sky/renderer";
import { loadShaderSources } from "@/lib/sky/shader-source";
import { useSky } from "./sky-provider";

export function Sky() {
  const { state } = useSky();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const rendererRef = useRef<SkyRenderer | null>(null);
  const stateRef = useRef(state);
  const [live, setLive] = useState(false);

  stateRef.current = state;

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    if (prefersReducedMotion() || prefersLightweight() || !supportsWebgl2()) return;

    let cancelled = false;
    let renderer: SkyRenderer | null = null;
    const handleResize = () => renderer?.resize();

    void loadShaderSources().then((sources) => {
      if (cancelled || !sources) return;

      renderer = createSkyRenderer(canvas, { sources, onContextLost: () => setLive(false) });
      if (!renderer) return;

      rendererRef.current = renderer;
      renderer.update(stateRef.current, true);
      setLive(true);
      window.addEventListener("resize", handleResize);
    });

    return () => {
      cancelled = true;
      window.removeEventListener("resize", handleResize);
      renderer?.dispose();
      rendererRef.current = null;
    };
  }, []);

  useEffect(() => {
    rendererRef.current?.update(state);
  }, [state]);

  return (
    <div aria-hidden className="pointer-events-none fixed inset-0 -z-10 overflow-hidden">
      <div className="bg-sky-gradient absolute inset-0 transition-[background-image] duration-1000" />
      <div className="bg-sky-glow absolute inset-0 transition-opacity duration-1000" />
      <canvas
        ref={canvasRef}
        className="absolute inset-0 size-full transition-opacity duration-700"
        style={{ opacity: live ? 1 : 0 }}
      />
    </div>
  );
}
