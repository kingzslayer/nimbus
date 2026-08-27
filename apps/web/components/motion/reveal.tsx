"use client";

import { motion, type HTMLMotionProps } from "motion/react";

import { riseIn, spring, viewportOnce } from "@/lib/motion";

type RevealProps = HTMLMotionProps<"div"> & {
  delay?: number;
  as?: "div" | "section" | "header" | "footer" | "li";
};

export function Reveal({
  delay = 0,
  as = "div",
  children,
  ...props
}: RevealProps) {
  const Component = motion[as] as typeof motion.div;

  return (
    <Component
      initial="hidden"
      whileInView="visible"
      viewport={viewportOnce}
      variants={riseIn}
      transition={{ ...spring.gentle, delay }}
      {...props}
    >
      {children}
    </Component>
  );
}
