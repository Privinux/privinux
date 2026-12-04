# Privinux SSH CA Host Setup Guide

This guide explains how to configure a Linux host to trust SSH certificates issued by Privinux.

## Prerequisites

- OpenSSH server (sshd) 7.2+
- Privinux server accessible via HTTP/HTTPS
- Root/sudo access on the target host

## Overview

Privinux acts as an SSH Certificate Authority (CA). It issues short-lived SSH user certificates that can be used to authenticate to SSH servers. The SSH server must be configured to trust the Privinux CA.

## Step 1: Fetch the CA Public Key

The CA public key is available at `GET /api/ssh-ca`:

```bash
curl -s https://privinux.example.com/api/ssh-ca | jq -r .public_key > /etc/ssh/trusted_user_ca_keys.pub
```

The response format:
```json
{
  "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQC... privinux-ca"
}
```

Save this to `/etc/ssh/trusted_user_ca_keys.pub`.

## Step 2: Configure sshd

Edit `/etc/ssh/sshd_config`:

```ssh
# Trust the Privinux CA for user certificates
TrustedUserCAKeys /etc/ssh/trusted_user_ca_keys.pub

# Map certificate principals to system users
AuthorizedPrincipalsFile /etc/ssh/authorized_principals

# Required for certificate authentication
PubkeyAuthentication yes
```

Restart sshd:
```bash
systemctl reload sshd
```

## Step 3: Configure Authorized Principals

Create `/etc/ssh/authorized_principals`:

```
# Format: principal user
# The principal in the certificate must match the left side
# The user on the right is the system user to log in as

# Allow any principal to log in as 'testuser'
* testuser

# Example: Allow 'admin' principal to log in as 'root'
# admin root

# Example: Allow 'developer' principal to log in as 'developer'
# developer developer
```

The format is: `principal system_user`

- The left side matches the `KeyId` or `ValidPrincipals` in the SSH certificate
- The right side is the system user account to log in as
- Use `*` as a wildcard to allow any principal

## Step 4: Verify Configuration

Test the configuration:

```bash
# Check sshd config syntax
sshd -t

# Reload sshd
systemctl reload sshd

# Verify CA key is readable
ssh-keygen -l -f /etc/ssh/trusted_user_ca_keys.pub
```

## Step 5: Request a Certificate from Privinux

From a client machine:

```bash
# Generate a key pair (if you don't have one)
ssh-keygen -t rsa -b 2048 -f ~/.ssh/id_rsa_privinux

# Request a certificate from Privinux
curl -X POST https://privinux.example.com/api/ssh-cert \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"public_key": "'"$(cat ~/.ssh/id_rsa_privinux.pub)"'"}' \
  | jq -r .certificate > ~/.ssh/id_rsa_privinux-cert.pub
```

The certificate will be saved as `id_rsa_privinux-cert.pub`.

## Step 6: Connect Using the Certificate

```bash
ssh -i ~/.ssh/id_rsa_privinux testuser@target-host
```

SSH will automatically use the certificate (`-cert.pub`) if it exists alongside the private key.

## Certificate Details

Privinux certificates include:

- **Key ID**: The username requesting the certificate
- **Serial**: Unique monotonic serial number
- **Principals**: Username + non-user roles (e.g., `admin`, `developer`)
- **Extensions** (based on role):
  - `admin`: `permit-pty`, `permit-port-forwarding`, `permit-agent-forwarding`
  - `developer`: `permit-pty`
  - `user`/`service`: none
- **TTL** (based on role):
  - `admin`: 4 hours
  - `developer`: 8 hours
  - `user`: 24 hours
  - `service`: 1 hour
- **Valid After**: Issuance time
- **Valid Before**: Issuance time + TTL

## Troubleshooting

### Certificate Rejected

```bash
# Enable debug logging on server
sshd -ddd -p 2222
```

Common issues:
1. **CA key not trusted**: Verify `/etc/ssh/trusted_user_ca_keys.pub` exists and contains the correct CA public key
2. **Principal not authorized**: Check `/etc/ssh/authorized_principals` maps the certificate principal to a system user
3. **Certificate expired**: Certificates are short-lived (1-24h). Request a new one.
4. **Wrong principal**: Certificate principal must match a line in `authorized_principals`

### Debug Certificate

```bash
# Decode certificate
ssh-keygen -Lf ~/.ssh/id_rsa_privinux-cert.pub
```

Output should show:
```
id_rsa_privinux-cert.pub:
	Type: ssh-rsa-cert-v01@openssh.com user certificate
	Public key: RSA-CERT SHA256:...
	Signing CA: RSA SHA256:...
	Key ID: "username"
	Serial: 12345
	Valid: from 2026-12-04T10:00:00 to 2026-12-04T14:00:00
	Principals: 
		username
		admin
	Critical Options: (none)
	Extensions: 
		permit-pty
		permit-port-forwarding
		permit-agent-forwarding
```

### Logs

Check sshd logs:
```bash
journalctl -u ssh -f
# or
tail -f /var/log/auth.log
```

Look for:
```
Accepted publickey for testuser from 192.168.1.1 port 12345 ssh2: RSA-CERT SHA256:...
```

## Automation

### Systemd Service for CA Key Refresh

Create `/etc/systemd/system/privinux-ca-refresh.service`:

```ini
[Unit]
Description=Refresh Privinux SSH CA Public Key
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/refresh-privinux-ca.sh
```

Create `/usr/local/bin/refresh-privinux-ca.sh`:

```bash
#!/bin/bash
set -e
PRIVINUX_URL="https://privinux.example.com"
CA_KEY_URL="${PRIVINUX_URL}/api/ssh-ca"
OUTPUT="/etc/ssh/trusted_user_ca_keys.pub"

curl -sf "${CA_KEY_URL}" | jq -r .public_key > "${OUTPUT}.tmp"
if ssh-keygen -l -f "${OUTPUT}.tmp" >/dev/null 2>&1; then
    mv "${OUTPUT}.tmp" "${OUTPUT}"
    systemctl reload sshd
    echo "CA key refreshed successfully"
else
    rm -f "${OUTPUT}.tmp"
    echo "ERROR: Invalid CA key received"
    exit 1
fi
```

Make it executable and create a timer:

```ini
# /etc/systemd/system/privinux-ca-refresh.timer
[Unit]
Description=Refresh Privinux SSH CA Public Key periodically

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
```

Enable and start:
```bash
systemctl daemon-reload
systemctl enable --now privinux-ca-refresh.timer
```

## Security Considerations

1. **Short-lived certificates**: Certificates expire automatically (1-24h based on role)
2. **Principal restriction**: Users can only log in as principals they're authorized for
3. **Extension restrictions**: Roles limit SSH capabilities (port forwarding, agent forwarding, etc.)
4. **Audit trail**: All certificate issuances are logged in Privinux audit log
5. **CA key rotation**: CA key can be rotated; update `trusted_user_ca_keys.pub` on all hosts

## Integration with Configuration Management

### Ansible Example

```yaml
- name: Fetch Privinux CA public key
  uri:
    url: "https://privinux.example.com/api/ssh-ca"
    return_content: yes
  register: ca_response

- name: Save CA public key
  copy:
    content: "{{ ca_response.json.public_key }}"
    dest: /etc/ssh/trusted_user_ca_keys.pub
    mode: '0644'
  notify: reload sshd

- name: Configure authorized principals
  copy:
    content: |
      * {{ ansible_user }}
    dest: /etc/ssh/authorized_principals
    mode: '0644'
  notify: reload sshd
```

### Terraform Example

```hcl
resource "null_resource" "ssh_ca_setup" {
  provisioner "remote-exec" {
    inline = [
      "curl -sf https://privinux.example.com/api/ssh-ca | jq -r .public_key > /etc/ssh/trusted_user_ca_keys.pub",
      "echo '* ${var.ssh_user}' > /etc/ssh/authorized_principals",
      "systemctl reload sshd",
    ]
  }
}
```

## FAQ

**Q: Can I use Ed25519 keys instead of RSA?**
A: Yes, Privinux supports both RSA and Ed25519 keys.

**Q: How do I revoke a certificate?**
A: Certificates are short-lived and expire automatically. For immediate revocation, add the certificate serial to a KRL (Key Revocation List) and update sshd with `RevokedKeys` directive.

**Q: Can I use this with multiple Privinux instances?**
A: Yes, concatenate multiple CA public keys in `trusted_user_ca_keys.pub` (one per line).

**Q: What happens if the CA key is compromised?**
A: Rotate the CA key in Privinux, then update `trusted_user_ca_keys.pub` on all hosts. All existing certificates become invalid.

## Support

For issues, check:
1. [Privinux Wiki - SSH CA Guide](https://github.com/Privinux/privinux/wiki/SSH-CA-Guide)
2. [GitHub Issues](https://github.com/Privinux/privinux/issues)
3. OpenSSH documentation: `man sshd_config`, `man ssh-keygen`