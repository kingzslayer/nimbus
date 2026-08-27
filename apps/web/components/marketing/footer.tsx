import Link from "next/link";

export function Footer() {
  return (
    <footer className="px-6 pb-10">
      <div className="mx-auto flex w-full max-w-6xl flex-col items-center justify-between gap-4 border-t border-white/12 pt-8 text-sm text-ink-muted sm:flex-row">
        <span>Nimbus — a personal agent for money, body and hours.</span>
        <div className="flex items-center gap-5">
          <Link href="/auth/signin" className="transition-colors hover:text-ink">
            Sign in
          </Link>
          <span className="opacity-60">Weather by Open-Meteo</span>
        </div>
      </div>
    </footer>
  );
}
