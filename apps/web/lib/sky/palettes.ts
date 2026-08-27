import type { SkyCondition, SkyPhase, SkyState } from "./state";

export type Rgb = [number, number, number];

export type PhasePalette = {
  stops: [Rgb, Rgb, Rgb, Rgb, Rgb];
  glow: Rgb;
  cloudLit: Rgb;
  cloudShadow: Rgb;
  starOpacity: number;
};

export type ConditionModifier = {
  grey: number;
  desaturate: number;
  darken: number;
  haze: number;
  cloudCover: number;
  cloudDensity: number;
  greyTint: Rgb;
};

export type ResolvedSky = {
  stops: [Rgb, Rgb, Rgb, Rgb, Rgb];
  glow: Rgb;
  cloudLit: Rgb;
  cloudShadow: Rgb;
  haze: number;
  starOpacity: number;
  contrast: number;
  ink: Rgb;
  inkMuted: Rgb;
};

function rgb(hex: string): Rgb {
  const value = parseInt(hex.replace("#", ""), 16);
  return [((value >> 16) & 255) / 255, ((value >> 8) & 255) / 255, (value & 255) / 255];
}

export const PHASE_PALETTES: Record<SkyPhase, PhasePalette> = {
  night: {
    stops: [rgb("#04060e"), rgb("#080d1c"), rgb("#101a30"), rgb("#1a2440"), rgb("#25314f")],
    glow: rgb("#cfd8ee"),
    cloudLit: rgb("#2b3550"),
    cloudShadow: rgb("#0b1020"),
    starOpacity: 1,
  },
  dawn: {
    stops: [rgb("#141d3c"), rgb("#272f5a"), rgb("#483d6c"), rgb("#7c5474"), rgb("#c4746c")],
    glow: rgb("#ff9d76"),
    cloudLit: rgb("#8c6a83"),
    cloudShadow: rgb("#2a2547"),
    starOpacity: 0.45,
  },
  sunrise: {
    stops: [rgb("#2b4d85"), rgb("#4a72a6"), rgb("#8ea0bf"), rgb("#e0a882"), rgb("#ffb26b")],
    glow: rgb("#ffd39a"),
    cloudLit: rgb("#ffcda0"),
    cloudShadow: rgb("#5a5878"),
    starOpacity: 0.12,
  },
  morning: {
    stops: [rgb("#2c6cc2"), rgb("#4a8ad7"), rgb("#74a9e4"), rgb("#a6c9ee"), rgb("#d6e5f6")],
    glow: rgb("#fff3d0"),
    cloudLit: rgb("#ffffff"),
    cloudShadow: rgb("#93a9c4"),
    starOpacity: 0,
  },
  day: {
    stops: [rgb("#1d6cce"), rgb("#3985dc"), rgb("#62a2e7"), rgb("#96c4f0"), rgb("#d2e6f8")],
    glow: rgb("#ffffff"),
    cloudLit: rgb("#ffffff"),
    cloudShadow: rgb("#8fa8c6"),
    starOpacity: 0,
  },
  golden: {
    stops: [rgb("#2a61a6"), rgb("#527ebb"), rgb("#92a2bd"), rgb("#dfa878"), rgb("#ffc078")],
    glow: rgb("#ffd9a0"),
    cloudLit: rgb("#ffd6ab"),
    cloudShadow: rgb("#6f7796"),
    starOpacity: 0,
  },
  sunset: {
    stops: [rgb("#1c3b73"), rgb("#3b4d84"), rgb("#785280"), rgb("#d0697a"), rgb("#ff9557")],
    glow: rgb("#ffb268"),
    cloudLit: rgb("#f2a07f"),
    cloudShadow: rgb("#43395f"),
    starOpacity: 0.2,
  },
  dusk: {
    stops: [rgb("#0e1836"), rgb("#1c244e"), rgb("#383162"), rgb("#63406a"), rgb("#9c5568")],
    glow: rgb("#e08a72"),
    cloudLit: rgb("#6e5570"),
    cloudShadow: rgb("#151b39"),
    starOpacity: 0.6,
  },
};

export const CONDITION_MODIFIERS: Record<SkyCondition, ConditionModifier> = {
  clear: { grey: 0, desaturate: 0, darken: 0, haze: 0.04, cloudCover: 0.02, cloudDensity: 0.3, greyTint: rgb("#9aa6b4") },
  partly: { grey: 0.06, desaturate: 0.04, darken: 0.02, haze: 0.09, cloudCover: 0.34, cloudDensity: 0.42, greyTint: rgb("#9aa6b4") },
  cloudy: { grey: 0.22, desaturate: 0.16, darken: 0.06, haze: 0.16, cloudCover: 0.64, cloudDensity: 0.55, greyTint: rgb("#8e99a8") },
  overcast: { grey: 0.5, desaturate: 0.42, darken: 0.14, haze: 0.3, cloudCover: 0.95, cloudDensity: 0.78, greyTint: rgb("#828d9c") },
  fog: { grey: 0.62, desaturate: 0.6, darken: 0.06, haze: 0.74, cloudCover: 0.72, cloudDensity: 0.5, greyTint: rgb("#a8adb4") },
  drizzle: { grey: 0.46, desaturate: 0.44, darken: 0.16, haze: 0.4, cloudCover: 0.86, cloudDensity: 0.7, greyTint: rgb("#79848f") },
  rain: { grey: 0.56, desaturate: 0.54, darken: 0.24, haze: 0.44, cloudCover: 0.95, cloudDensity: 0.85, greyTint: rgb("#6c7783") },
  thunder: { grey: 0.62, desaturate: 0.62, darken: 0.36, haze: 0.48, cloudCover: 0.99, cloudDensity: 0.95, greyTint: rgb("#565f6c") },
  snow: { grey: 0.52, desaturate: 0.56, darken: 0.02, haze: 0.52, cloudCover: 0.9, cloudDensity: 0.72, greyTint: rgb("#b6c0cc") },
};

function mix(a: Rgb, b: Rgb, t: number): Rgb {
  return [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];
}

function luminance([r, g, b]: Rgb): number {
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function desaturate(color: Rgb, amount: number): Rgb {
  const l = luminance(color);
  return mix(color, [l, l, l], amount);
}

function applyModifier(color: Rgb, modifier: ConditionModifier): Rgb {
  const greyed = mix(desaturate(color, modifier.desaturate), modifier.greyTint, modifier.grey * 0.55);
  return [
    greyed[0] * (1 - modifier.darken),
    greyed[1] * (1 - modifier.darken),
    greyed[2] * (1 - modifier.darken),
  ];
}

export function resolveSky(state: Pick<SkyState, "phase" | "condition" | "cloudCover">): ResolvedSky {
  const palette = PHASE_PALETTES[state.phase];
  const modifier = CONDITION_MODIFIERS[state.condition];

  const stops = palette.stops.map((stop) => applyModifier(stop, modifier)) as [Rgb, Rgb, Rgb, Rgb, Rgb];
  const glow = applyModifier(palette.glow, modifier);

  const contentLuminance = (luminance(stops[1]) + luminance(stops[2]) + luminance(stops[3])) / 3;
  const contrast = Math.max(0, Math.min(1, 1 - contentLuminance * 1.35));
  const light = contrast > 0.52;

  return {
    stops,
    glow,
    cloudLit: applyModifier(palette.cloudLit, modifier),
    cloudShadow: applyModifier(palette.cloudShadow, modifier),
    haze: modifier.haze,
    starOpacity: palette.starOpacity * (1 - Math.min(1, state.cloudCover * 1.1)),
    contrast,
    ink: light ? rgb("#f6f8fc") : rgb("#0d1420"),
    inkMuted: light ? rgb("#b9c4d6") : rgb("#41506a"),
  };
}

export function toCss([r, g, b]: Rgb): string {
  const channel = (value: number) => Math.round(Math.max(0, Math.min(1, value)) * 255);
  return `rgb(${channel(r)} ${channel(g)} ${channel(b)})`;
}

export function toCssAlpha([r, g, b]: Rgb, alpha: number): string {
  const channel = (value: number) => Math.round(Math.max(0, Math.min(1, value)) * 255);
  return `rgb(${channel(r)} ${channel(g)} ${channel(b)} / ${alpha})`;
}
