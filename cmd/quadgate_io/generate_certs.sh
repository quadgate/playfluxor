#!/bin/bash
#
# Generate self-signed TLS certificates for gitvn.com
# For development and testing purposes only.
# In production, use certificates from a trusted CA (e.g., Let's Encrypt).
#

set -e

DOMAIN="gitvn.com"
CERT_DIR="certs"
DAYS=365
KEY_SIZE=2048

# Create certs directory
mkdir -p "$CERT_DIR"

echo "============================================================"
echo "  Generating TLS certificates for $DOMAIN"
echo "============================================================"

# Generate private key
echo "Generating private key..."
openssl genrsa -out "$CERT_DIR/$DOMAIN.key" $KEY_SIZE

# Generate certificate signing request (CSR)
echo "Generating CSR..."
openssl req -new \
    -key "$CERT_DIR/$DOMAIN.key" \
    -out "$CERT_DIR/$DOMAIN.csr" \
    -subj "/CN=$DOMAIN/O=Fluxor/C=VN/ST=Hanoi/L=Hanoi"

# Generate self-signed certificate with SAN (Subject Alternative Name)
echo "Generating self-signed certificate..."
cat > "$CERT_DIR/extfile.cnf" << EOF
[req]
distinguished_name = req_distinguished_name
req_extensions = v3_req
prompt = no

[req_distinguished_name]
CN = $DOMAIN
O = Fluxor
C = VN
ST = Hanoi
L = Hanoi

[v3_req]
basicConstraints = CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
subjectAltName = @alt_names

[alt_names]
DNS.1 = $DOMAIN
DNS.2 = *.$DOMAIN
DNS.3 = localhost
IP.1 = 127.0.0.1
IP.2 = ::1
EOF

openssl x509 -req \
    -days $DAYS \
    -in "$CERT_DIR/$DOMAIN.csr" \
    -signkey "$CERT_DIR/$DOMAIN.key" \
    -out "$CERT_DIR/$DOMAIN.crt" \
    -extfile "$CERT_DIR/extfile.cnf" \
    -extensions v3_req

# Clean up CSR and config file
rm -f "$CERT_DIR/$DOMAIN.csr" "$CERT_DIR/extfile.cnf"

# Display certificate information
echo ""
echo "============================================================"
echo "  Certificate Generated Successfully"
echo "============================================================"
echo "Certificate file: $CERT_DIR/$DOMAIN.crt"
echo "Private key file: $CERT_DIR/$DOMAIN.key"
echo ""
echo "Certificate details:"
openssl x509 -in "$CERT_DIR/$DOMAIN.crt" -noout -subject -dates -issuer
echo ""
echo "To add the certificate to your system's trust store:"
echo "  macOS:   sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain $CERT_DIR/$DOMAIN.crt"
echo "  Linux:   sudo cp $CERT_DIR/$DOMAIN.crt /usr/local/share/ca-certificates/ && sudo update-ca-certificates"
echo "  Windows: Import $CERT_DIR/$DOMAIN.crt to 'Trusted Root Certification Authorities'"
echo ""
echo "To test with curl:"
echo "  curl -k https://localhost:443/ping"
echo "  curl --cacert $CERT_DIR/$DOMAIN.crt https://$DOMAIN:443/ping"
echo ""
echo "============================================================"
