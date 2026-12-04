#!/bin/sh
set -e

# Wait for Privinux to be available
echo "Waiting for Privinux at $PRIVINUX_URL..."
until curl -sf "$PRIVINUX_URL/api/ssh-ca" > /dev/null; do
    echo "Waiting for Privinux..."
    sleep 2
done

# Fetch CA public key
echo "Fetching CA public key from Privinux..."
CA_RESPONSE=$(curl -sf "$PRIVINUX_URL/api/ssh-ca")
PUB_KEY=$(echo "$CA_RESPONSE" | jq -r '.public_key')

if [ -z "$PUB_KEY" ] || [ "$PUB_KEY" = "null" ]; then
    echo "ERROR: Failed to fetch CA public key"
    exit 1
fi

# Save CA public key for sshd
echo "$PUB_KEY" > /etc/ssh/trusted_user_ca_keys.pub
echo "CA public key saved to /etc/ssh/trusted_user_ca_keys.pub"

# Verify the key format
if ssh-keygen -l -f /etc/ssh/trusted_user_ca_keys.pub > /dev/null 2>&1; then
    echo "CA public key format verified"
else
    echo "WARNING: CA public key format may be invalid"
fi

# Ensure sshd config exists
if [ ! -f /etc/ssh/sshd_config ]; then
    echo "ERROR: sshd_config not found"
    exit 1
fi

# Ensure authorized_principals exists
if [ ! -f /etc/ssh/authorized_principals ]; then
    echo "ERROR: authorized_principals not found"
    exit 1
fi

# Generate host keys if missing
ssh-keygen -A

echo "Starting sshd..."
exec /usr/sbin/sshd -D -e