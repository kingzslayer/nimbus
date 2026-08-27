import type { ShaderSources } from "./shader-source";
import { OFFSET, packSky, UNIFORM_FLOAT_COUNT, type PackedSky } from "./uniforms";
import type { SkyState } from "./state";

const TRANSITION_TAU = 0.34;
const MAX_DPR = 1.5;

export type SkyRenderer = {
  update(state: SkyState, immediate?: boolean): void;
  resize(): void;
  dispose(): void;
};

export type SkyRendererOptions = {
  sources: ShaderSources;
  onContextLost?: () => void;
  quality?: number;
};

export function supportsWebgl2(): boolean {
  if (typeof document === "undefined") return false;
  try {
    const probe = document.createElement("canvas");
    return Boolean(probe.getContext("webgl2"));
  } catch {
    return false;
  }
}

export function prefersReducedMotion(): boolean {
  if (typeof window === "undefined") return false;
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function prefersLightweight(): boolean {
  if (typeof navigator === "undefined") return false;
  const connection = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection;
  return Boolean(connection?.saveData);
}

function compile(gl: WebGL2RenderingContext, type: number, source: string): WebGLShader | null {
  const shader = gl.createShader(type);
  if (!shader) return null;

  gl.shaderSource(shader, source);
  gl.compileShader(shader);

  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    if (process.env.NODE_ENV !== "production") {
      console.error(
        "[sky] shader compile failed",
        JSON.stringify({
          type: typeof source,
          length: typeof source === "string" ? source.length : null,
          head: typeof source === "string" ? source.slice(0, 40) : String(source).slice(0, 120),
          log: gl.getShaderInfoLog(shader),
        }),
      );
    }
    gl.deleteShader(shader);
    return null;
  }

  return shader;
}

export function createSkyRenderer(
  canvas: HTMLCanvasElement,
  options: SkyRendererOptions,
): SkyRenderer | null {
  const gl = canvas.getContext("webgl2", {
    alpha: false,
    antialias: false,
    depth: false,
    stencil: false,
    powerPreference: "low-power",
    preserveDrawingBuffer: false,
  });

  if (!gl) return null;

  const vertex = compile(gl, gl.VERTEX_SHADER, options.sources.vertex);
  const fragment = compile(gl, gl.FRAGMENT_SHADER, options.sources.fragment);
  if (!vertex || !fragment) return null;

  const program = gl.createProgram();
  if (!program) return null;

  gl.attachShader(program, vertex);
  gl.attachShader(program, fragment);
  gl.linkProgram(program);

  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    if (process.env.NODE_ENV !== "production") {
      console.error("[sky] program link failed", gl.getProgramInfoLog(program));
    }
    return null;
  }

  gl.deleteShader(vertex);
  gl.deleteShader(fragment);
  gl.useProgram(program);

  const vao = gl.createVertexArray();
  gl.bindVertexArray(vao);

  const location = (name: string) => gl.getUniformLocation(program, name);
  const uniforms = {
    resolution: location("uResolution"),
    time: location("uTime"),
    stops: location("uStops"),
    glow: location("uGlow"),
    cloudLit: location("uCloudLit"),
    cloudShadow: location("uCloudShadow"),
    sunUV: location("uSunUV"),
    sunAltitude: location("uSunAltitude"),
    cloudCover: location("uCloudCover"),
    cloudDensity: location("uCloudDensity"),
    precip: location("uPrecip"),
    precipType: location("uPrecipType"),
    haze: location("uHaze"),
    stars: location("uStars"),
    wind: location("uWind"),
    lightning: location("uLightning"),
  };

  const current = new Float32Array(UNIFORM_FLOAT_COUNT);
  const target = new Float32Array(UNIFORM_FLOAT_COUNT);
  let packed: PackedSky | null = null;
  let precipType = 1;
  let lightning = 0;
  let nextStrike = Number.POSITIVE_INFINITY;

  const quality = options.quality ?? 1;
  let frame = 0;
  let running = true;
  let disposed = false;
  let startTime = performance.now();
  let lastTime = startTime;

  function resize() {
    const dpr = Math.min(window.devicePixelRatio || 1, MAX_DPR) * quality;
    const width = Math.max(1, Math.floor(canvas.clientWidth * dpr));
    const height = Math.max(1, Math.floor(canvas.clientHeight * dpr));

    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
      gl!.viewport(0, 0, width, height);
    }
  }

  function update(state: SkyState, immediate = false) {
    packed = packSky(state);
    target.set(packed.data);
    precipType = packed.precipType;
    nextStrike = packed.isThunder ? performance.now() + 900 + Math.random() * 3500 : Number.POSITIVE_INFINITY;

    if (immediate) current.set(packed.data);
  }

  function render(now: number) {
    if (disposed) return;

    const deltaSeconds = Math.min((now - lastTime) / 1000, 0.1);
    lastTime = now;

    const blend = 1 - Math.exp(-deltaSeconds / TRANSITION_TAU);
    for (let i = 0; i < UNIFORM_FLOAT_COUNT; i++) {
      current[i] += (target[i] - current[i]) * blend;
    }

    if (now > nextStrike) {
      lightning = 1;
      nextStrike = now + 2500 + Math.random() * 7000;
    }
    lightning *= Math.exp(-deltaSeconds / 0.09);
    if (lightning < 0.002) lightning = 0;

    resize();

    gl!.uniform2f(uniforms.resolution, canvas.width, canvas.height);
    gl!.uniform1f(uniforms.time, (now - startTime) / 1000);
    gl!.uniform3fv(uniforms.stops, current.subarray(OFFSET.stops, OFFSET.stops + 15));
    gl!.uniform3fv(uniforms.glow, current.subarray(OFFSET.glow, OFFSET.glow + 3));
    gl!.uniform3fv(uniforms.cloudLit, current.subarray(OFFSET.cloudLit, OFFSET.cloudLit + 3));
    gl!.uniform3fv(uniforms.cloudShadow, current.subarray(OFFSET.cloudShadow, OFFSET.cloudShadow + 3));
    gl!.uniform2f(uniforms.sunUV, current[OFFSET.sunUV], current[OFFSET.sunUV + 1]);
    gl!.uniform1f(uniforms.sunAltitude, current[OFFSET.sunAltitude]);
    gl!.uniform1f(uniforms.cloudCover, current[OFFSET.cloudCover]);
    gl!.uniform1f(uniforms.cloudDensity, current[OFFSET.cloudDensity]);
    gl!.uniform1f(uniforms.precip, current[OFFSET.precip]);
    gl!.uniform1f(uniforms.precipType, precipType);
    gl!.uniform1f(uniforms.haze, current[OFFSET.haze]);
    gl!.uniform1f(uniforms.stars, current[OFFSET.stars]);
    gl!.uniform1f(uniforms.wind, current[OFFSET.wind]);
    gl!.uniform1f(uniforms.lightning, lightning);

    gl!.drawArrays(gl!.TRIANGLES, 0, 3);

    frame = requestAnimationFrame(render);
  }

  function start() {
    if (running || disposed) return;
    running = true;
    lastTime = performance.now();
    frame = requestAnimationFrame(render);
  }

  function stop() {
    running = false;
    cancelAnimationFrame(frame);
  }

  function handleVisibility() {
    if (document.hidden) stop();
    else start();
  }

  function handleContextLost(event: Event) {
    event.preventDefault();
    stop();
    options.onContextLost?.();
  }

  canvas.addEventListener("webglcontextlost", handleContextLost);
  document.addEventListener("visibilitychange", handleVisibility);

  resize();
  frame = requestAnimationFrame(render);

  return {
    update,
    resize,
    dispose() {
      disposed = true;
      stop();
      canvas.removeEventListener("webglcontextlost", handleContextLost);
      document.removeEventListener("visibilitychange", handleVisibility);
      gl.deleteProgram(program);
      gl.deleteVertexArray(vao);
      gl.getExtension("WEBGL_lose_context")?.loseContext();
    },
  };
}
