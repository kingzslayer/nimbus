"use client";

import { motion } from "motion/react";

import { spring, staggerParent, viewportOnce } from "@/lib/motion";
import { cn } from "@/lib/utils";

const wordVariants = {
  hidden: { opacity: 0, y: "0.4em", filter: "blur(8px)" },
  visible: { opacity: 1, y: "0em", filter: "blur(0px)" },
};

export function Words({
  text,
  className,
  gap = 0.045,
  delay = 0,
}: {
  text: string;
  className?: string;
  gap?: number;
  delay?: number;
}) {
  return (
    <motion.span
      initial="hidden"
      whileInView="visible"
      viewport={viewportOnce}
      variants={staggerParent(gap, delay)}
      className={cn("inline-block", className)}
    >
      {text.split(" ").map((word, index) => (
        <span key={`${word}-${index}`} className="inline-block overflow-hidden align-bottom">
          <motion.span variants={wordVariants} transition={spring.gentle} className="inline-block">
            {word}
            {index < text.split(" ").length - 1 ? " " : ""}
          </motion.span>
        </span>
      ))}
    </motion.span>
  );
}
