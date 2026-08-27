import { proxy } from "@/lib/finance/proxy";

async function forward(request: Request, ctx: RouteContext<"/api/finance/[...path]">) {
  const { path } = await ctx.params;
  return proxy(request, `/finance/${path.join("/")}`);
}

export const GET = forward;
export const POST = forward;
export const PATCH = forward;
export const DELETE = forward;
