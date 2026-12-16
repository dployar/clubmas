#!/bin/sh
set -eu

[ "${RENEWED_LINEAGE:-}" = "/etc/letsencrypt/live/nonify-cloudflare" ] || exit 0

tls_dir=/srv/nonify/config/tls
install -m 0644 "$RENEWED_LINEAGE/fullchain.pem" "$tls_dir/cloudflare-fullchain.pem.next"
install -m 0600 "$RENEWED_LINEAGE/privkey.pem" "$tls_dir/cloudflare-privkey.pem.next"
mv "$tls_dir/cloudflare-fullchain.pem.next" "$tls_dir/cloudflare-fullchain.pem"
mv "$tls_dir/cloudflare-privkey.pem.next" "$tls_dir/cloudflare-privkey.pem"

if docker inspect -f '{{.State.Running}}' nonify-prod-nginx-1 2>/dev/null | grep -q true; then
	docker exec nonify-prod-nginx-1 nginx -t
	docker exec nonify-prod-nginx-1 nginx -s reload
fi
