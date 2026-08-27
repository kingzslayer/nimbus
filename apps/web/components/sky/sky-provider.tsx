"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";

import { skyCssVars } from "@/lib/sky/css-vars";
import { isSkyCondition, isSkyPhase, synthesizeSkyState, type SkyPlace, type SkyState } from "@/lib/sky/state";

const STORAGE_KEY = "nimbus.sky.place";

type LocationStatus = "idle" | "locating" | "denied" | "unavailable" | "insecure" | "error";

type SkyContextValue = {
  state: SkyState;
  status: LocationStatus;
  isPinned: boolean;
  setPlace: (place: SkyPlace) => Promise<boolean>;
  syncBrowserLocation: () => Promise<boolean>;
  previewState: (state: SkyState | null) => void;
};

const SkyContext = createContext<SkyContextValue | null>(null);

export function useSky() {
  const context = useContext(SkyContext);
  if (!context) throw new Error("useSky must be used inside <SkyProvider>");
  return context;
}

function readStoredPlace(): SkyPlace | null {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as SkyPlace;
    return Number.isFinite(parsed?.lat) && Number.isFinite(parsed?.lon) ? parsed : null;
  } catch {
    return null;
  }
}

function cityFromTimezone(timezone: string): string {
  const segment = timezone.split("/").pop() ?? "";
  return segment.replace(/_/g, " ") || "Your location";
}

async function reverseGeocode(lat: number, lon: number): Promise<{ name: string; country: string } | null> {
  try {
    const response = await fetch(`/api/reverse-geocode?lat=${lat}&lon=${lon}`);
    if (!response.ok) return null;

    const payload = (await response.json()) as { name: string | null; country: string };
    return payload.name ? { name: payload.name, country: payload.country } : null;
  } catch {
    return null;
  }
}

async function loadSkyState(place: SkyPlace): Promise<SkyState | null> {
  const params = new URLSearchParams({
    lat: String(place.lat),
    lon: String(place.lon),
    name: place.name,
    country: place.country,
    tz: place.timezone,
  });

  try {
    const response = await fetch(`/api/weather?${params}`);
    if (!response.ok) return null;
    return (await response.json()) as SkyState;
  } catch {
    return null;
  }
}

export function SkyProvider({
  initialState,
  children,
}: {
  initialState: SkyState;
  children: React.ReactNode;
}) {
  const [state, setState] = useState(initialState);
  const [preview, setPreview] = useState<SkyState | null>(null);
  const [status, setStatus] = useState<LocationStatus>("idle");
  const [isPinned, setIsPinned] = useState(false);
  const hydrated = useRef(false);

  const active = preview ?? state;

  useEffect(() => {
    const root = document.documentElement;
    const vars = skyCssVars(active);

    for (const [property, value] of Object.entries(vars)) {
      root.style.setProperty(property, value);
    }

    return () => {
      for (const property of Object.keys(vars)) {
        root.style.removeProperty(property);
      }
    };
  }, [active]);

  useEffect(() => {
    if (hydrated.current) return;
    hydrated.current = true;

    const params = new URLSearchParams(window.location.search);
    const phase = params.get("sky_phase");
    const condition = params.get("sky");

    if (process.env.NODE_ENV !== "production" && (isSkyPhase(phase) || isSkyCondition(condition))) {
      setState((previous) =>
        synthesizeSkyState(
          isSkyPhase(phase) ? phase : previous.phase,
          isSkyCondition(condition) ? condition : previous.condition,
          previous.place,
          previous.temperatureC,
        ),
      );
      setIsPinned(true);
      return;
    }

    const stored = readStoredPlace();
    if (!stored) return;

    setIsPinned(true);
    void loadSkyState(stored).then((next) => next && setState(next));
  }, []);

  const setPlace = useCallback(async (place: SkyPlace) => {
    const next = await loadSkyState(place);

    if (!next) {
      setStatus("error");
      return false;
    }

    setState(next);
    setIsPinned(true);
    setStatus("idle");
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(place));
    } catch {}

    return true;
  }, []);

  const syncBrowserLocation = useCallback(async () => {
    if (typeof navigator === "undefined" || !navigator.geolocation) {
      setStatus("unavailable");
      return false;
    }

    if (!window.isSecureContext) {
      setStatus("insecure");
      return false;
    }

    setStatus("locating");

    const position = await new Promise<GeolocationPosition | null>((resolve) => {
      navigator.geolocation.getCurrentPosition(
        (result) => resolve(result),
        () => resolve(null),
        { enableHighAccuracy: false, timeout: 12000, maximumAge: 600000 },
      );
    });

    if (!position) {
      setStatus("denied");
      return false;
    }

    const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
    const lat = Number(position.coords.latitude.toFixed(2));
    const lon = Number(position.coords.longitude.toFixed(2));
    const resolved = await reverseGeocode(lat, lon);

    return setPlace({
      name: resolved?.name || cityFromTimezone(timezone),
      country: resolved?.country ?? "",
      lat,
      lon,
      timezone,
    });
  }, [setPlace]);

  const value = useMemo<SkyContextValue>(
    () => ({ state: active, status, isPinned, setPlace, syncBrowserLocation, previewState: setPreview }),
    [active, status, isPinned, setPlace, syncBrowserLocation],
  );

  return <SkyContext.Provider value={value}>{children}</SkyContext.Provider>;
}
