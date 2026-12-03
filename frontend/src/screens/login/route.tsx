import { useEffect, useRef } from "react";
import { Form, redirect, useActionData, useNavigation } from "react-router";
import { Button } from "~/components/button";
import { Field, FormError, Input } from "~/components/field";
import { api, ApiError } from "~/lib/api";
import { redirectIfSignedIn } from "~/lib/session";
import { AuthFrame } from "~/components/auth-frame";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Sign in · Privinux" }];

export function clientLoader({ request }: Route.ClientLoaderArgs) {
  return redirectIfSignedIn(request);
}

type ActionResult = { error?: string; fields?: { username?: string; password?: string } };

export async function clientAction({ request }: Route.ClientActionArgs): Promise<ActionResult | Response> {
  const form = await request.formData();
  const username = String(form.get("username") ?? "").trim();
  const password = String(form.get("password") ?? "");

  const fields: NonNullable<ActionResult["fields"]> = {};
  if (!username) fields.username = "Enter your username.";
  if (!password) fields.password = "Enter your password.";
  if (fields.username || fields.password) return { fields };

  try {
    await api.login(username, password);
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) return { error: "Username or password is incorrect." };
    return { error: e instanceof Error ? e.message : "Could not sign in." };
  }
  return redirect("/overview");
}

export default function Login() {
  const result = useActionData<typeof clientAction>() as ActionResult | undefined;
  const busy = useNavigation().state !== "idle";
  const username = useRef<HTMLInputElement>(null);
  const password = useRef<HTMLInputElement>(null);

  // Move focus to the first field that needs attention.
  useEffect(() => {
    if (result?.fields?.password && !result.fields.username) password.current?.focus();
    else if (result) username.current?.focus();
  }, [result]);

  return (
    <AuthFrame title="Sign in" altText="No account yet?" altLabel="Create an account" altTo="/register">
      <Form method="post" aria-busy={busy} className="flex flex-col gap-4">
        <Field label="Username" error={result?.fields?.username}>
          {(c) => <Input {...c} ref={username} name="username" autoComplete="username" autoFocus autoCapitalize="none" spellCheck={false} />}
        </Field>
        <Field label="Password" error={result?.fields?.password}>
          {(c) => <Input {...c} ref={password} name="password" type="password" autoComplete="current-password" />}
        </Field>
        <FormError message={result?.error} />
        <Button type="submit" variant="primary" loading={busy} loadingLabel="Signing in…" className="w-full sm:w-auto">
          Sign in
        </Button>
      </Form>
    </AuthFrame>
  );
}
