import { NextResponse } from "next/server";

import { fetchSkyState } from "@/lib/sky/weather";

export const revalidate = 600;

export async function GET(request: Request) {
  const params = new URL(request.url).searchParams;
  const lat = Number(params.get("lat"));
  const lon = Number(params.get("lon"));

  if (!Number.isFinite(lat) || !Number.isFinite(lon) || Math.abs(lat) > 90 || Math.abs(lon) > 180) {
    return NextResponse.json({ error: "invalid coordinates" }, { status: 400 });
  }

  const state = await fetchSkyState({
    name: params.get("name")?.slice(0, 80) || "Your location",
    country: params.get("country")?.slice(0, 80) || "",
    lat,
    lon,
    timezone: params.get("tz")?.slice(0, 60) || "UTC",
  });

  return NextResponse.json(state, {
    headers: { "cache-control": "public, s-maxage=600, stale-while-revalidate=1800" },
  });
}
