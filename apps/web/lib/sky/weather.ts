import { sunPosition } from "./sun";
import {
  CONDITION_DEFAULTS,
  conditionFromWmoCode,
  precipTypeFor,
  synthesizeSkyState,
  type SkyPlace,
  type SkyState,
} from "./state";

const FORECAST_URL = "https://api.open-meteo.com/v1/forecast";
const GEOCODE_URL = "https://geocoding-api.open-meteo.com/v1/search";

type OpenMeteoCurrent = {
  time?: string;
  temperature_2m?: number;
  weather_code?: number;
  cloud_cover?: number;
  precipitation?: number;
  wind_speed_10m?: number;
  is_day?: number;
};

export async function fetchSkyState(place: SkyPlace, revalidate = 600): Promise<SkyState> {
  const params = new URLSearchParams({
    latitude: place.lat.toFixed(4),
    longitude: place.lon.toFixed(4),
    current: "temperature_2m,weather_code,cloud_cover,precipitation,wind_speed_10m,is_day",
    timezone: "auto",
  });

  try {
    const response = await fetch(`${FORECAST_URL}?${params}`, { next: { revalidate } });
    if (!response.ok) throw new Error(`open-meteo ${response.status}`);

    const payload = (await response.json()) as { current?: OpenMeteoCurrent; timezone?: string };
    const current = payload.current ?? {};

    const resolved: SkyPlace = { ...place, timezone: payload.timezone ?? place.timezone };
    const sun = sunPosition(new Date(), resolved.lat, resolved.lon);
    const condition = conditionFromWmoCode(current.weather_code ?? 0);
    const defaults = CONDITION_DEFAULTS[condition];

    const measuredPrecip = Math.min(1, (current.precipitation ?? 0) / 3);
    const measuredCloud = (current.cloud_cover ?? 0) / 100;

    return {
      phase: sun.phase,
      condition,
      sunAltitude: sun.altitude,
      sunAzimuth: sun.azimuth,
      cloudCover: Math.max(defaults.cloudCover * 0.85, measuredCloud),
      precipitation: Math.max(defaults.precipitation * 0.8, measuredPrecip),
      precipType: precipTypeFor(condition),
      windSpeed: current.wind_speed_10m ?? 8,
      isDay: current.is_day === 1,
      temperatureC: current.temperature_2m ?? 18,
      place: resolved,
      observedAt: current.time ?? new Date().toISOString(),
    };
  } catch {
    const sun = sunPosition(new Date(), place.lat, place.lon);
    return synthesizeSkyState(sun.phase, "partly", place);
  }
}

export type GeocodeResult = SkyPlace & { id: number; admin: string | null };

export async function searchPlaces(query: string, revalidate = 86400): Promise<GeocodeResult[]> {
  if (query.trim().length < 2) return [];

  const params = new URLSearchParams({ name: query.trim(), count: "8", language: "en", format: "json" });

  try {
    const response = await fetch(`${GEOCODE_URL}?${params}`, { next: { revalidate } });
    if (!response.ok) return [];

    const payload = (await response.json()) as {
      results?: Array<{
        id: number;
        name: string;
        country?: string;
        admin1?: string;
        latitude: number;
        longitude: number;
        timezone?: string;
      }>;
    };

    return (payload.results ?? []).map((result) => ({
      id: result.id,
      name: result.name,
      country: result.country ?? "",
      admin: result.admin1 ?? null,
      lat: result.latitude,
      lon: result.longitude,
      timezone: result.timezone ?? "UTC",
    }));
  } catch {
    return [];
  }
}
