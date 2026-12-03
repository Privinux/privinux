import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { isAdmin } from "./roles.ts";

const role = (name: string) => ({ id: `id-${name}`, name, description: "" });

describe("isAdmin", () => {
  it("is true for a user holding the admin role", () => {
    assert.equal(isAdmin({ roles: [role("admin")] }), true);
  });

  it("is true when admin is one of several roles", () => {
    assert.equal(isAdmin({ roles: [role("developer"), role("admin"), role("auditor")] }), true);
  });

  it("is false for a user with no roles", () => {
    assert.equal(isAdmin({ roles: [] }), false);
  });

  it("is false when the roles are missing or the user is not loaded", () => {
    assert.equal(isAdmin({}), false);
    assert.equal(isAdmin({ roles: null }), false);
    assert.equal(isAdmin(null), false);
    assert.equal(isAdmin(undefined), false);
  });

  // The server matches the role name exactly and case-sensitively. The UI must agree, or it
  // would show links the API then refuses.
  for (const name of ["Admin", "ADMIN", "administrator", "admin-readonly", "sysadmin", " admin", "admin ", "developer"]) {
    it(`is false for the role "${name}"`, () => {
      assert.equal(isAdmin({ roles: [role(name)] }), false);
    });
  }
});
