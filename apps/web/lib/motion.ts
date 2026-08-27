import type { Transition, Variants } from "motion/react";

export const spring = {
  gentle: { type: "spring", stiffness: 120, damping: 20, mass: 0.9 },
  snappy: { type: "spring", stiffness: 380, damping: 32, mass: 0.7 },
  float: { type: "spring", stiffness: 58, damping: 18, mass: 1.2 },
  drift: { type: "spring", stiffness: 38, damping: 22, mass: 1.5 },
} satisfies Record<string, Transition>;

export const easeOutExpo = [0.22, 1, 0.36, 1] as const;

export const riseIn: Variants = {
  hidden: { opacity: 0, y: 18, filter: "blur(6px)" },
  visible: { opacity: 1, y: 0, filter: "blur(0px)" },
};

export const fadeIn: Variants = {
  hidden: { opacity: 0 },
  visible: { opacity: 1 },
};

export const scaleIn: Variants = {
  hidden: { opacity: 0, scale: 0.94 },
  visible: { opacity: 1, scale: 1 },
};

export const staggerParent = (stagger = 0.06, delay = 0): Variants => ({
  hidden: {},
  visible: { transition: { staggerChildren: stagger, delayChildren: delay } },
});

export const viewportOnce = { once: true, amount: 0.3 } as const;
