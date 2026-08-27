import { NextResponse } from "next/server";

import { financeUrl } from "@/lib/finance/server";
import { getUser } from "@/lib/user";

const TIMEOUT_MS = 20000;

export async function proxy(request: Request, path: string): Promise<Response> {
  const user = await getUser();
  if (!user) {
    return NextResponse.json({ success: false, message: "Sign in to continue." }, { status: 401 });
  }

  const { search } = new URL(request.url);
  const headers = new Headers({ "X-User-Id": user.id });

  let body: string | undefined;
  if (request.method !== "GET" && request.method !== "HEAD" && request.method !== "DELETE") {
    body = await request.text();
    if (body) {
      headers.set("Content-Type", "application/json");
    }
  }

  try {
    const response = await fetch(financeUrl(`${path}${search}`), {
      method: request.method,
      headers,
      body,
      cache: "no-store",
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });

    const text = await response.text();

    return new NextResponse(text || null, {
      status: response.status,
      headers: { "Content-Type": response.headers.get("Content-Type") ?? "application/json" },
    });
  } catch {
    return NextResponse.json({ success: false, message: "Could not reach your money." }, { status: 502 });
  }
}
