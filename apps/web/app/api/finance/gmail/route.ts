import { proxy } from "@/lib/finance/proxy";

export async function GET(request: Request) {
  return proxy(request, "/oauth/google");
}

export async function DELETE(request: Request) {
  return proxy(request, "/oauth/google");
}
