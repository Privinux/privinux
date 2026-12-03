import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { consoleNav, navFor } from "./nav.ts";

const links = (admin: boolean) => navFor(admin).flatMap((group) => group.items.map((item) => item.to));

describe("navFor", () => {
  it("shows the Administration section to an admin", () => {
    const groups = navFor(true).map((g) => g.label);
    assert.deepEqual(groups, ["My access", "Administration"]);
    assert.deepEqual(
      navFor(true)
        .find((g) => g.label === "Administration")
        ?.items.map((i) => i.to),
      ["/admin/users", "/admin/roles", "/admin/audit"],
    );
  });

  it("hides the Administration section from everyone else", () => {
    assert.deepEqual(
      navFor(false).map((g) => g.label),
      ["My access"],
    );
  });

  it("never links a non-admin to an /admin page", () => {
    assert.equal(
      links(false).some((to) => to.startsWith("/admin")),
      false,
    );
  });

  it("keeps every personal page for a non-admin", () => {
    assert.deepEqual(links(false), ["/overview", "/ssh", "/mfa", "/profile", "/activity"]);
  });

  // A future /admin link added to the wrong group must not leak to non-admins.
  it("keeps every /admin link inside an admin-only group", () => {
    for (const group of consoleNav) {
      const hasAdminLink = group.items.some((item) => item.to.startsWith("/admin"));
      if (hasAdminLink) assert.equal(group.adminOnly, true, `group "${group.label}" links to /admin but is not adminOnly`);
    }
  });

  it("does not change the full navigation table", () => {
    const before = JSON.stringify(consoleNav.map((g) => [g.label, g.items.map((i) => i.to)]));
    navFor(false);
    navFor(true);
    assert.equal(JSON.stringify(consoleNav.map((g) => [g.label, g.items.map((i) => i.to)])), before);
  });
});
