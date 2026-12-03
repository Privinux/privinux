/**
 * Browser-side checks for the SSH certificate screen. These only catch obvious
 * mistakes. The server is the authority and may reject a key the browser accepted.
 */

export const SUPPORTED_KEY_TYPES = [
  "ssh-ed25519",
  "ecdsa-sha2-nistp256",
  "ecdsa-sha2-nistp384",
  "ecdsa-sha2-nistp521",
  "ssh-rsa",
] as const;

export type KeyCheck =
  | { status: "empty" }
  | { status: "ok"; keyType: string }
  | { status: "private-key" }
  | { status: "unknown" };

export function checkPublicKey(input: string): KeyCheck {
  const text = input.trim();
  if (!text) return { status: "empty" };
  if (text.startsWith("-----BEGIN")) return { status: "private-key" };
  const [type, blob] = text.split(/\s+/);
  if (type && blob && (SUPPORTED_KEY_TYPES as readonly string[]).includes(type)) {
    return { status: "ok", keyType: type };
  }
  return { status: "unknown" };
}

export type CertificateDetails = {
  principals: string[];
  validAfter: Date | null;
  validBefore: Date | null;
};

class Reader {
  private pos = 0;
  constructor(private readonly bytes: Uint8Array) {}
  private view() {
    return new DataView(this.bytes.buffer, this.bytes.byteOffset, this.bytes.byteLength);
  }
  u32(): number {
    const v = this.view().getUint32(this.pos);
    this.pos += 4;
    return v;
  }
  u64(): bigint {
    const v = this.view().getBigUint64(this.pos);
    this.pos += 8;
    return v;
  }
  string(): Uint8Array {
    const len = this.u32();
    const out = this.bytes.slice(this.pos, this.pos + len);
    if (out.length !== len) throw new Error("truncated");
    this.pos += len;
    return out;
  }
}

/** Public key fields that sit between the nonce and the serial, by certificate type. */
function skipPublicKey(type: string, r: Reader) {
  if (type.startsWith("ssh-ed25519-cert")) {
    r.string(); // pk
  } else if (type.startsWith("ecdsa-sha2-")) {
    r.string(); // curve
    r.string(); // point
  } else if (type.startsWith("ssh-rsa-cert")) {
    r.string(); // e
    r.string(); // n
  } else {
    throw new Error("unsupported certificate type");
  }
}

/**
 * Reads principals and the validity window from an OpenSSH user certificate
 * ("ssh-ed25519-cert-v01@openssh.com AAAA..."). Returns null if it cannot be
 * parsed, so the screen shows only what it actually knows.
 */
export function readCertificate(certificate: string): CertificateDetails | null {
  try {
    const blob = certificate.trim().split(/\s+/)[1];
    if (!blob) return null;
    const bin = atob(blob);
    const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0));
    const r = new Reader(bytes);
    const decoder = new TextDecoder();
    const type = decoder.decode(r.string());
    r.string(); // nonce
    skipPublicKey(type, r);
    r.u64(); // serial
    r.u32(); // type: 1 user, 2 host
    r.string(); // key id
    const principalsBlob = new Reader(r.string());
    const principals: string[] = [];
    for (;;) {
      try {
        principals.push(decoder.decode(principalsBlob.string()));
      } catch {
        break;
      }
    }
    const after = r.u64();
    const before = r.u64();
    const MAX = 0xffffffffffffffffn;
    return {
      principals,
      validAfter: after === 0n ? null : new Date(Number(after) * 1000),
      validBefore: before === MAX ? null : new Date(Number(before) * 1000),
    };
  } catch {
    return null;
  }
}
