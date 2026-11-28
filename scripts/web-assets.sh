#!/usr/bin/env bash
# Regenerate the web UI's committed assets: templ views + compiled Tailwind.
#
# Contract (see AGENTS.md): both outputs are COMMITTED — the flake's
# templ-freshness check re-runs `templ generate` with nixpkgs' templ and
# diffs against what is committed, and the Go build embeds
# internal/web/static/app.css. Run this after editing views.templ, after
# bumping the templ-components or a-h/templ pins, and before committing.
#
# Run inside the nix devShell (nix develop) so `templ` is the go.mod-pinned
# CLI version; the script refuses to run with a mismatched CLI because a
# version-skewed generator silently changes the committed output.
set -euo pipefail
cd "$(dirname "$0")/.."

want="$(go list -m -f '{{.Version}}' github.com/a-h/templ)"
have="$(templ --version 2>/dev/null || echo 'missing')"
if [[ "$have" != "$want" ]]; then
	echo "templ CLI $have != go.mod pin $want — version-skewed generators change committed output." >&2
	echo "Run inside the devShell: nix develop -c scripts/web-assets.sh" >&2
	exit 1
fi

tc_dir="$(go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components)"
install -m 644 "$tc_dir/templates/templ-components-classes.txt" internal/web/styles/templ-components-classes.txt

# Format sources BEFORE generating: generate bakes views.templ line
# numbers into the *_templ.go error positions, so a later treefmt pass on
# views.templ would silently stale them.
templ fmt internal/web/views.templ

templ generate

command -v tailwindcss >/dev/null || {
	echo "tailwindcss not on PATH (nix profile: tailwindcss)" >&2
	exit 1
}
tailwindcss -i internal/web/styles/app.css -o internal/web/static/app.css --minify

echo "regenerated: internal/web/views_templ.go, internal/web/static/app.css (+ class corpus)"
echo "commit both — the build embeds them and the freshness check diffs them"
