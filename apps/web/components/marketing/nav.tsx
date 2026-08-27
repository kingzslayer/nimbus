"use client";

import Link from "next/link";
import { motion, useMotionValueEvent, useScroll } from "motion/react";
import { useState } from "react";

import { NimbusMark } from "@/components/brand/nimbus-mark";
import { Button } from "@/components/ui/button";
import { easeOutExpo } from "@/lib/motion";
import { cn } from "@/lib/utils";

const LINKS = [
  { href: "#trackers", label: "Trackers" },
  { href: "#day", label: "A day" },
];

export function Nav() {
  const { scrollY } = useScroll();
  const [condensed, setCondensed] = useState(false);

  useMotionValueEvent(scrollY, "change", (value) => setCondensed(value > 24));

  return (
    <motion.header
      initial={{ y: -28, opacity: 0 }}
      animate={{ y: 0, opacity: 1 }}
      transition={{ duration: 0.8, delay: 0.2, ease: easeOutExpo }}
      className="fixed inset-x-0 top-0 z-40 flex justify-center px-4 pt-4"
    >
      <nav
        className={cn(
          "flex w-full max-w-3xl items-center gap-2 rounded-full border px-2 py-2 text-ink",
          "transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)]",
          condensed ? "glass-surface" : "border-transparent bg-transparent shadow-none backdrop-blur-none",
        )}
      >
        <Link href="/" className="flex items-center gap-2 rounded-full px-3 py-1.5">
          <NimbusMark className="size-6" />
          <span className="text-[0.95rem] font-medium tracking-tight">Nimbus</span>
        </Link>

        <div className="ml-2 hidden items-center gap-1 sm:flex">
          {LINKS.map((link) => (
            <Link
              key={link.href}
              href={link.href}
              className="rounded-full px-3 py-1.5 text-sm text-ink-muted transition-colors hover:text-ink"
            >
              {link.label}
            </Link>
          ))}
        </div>

        <Button
          render={<Link href="/auth/signin" />}
          nativeButton={false}
          size="sm"
          variant="ghost"
          className="ml-auto rounded-full px-4 text-ink hover:bg-white/15"
        >
          Sign in
        </Button>
      </nav>
    </motion.header>
  );
}
