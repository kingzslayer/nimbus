import { NimbusMark } from "@/components/brand/nimbus-mark";

export default function Loading() {
  return (
    <div className="flex flex-1 items-center justify-center p-6">
      <div className="flex items-center gap-3 text-sm text-ink-muted">
        <NimbusMark className="size-7" />
        Checking the sky
      </div>
    </div>
  );
}
