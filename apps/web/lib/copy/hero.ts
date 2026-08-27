import type { SkyCondition, SkyState } from "@/lib/sky/state";

export type HeroCopy = {
  h1: string;
  sub: string;
  cta: string;
};

const NIGHT_COPY: HeroCopy[] = [
  {
    h1: "The day is done. Nimbus isn't.",
    sub: "While you sleep she squares the numbers, closes the rings, and lays tomorrow out.",
    cta: "Sign in",
  },
  {
    h1: "Everything today, already filed.",
    sub: "What you spent, what you did, where the hours went — without you logging a thing.",
    cta: "See your day",
  },
];

const COPY_BANK: Record<SkyCondition, HeroCopy[]> = {
  clear: [
    {
      h1: "Your life has a forecast.",
      sub: "Nimbus tracks what you spend, how you move, and where your hours go — then shows you the pattern before it turns into weather.",
      cta: "Check the forecast",
    },
    {
      h1: "Clear skies. Clear books.",
      sub: "Money, health and hours in one place, already up to date, waiting for the question.",
      cta: "Get started",
    },
    {
      h1: "Nothing in the way today.",
      sub: "Spending logged, workouts counted, calendar held. Ask Nimbus anything about any of it.",
      cta: "Start tracking",
    },
  ],
  partly: [
    {
      h1: "Some days are clear. Some aren't.",
      sub: "Nimbus watches your money, your body and your hours — and tells you which kind is coming.",
      cta: "Begin",
    },
    {
      h1: "Mostly clear, mostly on track.",
      sub: "Three trackers, one place, and not a single spreadsheet between them.",
      cta: "Get started",
    },
  ],
  cloudy: [
    {
      h1: "Hard to read the day?",
      sub: "Nimbus already has. Spending, health and hours, summed up before you think to ask.",
      cta: "Show me",
    },
    {
      h1: "Some days are clear. Some aren't.",
      sub: "Either way she is counting — what left your account, what your body did, where the time went.",
      cta: "Begin",
    },
  ],
  overcast: [
    {
      h1: "Grey out there. Clear in here.",
      sub: "Your spending, your health and your calendar, held together and handed back the moment you ask.",
      cta: "Come inside",
    },
    {
      h1: "The sky is undecided. Your numbers aren't.",
      sub: "Nimbus keeps the three things you never remember to write down.",
      cta: "Get started",
    },
  ],
  fog: [
    {
      h1: "Can't see the month? She can.",
      sub: "Nimbus holds the whole picture — what you spent, what you did, where the time actually went.",
      cta: "Clear it up",
    },
    {
      h1: "Visibility low. Clarity high.",
      sub: "Money, movement and hours, sharpened into something you can answer questions with.",
      cta: "Show me",
    },
  ],
  drizzle: [
    {
      h1: "A good day to check the numbers.",
      sub: "Nimbus kept every one of them — spending, workouts, hours — while you weren't looking.",
      cta: "Take a look",
    },
    {
      h1: "Light rain. Heavy bookkeeping.",
      sub: "Except you do none of it. She tracks the money, the movement and the meetings.",
      cta: "Get started",
    },
  ],
  rain: [
    {
      h1: "Rain outside. Order inside.",
      sub: "Nimbus keeps your spending, your workouts and your calendar dry, sorted, and one question away.",
      cta: "Come in",
    },
    {
      h1: "Stay in. She's got the day.",
      sub: "Every rupee, every rep, every hour — already counted by the time you look.",
      cta: "Sign in",
    },
  ],
  thunder: [
    {
      h1: "Every storm leaves a receipt.",
      sub: "Nimbus keeps them — along with your workouts, your hours, and whatever is coming next.",
      cta: "Weather it",
    },
    {
      h1: "Loud out there. Quiet in here.",
      sub: "Spending, health and schedule, held steady while the rest of it carries on.",
      cta: "Get started",
    },
  ],
  snow: [
    {
      h1: "Everything's covered.",
      sub: "Spending, health, hours — counted, kept warm, and waiting for you.",
      cta: "Step inside",
    },
    {
      h1: "The world went quiet. The tracking didn't.",
      sub: "Nimbus holds your money, your movement and your meetings through all of it.",
      cta: "Sign in",
    },
  ],
};

export const TRACKER_COPY = [
  {
    id: "spending",
    label: "Spending",
    headline: "Where it actually went.",
    body: "Every transaction sorted, totalled and explained. No receipts to keep, no categories to argue with.",
  },
  {
    id: "health",
    label: "Health",
    headline: "What your body did today.",
    body: "Workouts, steps, sleep and the days you skipped. Counted honestly, without the guilt trip.",
  },
  {
    id: "time",
    label: "Time",
    headline: "Every hour, accounted for.",
    body: "Meetings, focus blocks, exercise, the gaps in between. Your day as it happened, not as you planned it.",
  },
] as const;

function hashSeed(value: string): number {
  let hash = 2166136261;
  for (let i = 0; i < value.length; i++) {
    hash ^= value.charCodeAt(i);
    hash = Math.imul(hash, 16777619);
  }
  return Math.abs(hash);
}

export function pickHeroCopy(state: SkyState, seed: number): HeroCopy {
  const nightish = state.phase === "night" || state.phase === "dusk";
  const calm = state.condition === "clear" || state.condition === "partly";
  const pool = nightish && calm ? NIGHT_COPY : COPY_BANK[state.condition];
  const offset = hashSeed(`${state.place.name}:${state.condition}`) + seed;

  return pool[offset % pool.length];
}
