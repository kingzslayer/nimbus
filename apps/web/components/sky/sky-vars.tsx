import { skyCssVars } from "@/lib/sky/css-vars";
import type { SkyState } from "@/lib/sky/state";

export function SkyVars({ state }: { state: SkyState }) {
  const declarations = Object.entries(skyCssVars(state))
    .map(([property, value]) => `${property}:${value}`)
    .join(";");

  return <style>{`:root{${declarations}}`}</style>;
}
