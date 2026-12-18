#!/bin/sh
set -eu

[ "${RENEWED_LINEAGE:-}" = "/etc/letsencrypt/live/nonify-cloudflare" ] || exit 0

tls_dir=/srv/nonify/config/tls
chain="$tls_dir/cloudflare-fullchain.pem"
key="$tls_dir/cloudflare-privkey.pem"
had_chain=0
had_key=0
[ -f "$chain" ] && { cp -p "$chain" "$chain.previous"; had_chain=1; }
[ -f "$key" ] && { cp -p "$key" "$key.previous"; had_key=1; }

restore_previous() {
	if [ "$had_chain" -eq 1 ]; then mv "$chain.previous" "$chain"; else rm -f "$chain"; fi
	if [ "$had_key" -eq 1 ]; then mv "$key.previous" "$key"; else rm -f "$key"; fi
}

install -m 0644 "$RENEWED_LINEAGE/fullchain.pem" "$chain.next"
install -m 0600 "$RENEWED_LINEAGE/privkey.pem" "$key.next"
mv "$chain.next" "$chain"
mv "$key.next" "$key"

if docker inspect -f '{{.State.Running}}' nonify-prod-nginx-1 2>/dev/null | grep -q true; then
	if ! docker exec nonify-prod-nginx-1 nginx -t; then
		restore_previous
		docker exec nonify-prod-nginx-1 nginx -t >/dev/null 2>&1 || true
		exit 1
	fi
	if ! docker exec nonify-prod-nginx-1 nginx -s reload; then
		restore_previous
		docker exec nonify-prod-nginx-1 nginx -s reload >/dev/null 2>&1 || true
		exit 1
	fi
fi

rm -f "$chain.previous" "$key.previous"
