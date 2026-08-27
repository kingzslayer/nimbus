import { NextResponse } from "next/server";

const REVERSE_URL = "https://api.bigdatacloud.net/data/reverse-geocode-client";

export const revalidate = 86400;

export async function GET(request: Request) {
  const params = new URL(request.url).searchParams;
  const lat = Number(params.get("lat"));
  const lon = Number(params.get("lon"));

  if (!Number.isFinite(lat) || !Number.isFinite(lon) || Math.abs(lat) > 90 || Math.abs(lon) > 180) {
    return NextResponse.json({ error: "invalid coordinates" }, { status: 400 });
  }

  const query = new URLSearchParams({
    latitude: lat.toFixed(2),
    longitude: lon.toFixed(2),
    localityLanguage: "en",
  });

  try {
    const response = await fetch(`${REVERSE_URL}?${query}`, { next: { revalidate } });
    if (!response.ok) throw new Error(`bigdatacloud ${response.status}`);

    const payload = (await response.json()) as {
      city?: string;
      locality?: string;
      principalSubdivision?: string;
      countryName?: string;
    };

    const name = payload.city || payload.locality || payload.principalSubdivision || null;

    return NextResponse.json(
      { name, country: payload.countryName ?? "" },
      { headers: { "cache-control": "public, s-maxage=86400, stale-while-revalidate=604800" } },
    );
  } catch {
    return NextResponse.json({ name: null, country: "" });
  }
}
