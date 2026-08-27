import { Sky } from "@/components/sky/sky";
import { SkyProvider } from "@/components/sky/sky-provider";
import { SkyVars } from "@/components/sky/sky-vars";
import { randomCity } from "@/lib/sky/cities";
import { fetchSkyState } from "@/lib/sky/weather";

export const dynamic = "force-dynamic";

export default async function AuthLayout({ children }: LayoutProps<"/auth">) {
  const initialState = await fetchSkyState(randomCity());

  return (
    <SkyProvider initialState={initialState}>
      <SkyVars state={initialState} />
      <main className="relative flex flex-1 items-center justify-center p-6 text-ink">
        <Sky />
        {children}
      </main>
    </SkyProvider>
  );
}
