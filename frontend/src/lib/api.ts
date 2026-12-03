/**
 * The only module that talks to the Go API. The browser talks to one origin:
 * the frontend container proxies /api to the backend, so the session cookie
 * stays httpOnly and the app never stores a token.
 *
 * No mock data lives here. If an endpoint does not exist or fails, callers get
 * an ApiError and the screen shows "Not available yet" or an error state.
 */

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
  get unauthenticated() {
    return this.status === 401;
  }
  /** The user is signed in but lacks the role this request needs (for example, not an admin). */
  get forbidden() {
    return this.status === 403;
  }
  /** The server has no such route (not built yet) or refused the method. */
  get notAvailable() {
    return this.status === 404 || this.status === 405 || this.status === 501;
  }
}

type RequestOptions = { method?: string; body?: unknown; signal?: AbortSignal };

async function request<T>(path: string, { method = "GET", body, signal }: RequestOptions = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method,
      credentials: "same-origin",
      headers: body === undefined ? { Accept: "application/json" } : { Accept: "application/json", "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: signal ?? null,
    });
  } catch {
    throw new ApiError(0, "Could not reach the server. Check your connection and try again.");
  }

  if (!res.ok) throw new ApiError(res.status, await readError(res));
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

/** New routes return {"error": "..."}. Older routes return plain text. Handle both. */
async function readError(res: Response): Promise<string> {
  const text = (await res.text().catch(() => "")).trim();
  try {
    const parsed = JSON.parse(text) as { error?: unknown };
    if (typeof parsed.error === "string" && parsed.error) return parsed.error;
  } catch {
    // not JSON
  }
  if (text && text.length < 200 && !text.startsWith("<")) return text;
  return res.status >= 500 ? "Something went wrong on the server. Try again." : "The request could not be completed.";
}

// ---- Types ----------------------------------------------------------------

export type Role = { id: string; name: string; description: string };

export type Profile = {
  id: string;
  username: string;
  email: string;
  first_name: string;
  last_name: string;
  roles: Role[];
  created_at: string;
};

export type Page<T> = { items: T[]; next_cursor: string | null };

export type AdminUser = {
  id: string;
  username: string;
  email: string;
  roles: Role[];
  created_at: string;
};

export type AuditEvent = {
  id: string;
  created_at: string;
  user: string | null;
  action: string;
  resource: string;
  ip: string;
  details: string;
};

export type AuditQuery = { cursor?: string | null; limit?: number; action?: string; user?: string };

function query(params: Record<string, string | number | null | undefined>): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v !== null && v !== undefined && v !== "") q.set(k, String(v));
  const s = q.toString();
  return s ? `?${s}` : "";
}

// ---- Endpoints --------------------------------------------------------------

export const api = {
  /** Sets the httpOnly session cookie. */
  login: (username: string, password: string) => request<{ token: string }>("/login", { method: "POST", body: { username, password } }),

  register: (input: { username: string; email: string; password: string; first_name: string; last_name: string }) =>
    request<unknown>("/register", { method: "POST", body: input }),

  logout: () => request<void>("/logout", { method: "POST" }),

  profile: (signal?: AbortSignal) => request<Profile>("/profile", signal ? { signal } : {}),

  updateProfile: (input: { email: string; first_name: string; last_name: string }) =>
    request<Profile>("/profile", { method: "PUT", body: input }),

  /** Returns the signed certificate as one OpenSSH line. */
  requestCertificate: (publicKey: string) => request<{ certificate: string }>("/ssh-cert", { method: "POST", body: { public_key: publicKey } }),

  /** `url` is the otpauth:// URI the QR code is drawn from. */
  enableMfa: () => request<{ secret: string; url: string }>("/enable-mfa", { method: "POST" }),

  verifyMfa: (code: string, secret: string) => request<{ valid: string }>("/verify-mfa", { method: "POST", body: { code, secret } }),

  createRole: (name: string, description: string) => request<unknown>("/roles", { method: "POST", body: { name, description } }),

  adminUsers: (params: { cursor?: string | null; limit?: number } = {}) => request<Page<AdminUser>>(`/admin/users${query(params)}`),

  adminAudit: (params: AuditQuery = {}) => request<Page<AuditEvent>>(`/admin/audit${query(params)}`),
};
