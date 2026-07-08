#!/usr/bin/env bash
# generate-certs.sh — create a self-signed TLS certificate for local HTTPS/WSS.
#
# Produces certs/server.key (private key) and certs/server.crt (certificate)
# with Subject Alternative Names for localhost + 127.0.0.1 + ::1, so browsers
# and WebSocket (wss://) clients accept it after trusting the cert once.
#
# Usage:
#   ./generate-certs.sh                 # localhost defaults, 365 days
#   CERT_DAYS=825 ./generate-certs.sh   # custom validity
#   CN=chat.local ./generate-certs.sh   # custom common name (also added to SAN)
set -euo pipefail

cd "$(dirname "$0")"

CERT_DIR="${CERT_DIR:-certs}"
KEY="$CERT_DIR/server.key"
CRT="$CERT_DIR/server.crt"
CSR="$CERT_DIR/server.csr"
CN="${CN:-localhost}"
CERT_DAYS="${CERT_DAYS:-365}"

command -v openssl >/dev/null || { echo "openssl is required"; exit 1; }

echo "==> Creating $CERT_DIR ..."
mkdir -p "$CERT_DIR"

# OpenSSL config with SANs so the cert is valid for local hostnames/IPs.
CONF="$(mktemp)"
trap 'rm -f "$CONF"' EXIT
cat > "$CONF" <<EOF
[req]
default_bits       = 2048
prompt             = no
default_md         = sha256
distinguished_name = dn
req_extensions     = v3_req

[dn]
C  = US
ST = State
L  = City
O  = lazy-rabbit-mmuc
CN = ${CN}

[v3_req]
basicConstraints     = CA:FALSE
keyUsage             = digitalSignature, keyEncipherment
extendedKeyUsage     = serverAuth
subjectAltName       = @alt_names

[alt_names]
DNS.1 = localhost
DNS.2 = ${CN}
IP.1  = 127.0.0.1
IP.2  = ::1
EOF

echo "==> Generating RSA private key ..."
openssl genrsa -out "$KEY" 2048

echo "==> Generating CSR ..."
openssl req -new -key "$KEY" -out "$CSR" -config "$CONF"

echo "==> Generating self-signed certificate (${CERT_DAYS} days) ..."
openssl x509 -req -in "$CSR" -signkey "$KEY" -out "$CRT" \
	-days "$CERT_DAYS" -extensions v3_req -extfile "$CONF"

echo "==> Setting permissions ..."
chmod 600 "$KEY"
chmod 644 "$CRT"
rm -f "$CSR"

echo ""
echo "Certificate generation complete:"
echo "  key : $KEY"
echo "  cert: $CRT"
echo ""
echo "Certificate details:"
openssl x509 -in "$CRT" -text -noout | grep -E "(Subject:|Issuer:|Not Before|Not After|DNS:|IP Address:)"
echo ""
echo "Run over HTTPS:  TLS_CERT=$CRT TLS_KEY=$KEY ./start.sh"
echo "Or:              ./start.sh --tls"
