import { resolveSky, toCss, toCssAlpha } from "./palettes";
import { sunScreenPosition } from "./sun";
import type { SkyState } from "./state";

function lerp(a: number, b: number, t: number) {
  return a + (b - a) * t;
}

function round(value: number) {
  return Math.round(value * 1000) / 1000;
}

export function skyCssVars(state: SkyState): Record<string, string> {
  const sky = resolveSky(state);
  const c = sky.contrast;

  const isNight = state.phase === "night";
  const glowPoint = isNight
    ? sunScreenPosition(42, (state.sunAzimuth + 180) % 360)
    : sunScreenPosition(state.sunAltitude, state.sunAzimuth);

  return {
    "--sky-0": toCss(sky.stops[0]),
    "--sky-1": toCss(sky.stops[1]),
    "--sky-2": toCss(sky.stops[2]),
    "--sky-3": toCss(sky.stops[3]),
    "--sky-4": toCss(sky.stops[4]),
    "--sky-glow": toCss(sky.glow),
    "--sky-glow-x": `${round(glowPoint.x * 100)}%`,
    "--sky-glow-y": `${round(glowPoint.y * 100)}%`,
    "--sky-glow-strength": String(round(lerp(0.55, 0.18, Math.min(1, state.cloudCover)))),
    "--sky-ink": toCss(sky.ink),
    "--sky-ink-muted": toCss(sky.inkMuted),
    "--sky-contrast": String(round(c)),
    "--sky-danger": `oklch(${round(lerp(0.42, 0.78, c))} 0.19 22)`,
    "--sky-positive": `oklch(${round(lerp(0.42, 0.78, c))} 0.15 148)`,
    "--primary": toCss(sky.ink),
    "--primary-foreground": c > 0.52 ? toCss(sky.stops[0]) : "rgb(250 251 253)",
    "--ring": toCssAlpha(sky.ink, 0.45),
    "--foreground": toCss(sky.ink),
    "--card-foreground": toCss(sky.ink),
    "--popover-foreground": toCss(sky.ink),
    "--secondary-foreground": toCss(sky.ink),
    "--accent-foreground": toCss(sky.ink),
    "--muted-foreground": toCss(sky.inkMuted),
    "--border": toCssAlpha([1, 1, 1], round(lerp(0.55, 0.2, c))),
    "--input": toCssAlpha([1, 1, 1], round(lerp(0.55, 0.2, c))),
    "--secondary": toCssAlpha([1, 1, 1], round(lerp(0.4, 0.12, c))),
    "--muted": toCssAlpha([1, 1, 1], round(lerp(0.34, 0.1, c))),
    "--accent": toCssAlpha([1, 1, 1], round(lerp(0.4, 0.14, c))),
    "--glass-bg": toCssAlpha([1, 1, 1], round(lerp(0.5, 0.09, c))),
    "--glass-border": toCssAlpha([1, 1, 1], round(lerp(0.62, 0.18, c))),
    "--glass-sheen": toCssAlpha([1, 1, 1], round(lerp(0.38, 0.14, c))),
    "--glass-tint": toCssAlpha(sky.stops[2], round(lerp(0.06, 0.16, c))),
    "--glass-field-bg": toCssAlpha([1, 1, 1], round(lerp(0.42, 0.1, c))),
    "--glass-field-bg-focus": toCssAlpha([1, 1, 1], round(lerp(0.58, 0.18, c))),
    "--glass-btn-bg": toCssAlpha([1, 1, 1], round(lerp(0.72, 0.16, c))),
    "--glass-btn-bg-hover": toCssAlpha([1, 1, 1], round(lerp(0.86, 0.28, c))),
    "--glass-btn-border": toCssAlpha([1, 1, 1], round(lerp(0.85, 0.34, c))),
    "--glass-shadow": `0 1px 2px rgb(0 0 0 / ${round(lerp(0.06, 0.24, c))}), 0 24px 60px -18px rgb(0 0 0 / ${round(lerp(0.24, 0.62, c))})`,
  };
}

