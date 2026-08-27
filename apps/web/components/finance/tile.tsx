import type { Icon } from "@phosphor-icons/react";

import { Glass } from "@/components/surfaces/glass";
import { cn } from "@/lib/utils";

export function Tile({
  icon: IconGlyph,
  label,
  headline,
  body,
  footer,
  tint,
  className,
  children,
}: {
  icon: Icon;
  label: string;
  headline?: string;
  body?: string;
  footer?: React.ReactNode;
  tint?: string;
  className?: string;
  children?: React.ReactNode;
}) {
  return (
    <Glass variant="card" className={cn("h-full", className)}>
      <div className="flex h-full flex-col gap-4 p-5 sm:p-6">
        <span
          className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-white/12"
          style={tint ? { color: tint } : undefined}
        >
          <IconGlyph className="size-4" />
        </span>

        <div className="flex flex-col gap-1">
          <span className="text-[0.7rem] tracking-[0.16em] text-ink-muted uppercase">
            {label}
          </span>
          {headline ? (
            <h3 className="text-lg leading-snug font-medium tracking-tight text-balance">
              {headline}
            </h3>
          ) : null}
          {body ? (
            <p className="text-[0.8rem] leading-relaxed text-ink-muted">
              {body}
            </p>
          ) : null}
        </div>

        {children ? <div className="mt-auto pt-2">{children}</div> : null}

        {footer ? (
          <div className="flex items-center justify-between gap-3 border-t border-white/10 pt-3 text-xs text-ink-muted">
            {footer}
          </div>
        ) : null}
      </div>
    </Glass>
  );
}

export function Inset({
  className,
  children,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <Glass variant="inset" sheen={false}>
      <div className={cn("flex flex-col gap-1 p-3.5", className)}>
        {children}
      </div>
    </Glass>
  );
}
