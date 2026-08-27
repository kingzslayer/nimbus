import { NextResponse } from "next/server";

import { searchPlaces } from "@/lib/sky/weather";

export const revalidate = 86400;

export async function GET(request: Request) {
  const query = new URL(request.url).searchParams.get("q") ?? "";
  const results = await searchPlaces(query.slice(0, 80));

  return NextResponse.json(
    { results },
    { headers: { "cache-control": "public, s-maxage=86400, stale-while-revalidate=604800" } },
  );
}
