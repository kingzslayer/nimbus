"use client";

import { useCallback, useEffect, useRef, useState } from "react";

export function useCountdown(seconds: number) {
  const [remaining, setRemaining] = useState(0);
  const deadlineRef = useRef(0);

  const start = useCallback(() => {
    deadlineRef.current = Date.now() + seconds * 1000;
    setRemaining(seconds);
  }, [seconds]);

  useEffect(() => {
    if (remaining <= 0) return;
    const id = setInterval(() => {
      const left = Math.ceil((deadlineRef.current - Date.now()) / 1000);
      setRemaining(left > 0 ? left : 0);
    }, 250);
    return () => clearInterval(id);
  }, [remaining]);

  return { remaining, isActive: remaining > 0, start };
}
