import { getPosition } from "suncalc";

import { phaseFromAltitude, type SkyPhase } from "./state";

const RAD_TO_DEG = 180 / Math.PI;
const LOOKAHEAD_MS = 10 * 60 * 1000;

export type SunPosition = {
  altitude: number;
  azimuth: number;
  rising: boolean;
  phase: SkyPhase;
};

export function sunPosition(date: Date, lat: number, lon: number): SunPosition {
  const now = getPosition(date, lat, lon);
  const later = getPosition(new Date(date.getTime() + LOOKAHEAD_MS), lat, lon);

  const altitude = now.altitude * RAD_TO_DEG;
  const azimuth = (now.azimuth * RAD_TO_DEG + 180) % 360;
  const rising = later.altitude > now.altitude;

  return { altitude, azimuth, rising, phase: phaseFromAltitude(altitude, rising) };
}

export function sunDirection(altitudeDeg: number, azimuthDeg: number): [number, number, number] {
  const altitude = altitudeDeg / RAD_TO_DEG;
  const azimuth = azimuthDeg / RAD_TO_DEG;
  const cosAlt = Math.cos(altitude);

  return [Math.sin(azimuth) * cosAlt, Math.sin(altitude), -Math.cos(azimuth) * cosAlt];
}

export function sunScreenPosition(altitudeDeg: number, azimuthDeg: number): { x: number; y: number } {
  const sweep = (((azimuthDeg - 180) % 360) + 540) % 360 - 180;
  const x = 0.5 + (sweep / 180) * 0.9;
  const y = 0.92 - Math.max(-0.25, Math.min(1, altitudeDeg / 70)) * 0.86;

  return { x: Math.max(-0.1, Math.min(1.1, x)), y };
}

export function localTimeIn(timezone: string, date = new Date()): string {
  try {
    return new Intl.DateTimeFormat("en-US", {
      hour: "numeric",
      minute: "2-digit",
      timeZone: timezone,
    }).format(date);
  } catch {
    return new Intl.DateTimeFormat("en-US", { hour: "numeric", minute: "2-digit" }).format(date);
  }
}
