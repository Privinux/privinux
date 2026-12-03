import { Form, useActionData, useNavigation } from "react-router";
import { Button } from "~/components/button";
import { Field, FormError, Input } from "~/components/field";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { toast } from "~/components/toast";
import { api } from "~/lib/api";
import { useUser } from "~/hooks/use-user";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Profile · Privinux" }];

type ActionResult = { error?: string; fields?: { email?: string } };

export async function clientAction({ request }: Route.ClientActionArgs): Promise<ActionResult> {
  const form = await request.formData();
  const get = (k: string) => String(form.get(k) ?? "").trim();
  const email = get("email");
  if (!email) return { fields: { email: "Enter your email address." } };
  if (!/^\S+@\S+\.\S+$/.test(email)) return { fields: { email: "Enter a valid email address." } };

  try {
    await api.updateProfile({ email, first_name: get("first_name"), last_name: get("last_name") });
  } catch (e) {
    return { error: e instanceof Error ? e.message : "Could not save your profile." };
  }
  toast.success("Profile saved.");
  return {};
}

export default function Profile() {
  const user = useUser();
  const result = useActionData<typeof clientAction>() as ActionResult | undefined;
  const busy = useNavigation().state !== "idle";

  return (
    <>
      <PageHeader title="Profile" description="Your account details." />

      <Panel form title="Account">
        <Form method="post" aria-busy={busy} className="flex flex-col gap-4">
          <Field label="Username" hint="Your username cannot be changed.">
            {(c) => <Input {...c} value={user.username} readOnly />}
          </Field>
          <Field label="Email" error={result?.fields?.email}>
            {(c) => <Input {...c} name="email" type="email" autoComplete="email" defaultValue={user.email} readOnly={busy} />}
          </Field>
          <Field label="First name" optional>
            {(c) => <Input {...c} name="first_name" autoComplete="given-name" defaultValue={user.first_name} readOnly={busy} />}
          </Field>
          <Field label="Last name" optional>
            {(c) => <Input {...c} name="last_name" autoComplete="family-name" defaultValue={user.last_name} readOnly={busy} />}
          </Field>
          <FormError message={result?.error} />
          <div>
            <Button type="submit" variant="primary" loading={busy} loadingLabel="Saving…" stackOnMobile>
              Save changes
            </Button>
          </div>
        </Form>
      </Panel>
    </>
  );
}
