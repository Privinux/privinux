import { Form, redirect, useActionData, useNavigation } from "react-router";
import { Button } from "~/components/button";
import { Field, FormError, Input } from "~/components/field";
import { toast } from "~/components/toast";
import { api } from "~/lib/api";
import { redirectIfSignedIn } from "~/lib/session";
import { AuthFrame } from "~/components/auth-frame";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Create an account · Privinux" }];

export function clientLoader({ request }: Route.ClientLoaderArgs) {
  return redirectIfSignedIn(request);
}

type Fields = { username?: string; email?: string; password?: string };
type ActionResult = { error?: string; fields?: Fields };

export async function clientAction({ request }: Route.ClientActionArgs): Promise<ActionResult | Response> {
  const form = await request.formData();
  const get = (k: string) => String(form.get(k) ?? "").trim();
  const username = get("username");
  const email = get("email");
  const password = String(form.get("password") ?? "");

  const fields: Fields = {};
  if (!username) fields.username = "Enter a username.";
  if (!email) fields.email = "Enter your email address.";
  else if (!/^\S+@\S+\.\S+$/.test(email)) fields.email = "Enter a valid email address.";
  if (!password) fields.password = "Enter a password.";
  if (Object.keys(fields).length) return { fields };

  try {
    await api.register({ username, email, password, first_name: get("first_name"), last_name: get("last_name") });
  } catch (e) {
    return { error: e instanceof Error ? e.message : "Could not create the account." };
  }
  toast.success("Account created. Sign in.");
  return redirect("/login");
}

export default function Register() {
  const result = useActionData<typeof clientAction>() as ActionResult | undefined;
  const busy = useNavigation().state !== "idle";

  return (
    <AuthFrame title="Create an account" altText="Already have an account?" altLabel="Sign in" altTo="/login">
      <Form method="post" aria-busy={busy} className="flex flex-col gap-4">
        <Field label="Username" error={result?.fields?.username}>
          {(c) => <Input {...c} name="username" autoComplete="username" autoFocus autoCapitalize="none" spellCheck={false} />}
        </Field>
        <Field label="Email" error={result?.fields?.email}>
          {(c) => <Input {...c} name="email" type="email" autoComplete="email" />}
        </Field>
        <Field label="Password" error={result?.fields?.password}>
          {(c) => <Input {...c} name="password" type="password" autoComplete="new-password" />}
        </Field>
        <Field label="First name" optional>
          {(c) => <Input {...c} name="first_name" autoComplete="given-name" />}
        </Field>
        <Field label="Last name" optional>
          {(c) => <Input {...c} name="last_name" autoComplete="family-name" />}
        </Field>
        <FormError message={result?.error} />
        <Button type="submit" variant="primary" loading={busy} loadingLabel="Creating account…" className="w-full sm:w-auto">
          Create account
        </Button>
      </Form>
    </AuthFrame>
  );
}
