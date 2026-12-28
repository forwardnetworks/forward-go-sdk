#!/usr/bin/env bash
# Rewrite the module path in the tracked files that name it as the current module: go.mod files, Go imports, README, CLAUDE.md, scripts.
#
#   scripts/rewrite-module-path.sh <old module path> <new module path>
#
# Calendar versions put the year in the path (.../v26, .../v27), so the rename is a yearly mechanical change. The rule:
#   - the old path is rewritten only where it ends the path: followed by a slash, a quote, a space, a colon, a bracket, a comma or the
#     end of the line, never inside a longer path (.../forward-go-sdk-agent);
#   - a path already carrying the new suffix is left alone, so running the script twice, or on a file that mixes both paths, changes
#     nothing the second time (old .../forward-go-sdk, new .../forward-go-sdk/v26 never gives .../v26/v26);
#   - history is left alone: everything under docs/, MIGRATION.md and the frozen references keep the paths that were true when they
#     were written.
# It prints the number of files it changed and exits non-zero when it changed none. It rewrites the working tree; commit the result yourself.
set -euo pipefail
[ "$#" -eq 2 ] || { echo "usage: $0 <old module path> <new module path>" >&2; exit 2; }
old=$1
new=$2
[ "$old" != "$new" ] || { echo "old and new are the same path" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"

# What the new path adds to the old one, when it extends it (.../forward-go-sdk -> .../forward-go-sdk/v26 adds /v26).
suffix=""
case "$new" in "$old"*) suffix=${new#"$old"} ;; esac

history='^(docs/|MIGRATION\.md$|testdata/(client_signatures|wire_golden|service_request_graph|nil_services)\.txt$)'
changed=0
while IFS= read -r -d '' file; do
	[[ "$file" =~ $history ]] && continue
	[ -f "$file" ] || continue
	grep -Iq . "$file" 2>/dev/null || continue
	OLD=$old NEW=$new SUFFIX=$suffix perl -0pi -e '
		my ($o, $n, $s) = ($ENV{OLD}, $ENV{NEW}, $ENV{SUFFIX});
		my $end = q{(?=[/" :)\]`\x27,;\\\\]|$)};
		my $skip = $s ne "" ? "(?!" . quotemeta($s) . $end . ")" : "";
		s/\Q$o\E$skip$end/$n/mg;
	' "$file"
	if ! git diff --quiet -- "$file"; then changed=$((changed + 1)); fi
done < <(git ls-files -z)
echo "rewrote ${old} to ${new} in ${changed} files"
[ "$changed" -gt 0 ]
