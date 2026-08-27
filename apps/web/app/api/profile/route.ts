import { cookies } from "next/headers";
import { NextResponse } from "next/server";

import { apiUrl } from "@/lib/auth";
import { SESSION_COOKIE } from "@/lib/session";

export async function PATCH(request: Request) {
  let name: unknown;

  try {
    ({ name } = await request.json());
  } catch {
    return NextResponse.json({ error: "Invalid request body." }, { status: 400 });
  }

  if (typeof name !== "string" || name.trim().length === 0) {
    return NextResponse.json({ error: "Missing name." }, { status: 400 });
  }

  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) {
    return NextResponse.json({ error: "No session." }, { status: 401 });
  }

  try {
    const response = await fetch(apiUrl("/auth/profile"), {
      method: "PATCH",
      headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
      body: JSON.stringify({ name: name.trim() }),
      cache: "no-store",
    });

    if (!response.ok) {
      return NextResponse.json({ error: "Could not save your name." }, { status: response.status });
    }
  } catch {
    return NextResponse.json({ error: "Could not save your name." }, { status: 502 });
  }

  return NextResponse.json({ ok: true });
}
