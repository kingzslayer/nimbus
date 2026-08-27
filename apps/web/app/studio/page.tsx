import Link from "next/link";
import { notFound } from "next/navigation";

import { RingMeter } from "@/components/data/ring-meter";
import { Sparkline } from "@/components/data/sparkline";
import { StatTile } from "@/components/data/stat-tile";
import { TimelineStrip } from "@/components/data/timeline-strip";
import { Glass } from "@/components/surfaces/glass";
import { Button } from "@/components/ui/button";
import { DEFAULT_CITY } from "@/lib/sky/cities";
import { skyCssVars } from "@/lib/sky/css-vars";
import { SKY_CONDITIONS, SKY_PHASES, synthesizeSkyState } from "@/lib/sky/state";

export const metadata = { title: "Sky studio" };

export default function StudioPage() {
  if (process.env.NODE_ENV === "production") notFound();

  return (
    <main className="min-h-screen bg-neutral-950 px-8 py-12 text-neutral-100">
      <header className="mb-10">
        <h1 className="text-2xl font-medium tracking-tight">Sky studio</h1>
        <p className="mt-2 text-sm text-neutral-400">
          Every phase × condition the palette can resolve. Click a tile to open the landing page pinned to
          that sky with the live WebGL renderer.
        </p>
      </header>

      <section className="mb-16">
        <h2 className="mb-4 text-xs tracking-[0.2em] text-neutral-500 uppercase">
          {SKY_PHASES.length} phases × {SKY_CONDITIONS.length} conditions
        </h2>

        <div className="overflow-x-auto">
          <table className="w-full border-separate border-spacing-1">
            <thead>
              <tr>
                <th className="w-20" />
                {SKY_CONDITIONS.map((condition) => (
                  <th key={condition} className="pb-2 text-left text-[0.65rem] text-neutral-500">
                    {condition}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {SKY_PHASES.map((phase) => (
                <tr key={phase}>
                  <th className="pr-3 text-right align-middle text-[0.65rem] font-normal text-neutral-500">
                    {phase}
                  </th>
                  {SKY_CONDITIONS.map((condition) => {
                    const state = synthesizeSkyState(phase, condition, DEFAULT_CITY);
                    const vars = skyCssVars(state);

                    return (
                      <td key={condition}>
                        <Link
                          href={`/?sky=${condition}&sky_phase=${phase}`}
                          style={vars}
                          className="bg-sky-gradient relative flex h-20 w-full min-w-24 items-end overflow-hidden rounded-lg ring-1 ring-white/10 transition-transform hover:scale-105"
                        >
                          <span className="bg-sky-glow absolute inset-0" />
                          <span
                            className="glass-surface relative m-1.5 rounded-md border px-1.5 py-0.5 text-[0.6rem]"
                            style={{ color: vars["--sky-ink"] }}
                          >
                            Aa
                          </span>
                        </Link>
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section
        style={skyCssVars(synthesizeSkyState("dusk", "rain", DEFAULT_CITY))}
        className="bg-sky-gradient rounded-3xl p-10 text-ink"
      >
        <h2 className="mb-6 text-xs tracking-[0.2em] uppercase opacity-60">Components on a dusk sky</h2>

        <div className="grid gap-5 lg:grid-cols-3">
          <Glass variant="card" className="p-6">
            <StatTile label="Spent today" value={2140} prefix="₹" delta={-12} />
            <div className="mt-4 text-sky-300">
              <Sparkline values={[820, 1140, 640, 1580, 980, 1320, 760, 1460]} height={56} />
            </div>
          </Glass>

          <Glass variant="card" className="flex items-center justify-center p-6">
            <RingMeter
              rings={[
                { label: "Move", value: 0.82, color: "rgb(52 211 153)" },
                { label: "Exercise", value: 0.64, color: "rgb(56 189 248)" },
                { label: "Stand", value: 0.91, color: "rgb(196 181 253)" },
              ]}
            />
          </Glass>

          <Glass variant="card" className="p-6">
            <TimelineStrip
              blocks={[
                { label: "Run", start: 6.5, end: 7.5, tone: "exercise" },
                { label: "Standup", start: 9.5, end: 10, tone: "meeting" },
                { label: "Focus", start: 10.5, end: 13, tone: "focus" },
              ]}
            />
          </Glass>
        </div>

        <div className="mt-6 flex flex-wrap items-center gap-3">
          <Button size="lg" className="h-11 rounded-full px-6">
            Primary
          </Button>
          <Button size="lg" variant="ghost" className="h-11 rounded-full px-6 text-ink hover:bg-white/15">
            Ghost
          </Button>
          <Glass variant="chip">
            <span className="text-sm">Glass chip</span>
          </Glass>
          <Glass variant="inset" className="px-4 py-2">
            <span className="tabular text-sm">1,234.56</span>
          </Glass>
        </div>
      </section>
    </main>
  );
}
