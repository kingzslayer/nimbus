"use client";

import { useEffect, useRef, useState } from "react";
import { CrosshairIcon, MagnifyingGlassIcon, SpinnerIcon } from "@phosphor-icons/react";

import { Button } from "@/components/ui/button";
import { Dialog, DialogClose, DialogDescription, DialogPopup, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import type { GeocodeResult } from "@/lib/sky/weather";
import { useSky } from "./sky-provider";

const STATUS_MESSAGE: Partial<Record<string, string>> = {
  denied: "Your browser blocked the request. Allow location in the address bar, or search for a city below.",
  unavailable: "This browser can't share a location. Search for a city below instead.",
  insecure: "Location needs a secure connection. Open the site on localhost or over https, or search below.",
  error: "Couldn't reach the weather service just now. Try again, or search for a city below.",
};

export function LocationDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { setPlace, syncBrowserLocation, status } = useSky();
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<GeocodeResult[]>([]);
  const [searching, setSearching] = useState(false);
  const requestId = useRef(0);

  useEffect(() => {
    if (query.trim().length < 2) {
      setResults([]);
      setSearching(false);
      return;
    }

    const id = ++requestId.current;
    setSearching(true);

    const timer = setTimeout(async () => {
      try {
        const response = await fetch(`/api/geocode?q=${encodeURIComponent(query.trim())}`);
        const payload = (await response.json()) as { results?: GeocodeResult[] };
        if (id === requestId.current) setResults(payload.results ?? []);
      } catch {
        if (id === requestId.current) setResults([]);
      } finally {
        if (id === requestId.current) setSearching(false);
      }
    }, 280);

    return () => clearTimeout(timer);
  }, [query]);

  async function choose(result: GeocodeResult) {
    await setPlace({
      name: result.name,
      country: result.country,
      lat: result.lat,
      lon: result.lon,
      timezone: result.timezone,
    });
    onOpenChange(false);
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <DialogTitle>Want to see your sky?</DialogTitle>
        <DialogDescription>
          Right now you&apos;re looking at somewhere else in the world. Swap it for your own weather, or pick
          any city you like — entirely up to you.
        </DialogDescription>

        <div className="mt-5 flex flex-col gap-3">
          <Button
            size="lg"
            className="h-11 w-full rounded-full"
            onClick={async () => {
              const located = await syncBrowserLocation();
              if (located) onOpenChange(false);
            }}
            disabled={status === "locating"}
          >
            {status === "locating" ? (
              <SpinnerIcon data-icon="inline-start" className="animate-spin" />
            ) : (
              <CrosshairIcon data-icon="inline-start" />
            )}
            {status === "locating" ? "Finding you" : "Use my location"}
          </Button>

          {STATUS_MESSAGE[status] ? (
            <p className="px-1 text-xs leading-relaxed text-ink-muted">{STATUS_MESSAGE[status]}</p>
          ) : null}

          <div className="relative">
            <MagnifyingGlassIcon className="absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-ink-muted" />
            <Input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Or search any city"
              className="h-11 pl-10"
              autoComplete="off"
            />
          </div>

          {results.length > 0 ? (
            <ul className="max-h-56 overflow-y-auto rounded-2xl border border-glass-border">
              {results.map((result) => (
                <li key={result.id}>
                  <button
                    type="button"
                    onClick={() => choose(result)}
                    className="flex w-full items-baseline justify-between gap-3 px-4 py-2.5 text-left text-sm transition-colors hover:bg-white/10"
                  >
                    <span className="font-medium">{result.name}</span>
                    <span className="truncate text-xs text-ink-muted">
                      {[result.admin, result.country].filter(Boolean).join(", ")}
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          ) : null}

          {searching && results.length === 0 ? (
            <p className="px-1 text-xs text-ink-muted">Searching…</p>
          ) : null}

          <DialogClose
            render={
              <Button variant="ghost" size="sm" className="mt-1 w-full rounded-full">
                Keep looking at this one
              </Button>
            }
          />
        </div>
      </DialogPopup>
    </Dialog>
  );
}
