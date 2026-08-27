"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowLeftIcon, ArrowRightIcon, EnvelopeSimpleIcon, GoogleLogoIcon, SpinnerIcon } from "@phosphor-icons/react";

import { Words } from "@/components/motion/words";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup } from "@/components/ui/field";
import { InputOTP, InputOTPGroup, InputOTPSlot } from "@/components/ui/input-otp";
import { toast } from "@/components/ui/toast";
import { useCountdown } from "@/hooks/use-countdown";
import {
  OTP_LENGTH,
  RESEND_COOLDOWN_SECONDS,
  createSession,
  emailSchema,
  otpSchema,
  sendOtp,
  signInWithGoogle,
  verifyOtp,
  type EmailValues,
  type OtpValues,
} from "@/lib/auth";

function Stagger({ index, children }: { index: number; children: React.ReactNode }) {
  return (
    <div className="animate-rise" style={{ animationDelay: `${160 + index * 60}ms` }}>
      {children}
    </div>
  );
}

export function SignInForm() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [googlePending, setGooglePending] = useState(false);
  const { remaining, isActive, start } = useCountdown(RESEND_COOLDOWN_SECONDS);

  const emailForm = useForm<EmailValues>({
    resolver: zodResolver(emailSchema),
    defaultValues: { email: "" },
  });

  const otpForm = useForm<OtpValues>({
    resolver: zodResolver(otpSchema),
    defaultValues: { code: "" },
  });

  useEffect(() => {
    const onPageShow = () => setGooglePending(false);
    window.addEventListener("pageshow", onPageShow);
    return () => window.removeEventListener("pageshow", onPageShow);
  }, []);

  async function onEmailSubmit(values: EmailValues) {
    try {
      await sendOtp(values.email);
      setEmail(values.email);
      start();
      toast.add({ type: "success", title: "On its way", description: `Six digits headed to ${values.email}.` });
    } catch (error) {
      const message = (error as Error).message;
      emailForm.setError("email", { message });
      toast.add({ type: "error", title: "No luck — try again", description: message });
    }
  }

  async function onOtpSubmit(values: OtpValues) {
    try {
      const token = await verifyOtp(email, values.code);
      await createSession(token);
      router.replace("/home");
    } catch (error) {
      const message = (error as Error).message;
      otpForm.setError("code", { message });
      toast.add({ type: "error", title: "No luck — try again", description: message });
    }
  }

  async function onResend() {
    otpForm.clearErrors();
    try {
      await sendOtp(email);
      otpForm.setValue("code", "");
      start();
      toast.add({ type: "success", title: "On its way", description: "A fresh code is on the way." });
    } catch (error) {
      const message = (error as Error).message;
      otpForm.setError("code", { message });
      toast.add({ type: "error", title: "No luck — try again", description: message });
    }
  }

  function onGoogle() {
    setGooglePending(true);
    try {
      signInWithGoogle();
    } catch (error) {
      setGooglePending(false);
      toast.add({ type: "error", title: "No luck — try again", description: (error as Error).message });
    }
  }

  function onChangeEmail() {
    const previous = email;
    setEmail("");
    otpForm.reset();
    emailForm.reset({ email: previous });
  }

  if (email) {
    const code = otpForm.watch("code");
    const pending = otpForm.formState.isSubmitting;
    const invalid = !!otpForm.formState.errors.code;

    return (
      <form key="otp" onSubmit={otpForm.handleSubmit(onOtpSubmit)} className="w-full">
        <FieldGroup>
          <div className="flex flex-col gap-3 text-center">
            <h1 className="text-3xl font-medium tracking-tight text-balance">
              <Words text="One code, then you're in." />
            </h1>
            <p className="animate-rise text-sm text-balance text-muted-foreground" style={{ animationDelay: "140ms" }}>
              Sent to <span className="font-medium text-foreground">{email}</span> — it&apos;s good for the next 10 minutes.
            </p>
          </div>

          <Stagger index={0}>
            <Field data-invalid={invalid} className="items-center">
              <InputOTP
                id="code"
                aria-label="Verification code"
                maxLength={OTP_LENGTH}
                value={code}
                disabled={pending}
                autoFocus
                containerClassName="justify-center"
                onChange={(value) => {
                  otpForm.clearErrors("code");
                  otpForm.setValue("code", value);
                }}
                onComplete={() => otpForm.handleSubmit(onOtpSubmit)()}
              >
                <InputOTPGroup className="gap-2">
                  {Array.from({ length: OTP_LENGTH }, (_, index) => (
                    <InputOTPSlot
                      key={index}
                      index={index}
                      aria-invalid={invalid}
                      className="size-12 rounded-2xl border border-white/50 bg-white/35 text-lg backdrop-blur-md transition-colors first:rounded-l-2xl last:rounded-r-2xl dark:border-white/[0.12] dark:bg-white/[0.06]"
                    />
                  ))}
                </InputOTPGroup>
              </InputOTP>
              <FieldError className="text-center">{otpForm.formState.errors.code?.message}</FieldError>
            </Field>
          </Stagger>

          <Stagger index={1}>
            <Button type="submit" size="lg" className="group w-full" disabled={pending || code.length !== OTP_LENGTH}>
              {pending && <SpinnerIcon data-icon="inline-start" className="animate-spin" />}
              {pending ? "Letting you in" : "Let me in"}
              {!pending && (
                <ArrowRightIcon
                  data-icon="inline-end"
                  className="transition-transform duration-200 group-hover:translate-x-0.5"
                />
              )}
            </Button>
          </Stagger>

          <Stagger index={2}>
            <div className="flex flex-col items-center gap-1">
              <Button type="button" variant="ghost" size="sm" onClick={onResend} disabled={isActive || pending}>
                {isActive ? `Another in ${remaining}s` : "Send another"}
              </Button>
              <Button type="button" variant="link" size="sm" onClick={onChangeEmail} disabled={pending}>
                <ArrowLeftIcon data-icon="inline-start" />
                Not my email
              </Button>
            </div>
          </Stagger>
        </FieldGroup>
      </form>
    );
  }

  const pending = emailForm.formState.isSubmitting;
  const busy = pending || googlePending;
  const emailInvalid = !!emailForm.formState.errors.email;

  return (
    <form key="email" onSubmit={emailForm.handleSubmit(onEmailSubmit)} className="w-full">
      <FieldGroup>
        <div className="flex flex-col gap-3 text-center">
          <h1 className="text-4xl font-medium tracking-tight text-balance">
            <Words text="Nimbus remembers." />
          </h1>
          <p className="animate-rise text-sm text-balance text-muted-foreground" style={{ animationDelay: "140ms" }}>
            Your details, your days, your context — all of it waiting behind one code.
          </p>
        </div>

        <Stagger index={0}>
          <Field data-invalid={emailInvalid}>
            <div
              data-invalid={emailInvalid}
              className="group flex h-14 w-full items-center gap-3 rounded-full border border-white/50 bg-white/35 pr-1.5 pl-5 backdrop-blur-md transition-colors focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/25 data-[invalid=true]:border-destructive data-[invalid=true]:ring-3 data-[invalid=true]:ring-destructive/20 dark:border-white/[0.12] dark:bg-white/[0.06]"
            >
              <EnvelopeSimpleIcon className="size-5 shrink-0 text-muted-foreground" />
              <input
                id="email"
                type="email"
                inputMode="email"
                autoComplete="email"
                placeholder="you@example.com"
                aria-label="Email"
                aria-invalid={emailInvalid}
                disabled={busy}
                className="h-full min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50"
                {...emailForm.register("email")}
              />
              <Button
                type="submit"
                size="icon-lg"
                aria-label="Send my code"
                className="group/send size-11 shrink-0 rounded-full"
                disabled={busy}
              >
                {pending ? (
                  <SpinnerIcon className="animate-spin" />
                ) : (
                  <ArrowRightIcon className="transition-transform duration-200 group-hover/send:translate-x-0.5" />
                )}
              </Button>
            </div>
            <FieldError className="px-5">{emailForm.formState.errors.email?.message}</FieldError>
          </Field>
        </Stagger>

        <Stagger index={1}>
          <div className="flex items-center gap-3 text-xs text-muted-foreground">
            <span className="h-px flex-1 bg-border" />
            or
            <span className="h-px flex-1 bg-border" />
          </div>
        </Stagger>

        <Stagger index={2}>
          <Button
            type="button"
            variant="outline"
            size="lg"
            className="h-12 w-full rounded-full border-white/50 bg-white/35 backdrop-blur-md hover:bg-white/50 dark:border-white/[0.12] dark:bg-white/[0.06] dark:hover:bg-white/[0.1]"
            onClick={onGoogle}
            disabled={busy}
          >
            {googlePending ? (
              <SpinnerIcon data-icon="inline-start" className="animate-spin" />
            ) : (
              <GoogleLogoIcon data-icon="inline-start" weight="bold" />
            )}
            {googlePending ? "Redirecting" : "Continue with Google"}
          </Button>
        </Stagger>
      </FieldGroup>
    </form>
  );
}
