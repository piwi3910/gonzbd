#!/bin/sh
# Builds the first-party plugin packages and signs them with the first-party key.
#
#   scripts/sign-first-party.sh <private key file>
#
# The key is the file `gonzbd plugin keygen` wrote. It must be the key whose public half is
# built into gonzbd (FirstPartyKeyBase64 in internal/plugins/trust.go, id 15cc10cfaf0fcba5):
# every signature is checked against that key before the script goes on, so a wrong key
# stops it. For each plugins/dist/<id>-<version>.zip it writes plugins/dist/<id>-<version>.sig
# and copies the signatures into plugins/catalogue.json. Commit plugins/dist and the catalogue.
set -eu

key=${1:?usage: scripts/sign-first-party.sh <private key file>}
cd "$(dirname "$0")/.."

make build plugins

pub=$(sed -n 's/.*FirstPartyKeyBase64 = "\([^"]*\)".*/\1/p' internal/plugins/trust.go)
[ -n "$pub" ] || {
	echo "cannot read the first-party public key from internal/plugins/trust.go" >&2
	exit 1
}

for pkg in plugins/dist/*.zip; do
	sig="${pkg%.zip}.sig"
	bin/gonzbd plugin sign -key "$key" -o "$sig" "$pkg"
	bin/gonzbd plugin verify -pub "$pub" -sig "$sig" "$pkg"
done

go run ./scripts/firstparty sigs
