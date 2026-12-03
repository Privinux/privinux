/** The role that grants access to Administration. The server matches it exactly and case-sensitively. */
export const ADMIN_ROLE = "admin";

type HasRoles = { roles?: readonly { name: string }[] | null };

/**
 * Whether the signed-in user may see and use Administration.
 *
 * This only decides what the interface shows. The API enforces the same rule on every
 * admin request (RequireAdmin), so a user who edits the page still gets 403.
 */
export function isAdmin(user: HasRoles | null | undefined): boolean {
  return user?.roles?.some((role) => role.name === ADMIN_ROLE) ?? false;
}
