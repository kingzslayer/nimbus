import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";

const glassVariants = cva("glass-surface relative overflow-hidden border", {
  variants: {
    variant: {
      panel: "rounded-[2.25rem]",
      card: "rounded-[2rem]",
      chip: "rounded-full px-4 py-2",
      bar: "rounded-full px-2 py-2",
      inset: "rounded-2xl",
    },
    elevation: {
      flat: "shadow-none",
      raised: "",
      floating: "shadow-[0_1px_2px_rgb(0_0_0/0.10),0_40px_90px_-24px_rgb(0_0_0/0.45)]",
    },
  },
  defaultVariants: { variant: "card", elevation: "raised" },
});

type GlassProps = React.ComponentProps<"div"> &
  VariantProps<typeof glassVariants> & {
    sheen?: boolean;
  };

function Glass({ className, variant, elevation, sheen = true, children, ...props }: GlassProps) {
  return (
    <div data-slot="glass" className={cn(glassVariants({ variant, elevation }), className)} {...props}>
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0"
        style={{ backgroundColor: "var(--glass-tint)" }}
      />
      {sheen ? (
        <>
          <div
            aria-hidden
            className="pointer-events-none absolute inset-0"
            style={{
              backgroundImage:
                "radial-gradient(120% 80% at 0% 0%, var(--glass-sheen), transparent 58%)",
            }}
          />
          <div
            aria-hidden
            className="pointer-events-none absolute inset-x-6 top-0 h-px"
            style={{
              backgroundImage:
                "linear-gradient(to right, transparent, var(--glass-border), transparent)",
            }}
          />
        </>
      ) : null}
      <div className="relative">{children}</div>
    </div>
  );
}

export { Glass, glassVariants };
