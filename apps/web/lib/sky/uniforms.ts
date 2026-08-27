import { resolveSky, type Rgb } from "./palettes";
import { sunScreenPosition } from "./sun";
import type { SkyState } from "./state";

export const UNIFORM_FLOAT_COUNT = 33;

export const OFFSET = {
  stops: 0,
  glow: 15,
  cloudLit: 18,
  cloudShadow: 21,
  sunUV: 24,
  sunAltitude: 26,
  cloudCover: 27,
  cloudDensity: 28,
  precip: 29,
  haze: 30,
  stars: 31,
  wind: 32,
} as const;

export type PackedSky = {
  data: Float32Array;
  precipType: number;
  isThunder: boolean;
};

function writeRgb(data: Float32Array, offset: number, [r, g, b]: Rgb, scale = 1) {
  data[offset] = r * scale;
  data[offset + 1] = g * scale;
  data[offset + 2] = b * scale;
}

export function packSky(state: SkyState): PackedSky {
  const resolved = resolveSky(state);
  const data = new Float32Array(UNIFORM_FLOAT_COUNT);

  resolved.stops.forEach((stop, index) => writeRgb(data, OFFSET.stops + index * 3, stop));

  const isNight = state.phase === "night";
  writeRgb(data, OFFSET.glow, resolved.glow, isNight ? 0.5 : 1);
  writeRgb(data, OFFSET.cloudLit, resolved.cloudLit);
  writeRgb(data, OFFSET.cloudShadow, resolved.cloudShadow);

  const body = isNight
    ? sunScreenPosition(42, (state.sunAzimuth + 180) % 360)
    : sunScreenPosition(state.sunAltitude, state.sunAzimuth);

  data[OFFSET.sunUV] = body.x;
  data[OFFSET.sunUV + 1] = 1 - body.y;
  data[OFFSET.sunAltitude] = isNight
    ? 0.35
    : Math.max(-1, Math.min(1, state.sunAltitude / 60));

  const cover = Math.max(0, Math.min(1, state.cloudCover));
  data[OFFSET.cloudCover] = cover;
  data[OFFSET.cloudDensity] = Math.max(0.25, Math.min(1, cover * 0.6 + state.precipitation * 0.5));
  data[OFFSET.precip] = Math.max(0, Math.min(1, state.precipitation));
  data[OFFSET.haze] = resolved.haze;
  data[OFFSET.stars] = resolved.starOpacity;
  data[OFFSET.wind] = Math.max(2, Math.min(45, state.windSpeed));

  return {
    data,
    precipType: state.precipType === "snow" ? 2 : 1,
    isThunder: state.condition === "thunder",
  };
}
