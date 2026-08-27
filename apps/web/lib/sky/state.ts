export const SKY_PHASES = [
  "night",
  "dawn",
  "sunrise",
  "morning",
  "day",
  "golden",
  "sunset",
  "dusk",
] as const;

export const SKY_CONDITIONS = [
  "clear",
  "partly",
  "cloudy",
  "overcast",
  "fog",
  "drizzle",
  "rain",
  "thunder",
  "snow",
] as const;

export type SkyPhase = (typeof SKY_PHASES)[number];
export type SkyCondition = (typeof SKY_CONDITIONS)[number];
export type PrecipType = "none" | "rain" | "snow";

export type SkyPlace = {
  name: string;
  country: string;
  lat: number;
  lon: number;
  timezone: string;
};

export type SkyState = {
  phase: SkyPhase;
  condition: SkyCondition;
  sunAltitude: number;
  sunAzimuth: number;
  cloudCover: number;
  precipitation: number;
  precipType: PrecipType;
  windSpeed: number;
  isDay: boolean;
  temperatureC: number;
  place: SkyPlace;
  observedAt: string;
};

export function isSkyPhase(value: unknown): value is SkyPhase {
  return typeof value === "string" && (SKY_PHASES as readonly string[]).includes(value);
}

export function isSkyCondition(value: unknown): value is SkyCondition {
  return typeof value === "string" && (SKY_CONDITIONS as readonly string[]).includes(value);
}

export function conditionFromWmoCode(code: number): SkyCondition {
  if (code >= 95) return "thunder";
  if (code >= 85) return "snow";
  if (code >= 80) return "rain";
  if (code >= 71 && code <= 77) return "snow";
  if (code >= 66 && code <= 67) return "rain";
  if (code >= 61 && code <= 65) return "rain";
  if (code >= 51 && code <= 57) return "drizzle";
  if (code === 45 || code === 48) return "fog";
  if (code === 3) return "overcast";
  if (code === 2) return "cloudy";
  if (code === 1) return "partly";
  return "clear";
}

export function precipTypeFor(condition: SkyCondition): PrecipType {
  if (condition === "snow") return "snow";
  if (condition === "rain" || condition === "drizzle" || condition === "thunder") return "rain";
  return "none";
}

export function phaseFromAltitude(altitudeDeg: number, rising: boolean): SkyPhase {
  if (altitudeDeg < -6) return "night";
  if (altitudeDeg < 0) return rising ? "dawn" : "dusk";
  if (altitudeDeg < 6) return rising ? "sunrise" : "sunset";
  if (altitudeDeg < 25) return rising ? "morning" : "golden";
  return "day";
}

const PHASE_ALTITUDE: Record<SkyPhase, { altitude: number; rising: boolean }> = {
  night: { altitude: -32, rising: false },
  dawn: { altitude: -3, rising: true },
  sunrise: { altitude: 3, rising: true },
  morning: { altitude: 18, rising: true },
  day: { altitude: 62, rising: true },
  golden: { altitude: 12, rising: false },
  sunset: { altitude: 2, rising: false },
  dusk: { altitude: -3, rising: false },
};

export const CONDITION_DEFAULTS: Record<
  SkyCondition,
  { cloudCover: number; precipitation: number; wind: number }
> = {
  clear: { cloudCover: 0.04, precipitation: 0, wind: 6 },
  partly: { cloudCover: 0.32, precipitation: 0, wind: 9 },
  cloudy: { cloudCover: 0.62, precipitation: 0, wind: 13 },
  overcast: { cloudCover: 0.92, precipitation: 0, wind: 15 },
  fog: { cloudCover: 0.78, precipitation: 0.05, wind: 3 },
  drizzle: { cloudCover: 0.82, precipitation: 0.3, wind: 11 },
  rain: { cloudCover: 0.94, precipitation: 0.72, wind: 20 },
  thunder: { cloudCover: 0.97, precipitation: 0.9, wind: 31 },
  snow: { cloudCover: 0.88, precipitation: 0.55, wind: 10 },
};

export function synthesizeSkyState(
  phase: SkyPhase,
  condition: SkyCondition,
  place: SkyPlace,
  temperatureC = 18,
): SkyState {
  const sun = PHASE_ALTITUDE[phase];
  const defaults = CONDITION_DEFAULTS[condition];

  return {
    phase,
    condition,
    sunAltitude: sun.altitude,
    sunAzimuth: sun.rising ? 95 : 265,
    cloudCover: defaults.cloudCover,
    precipitation: defaults.precipitation,
    precipType: precipTypeFor(condition),
    windSpeed: defaults.wind,
    isDay: sun.altitude > 0,
    temperatureC: condition === "snow" ? Math.min(temperatureC, 1) : temperatureC,
    place,
    observedAt: new Date().toISOString(),
  };
}
