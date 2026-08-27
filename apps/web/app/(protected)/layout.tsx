import { redirect } from "next/navigation";

import { Sky } from "@/components/sky/sky";
import { SkyProvider } from "@/components/sky/sky-provider";
import { SkyVars } from "@/components/sky/sky-vars";
import { randomCity } from "@/lib/sky/cities";
import { fetchSkyState } from "@/lib/sky/weather";
import { getUser } from "@/lib/user";

export const dynamic = "force-dynamic";

export default async function ProtectedLayout({ children }: LayoutProps<"/">) {
  const user = await getUser();

  if (!user) {
    redirect("/auth/signin");
  }

  const initialState = await fetchSkyState(randomCity());

  return (
    <SkyProvider initialState={initialState}>
      <SkyVars state={initialState} />
      <div className="flex flex-1 flex-col text-ink">
        <Sky />
        {children}
      </div>
    </SkyProvider>
  );
}
