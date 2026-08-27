"use client";

import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRightIcon, SpinnerIcon, UserIcon } from "@phosphor-icons/react";

import { Words } from "@/components/motion/words";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup } from "@/components/ui/field";
import { toast } from "@/components/ui/toast";
import { nameSchema, saveName, type NameValues } from "@/lib/auth";

export function NameForm() {
  const router = useRouter();

  const form = useForm<NameValues>({
    resolver: zodResolver(nameSchema),
    defaultValues: { name: "" },
  });

  const pending = form.formState.isSubmitting;
  const invalid = !!form.formState.errors.name;

  async function onSubmit(values: NameValues) {
    try {
      await saveName(values.name);
      router.replace("/home");
      router.refresh();
    } catch (error) {
      const message = (error as Error).message;
      form.setError("name", { message });
      toast.add({ type: "error", title: "No luck — try again", description: message });
    }
  }

  return (
    <form onSubmit={form.handleSubmit(onSubmit)} className="w-full">
      <FieldGroup>
        <div className="flex flex-col gap-3 text-center">
          <h1 className="text-4xl font-medium tracking-tight text-balance">
            <Words text="What should I call you?" />
          </h1>
          <p className="animate-rise text-sm text-balance text-muted-foreground" style={{ animationDelay: "140ms" }}>
            Everything else is already saved. This is the only blank left.
          </p>
        </div>

        <div className="animate-rise" style={{ animationDelay: "220ms" }}>
          <Field data-invalid={invalid}>
            <div
              data-invalid={invalid}
              className="group flex h-14 w-full items-center gap-3 rounded-full border border-white/50 bg-white/35 px-5 backdrop-blur-md transition-colors focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/25 data-[invalid=true]:border-destructive data-[invalid=true]:ring-3 data-[invalid=true]:ring-destructive/20 dark:border-white/[0.12] dark:bg-white/[0.06]"
            >
              <UserIcon className="size-5 shrink-0 text-muted-foreground" />
              <input
                id="name"
                type="text"
                autoComplete="name"
                placeholder="The name you go by"
                aria-label="Name"
                aria-invalid={invalid}
                disabled={pending}
                autoFocus
                className="h-full min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50"
                {...form.register("name")}
              />
            </div>
            <FieldError className="px-5">{form.formState.errors.name?.message}</FieldError>
          </Field>
        </div>

        <div className="animate-rise" style={{ animationDelay: "280ms" }}>
          <Button type="submit" size="lg" className="group w-full" disabled={pending}>
            {pending && <SpinnerIcon data-icon="inline-start" className="animate-spin" />}
            {pending ? "Getting it down" : "That's me"}
            {!pending && (
              <ArrowRightIcon
                data-icon="inline-end"
                className="transition-transform duration-200 group-hover:translate-x-0.5"
              />
            )}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
