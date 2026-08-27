import { Cta } from "@/components/marketing/cta";
import { DayScroller } from "@/components/marketing/day-scroller";
import { Footer } from "@/components/marketing/footer";
import { Hero } from "@/components/marketing/hero";
import { Nav } from "@/components/marketing/nav";
import { TrackerCards } from "@/components/marketing/tracker-cards";

export default function LandingPage() {
  const seed = Math.floor(Math.random() * 1_000_000);

  return (
    <>
      <Nav />
      <main className="relative flex flex-1 flex-col">
        <Hero seed={seed} />
        <TrackerCards />
        <DayScroller />
        <Cta />
      </main>
      <Footer />
    </>
  );
}
