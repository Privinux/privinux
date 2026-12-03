import { useEffect, useRef } from "react";
import { Form, useActionData, useNavigation } from "react-router";
import { Badge } from "~/components/badge";
import { Button } from "~/components/button";
import { Field, FormError, Input } from "~/components/field";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { toast } from "~/components/toast";
import { api, ApiError } from "~/lib/api";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Roles · Privinux" }];

type ActionResult = { error?: string; fields?: { name?: string }; created?: string };

export async function clientAction({ request }: Route.ClientActionArgs): Promise<ActionResult> {
  const form = await request.formData();
  const name = String(form.get("name") ?? "").trim();
  const description = String(form.get("description") ?? "").trim();
  if (!name) return { fields: { name: "Enter a role name." } };

  try {
    await api.createRole(name, description);
  } catch (e) {
    if (e instanceof ApiError && e.forbidden) {
      return { error: "You do not have permission to create roles. Ask an administrator to give you the admin role." };
    }
    return { error: e instanceof Error ? e.message : "Could not create the role." };
  }
  toast.success(`Role "${name}" created.`);
  return { created: name };
}

export default function Roles() {
  const result = useActionData<typeof clientAction>() as ActionResult | undefined;
  const busy = useNavigation().state !== "idle";
  const form = useRef<HTMLFormElement>(null);
  const name = useRef<HTMLInputElement>(null);

  // After a role is created, clear the form and return focus to its name.
  useEffect(() => {
    if (result?.created) {
      form.current?.reset();
      name.current?.focus();
    } else if (result?.fields?.name) {
      name.current?.focus();
    }
  }, [result]);

  return (
    <>
      <PageHeader title="Roles" description="Create roles for your organization." />

      <div className="flex flex-col gap-6">
        <Panel form title="Create role">
          <Form method="post" ref={form} aria-busy={busy} className="flex flex-col gap-4">
            <Field label="Role name" hint="For example: admin, developer" error={result?.fields?.name}>
              {(c) => <Input {...c} ref={name} name="name" autoCapitalize="none" spellCheck={false} readOnly={busy} />}
            </Field>
            <Field label="Description" optional>
              {(c) => <Input {...c} name="description" readOnly={busy} />}
            </Field>
            <FormError message={result?.error} />
            <div>
              <Button type="submit" variant="primary" loading={busy} loadingLabel="Creating…" stackOnMobile>
                Create role
              </Button>
            </div>
          </Form>
        </Panel>

        <Panel title="Existing roles" trailing={<Badge>Not available yet</Badge>}>
          <p className="max-w-prose text-ink-muted">Listing roles needs an API that does not exist yet. Roles you create are saved.</p>
        </Panel>
      </div>
    </>
  );
}
