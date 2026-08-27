import Link from "next/link";
import { ArrowLeftIcon } from "@phosphor-icons/react/dist/ssr";

import { StandaloneSky } from "@/components/sky/standalone-sky";
import { Glass } from "@/components/surfaces/glass";
import { Button } from "@/components/ui/button";

export default function NotFound() {
  return (
    <StandaloneSky phase="dusk" condition="fog">
      <Glass variant="panel" elevation="floating" className="animate-rise w-full max-w-md p-10 text-center">
        <p className="tabular text-sm text-ink-muted">404</p>
        <h1 className="mt-3 text-3xl font-medium tracking-tight text-balance">
          Nimbus remembers everything except this page.
        </h1>
        <p className="mt-4 text-sm leading-relaxed text-ink-muted">
          It was never here, or it moved on. Either way, nothing of yours was lost.
        </p>
        <Button
          render={<Link href="/" />}
          nativeButton={false}
          size="lg"
          className="group mt-8 h-11 rounded-full px-6"
        >
          <ArrowLeftIcon
            data-icon="inline-start"
            className="transition-transform duration-300 group-hover:-translate-x-1"
          />
          Back to clearer skies
        </Button>
      </Glass>
    </StandaloneSky>
  );
}
