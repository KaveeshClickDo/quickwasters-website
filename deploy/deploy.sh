#!/usr/bin/env bash
# Deploys the website to the server: its site/ folder, and the nginx config made from nginx/site.conf by
# cmd/serverconf. Run it from this repo, in Git Bash or any POSIX shell with git, Go and ssh:
#
#   deploy/deploy.sh [--dry-run] [--no-check] [--upload] [COMMIT]   deploy COMMIT (default: origin/main, fetched first)
#   deploy/deploy.sh --rollback                                     go back to the release before
#
# Each deploy is a new folder on the server, /srv/qw/website/releases/<time>-<commit>/, holding site/, nginx/ and
# server.conf. nginx's /etc/nginx/conf.d/20-qw-site.conf links to current/server.conf, so a release's files and its
# config change together. The "current" link moves to the new release; if nginx then refuses the config, the link
# moves straight back and nothing was reloaded. After the reload the site is checked through https on the server
# itself (no DNS needed); if a check fails, the release before comes back. The last 5 releases are kept.
#
# The release's files (about 250 MB) don't cross this PC's connection: the server downloads the commit's archive from
# GitHub, where the repo is public, and the release goes on only if the fingerprint of what it downloaded is the same
# as git archive's here (cmd/releasehash; internal/release has the server's side). If GitHub can't give the server the
# commit (one that isn't pushed, a remote that isn't on GitHub, or a server that can't reach it), the files are sent
# from here instead, as --upload always does.
#
# Settings: deploy/deploy.env (git leaves it out; deploy.env.example lists them) or the environment. --dry-run makes
# the config and prints what would run on the server, and changes nothing. --no-check skips the checks, for a first
# deploy before the site has its certificate. SITE_GUARD=0 is the real site: no password and no noindex header, and
# the tracking tags on (the cookie banner's switch, cmd/serverconf).
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -f deploy/deploy.env ]; then
	. deploy/deploy.env
fi

dry=0 check=1 rollback=0 upload=0 ref=origin/main
for arg in "$@"; do
	case "$arg" in
	--dry-run) dry=1 ;;
	--no-check) check=0 ;;
	--rollback) rollback=1 ;;
	--upload) upload=1 ;;
	-*) echo "deploy: unknown option $arg" >&2; exit 2 ;;
	*) ref=$arg ;;
	esac
done
: "${DEPLOY_HOST:?set DEPLOY_HOST in deploy/deploy.env}"
: "${SITE_HOST:?set SITE_HOST in deploy/deploy.env}"
SITE_GUARD=${SITE_GUARD:-1}
CHECK_AUTH=${CHECK_AUTH:-}
case "$SITE_GUARD" in 0 | 1) ;; *) echo "deploy: SITE_GUARD must be 0 or 1" >&2; exit 2 ;; esac
BASE=/srv/qw/website

# on_host runs a command on the server: by ssh, or, to test these scripts, in a local container standing in for it
# (DEPLOY_STANDIN, the container's name).
on_host() {
	if [ -n "${DEPLOY_STANDIN:-}" ]; then
		MSYS_NO_PATHCONV=1 docker exec -i "$DEPLOY_STANDIN" sh -c "$1"
	else
		ssh -o BatchMode=yes "$DEPLOY_HOST" "$1"
	fi
}

# server runs a script, read from stdin, on the server; with --dry-run it prints the script instead.
server() {
	if [ "$dry" = 1 ]; then
		echo "--- would run on $DEPLOY_HOST:"
		cat
		echo "---"
	else
		on_host "sh -s"
	fi
}

# common starts every script the server runs: where things are, and the steps they share. The test password travels
# inside the script (base64, so any character is safe), never on a command line the server's process list shows.
common() {
	local auth=""
	if [ -n "$CHECK_AUTH" ]; then
		auth=$(printf '%s' "$CHECK_AUTH" | base64 | tr -d '\n')
	fi
	cat <<EOF
set -eu
cd $BASE
HOST=$SITE_HOST GUARD=$SITE_GUARD AUTH64=$auth
EOF
	cat <<'EOF'
point() { ln -sfn "$2" "$1.new" && mv -Tf "$1.new" "$1"; }    # moves a link in one step
release_of() { readlink "$1" 2>/dev/null || true; }
nginx_ok() { sudo -n /usr/sbin/nginx -t 2>/tmp/qw-nginx-test || { cat /tmp/qw-nginx-test >&2; return 1; }; }
reload() { sudo -n /usr/bin/systemctl reload nginx; }
AUTH_OPT=""
if [ -n "$AUTH64" ]; then
	umask 077
	authfile=$(mktemp)
	trap 'rm -f "$authfile"' EXIT
	printf 'user = "%s"\n' "$(printf '%s' "$AUTH64" | base64 -d | sed 's/\\/\\\\/g; s/"/\\"/g')" >"$authfile"
	AUTH_OPT="-K $authfile"
fi
# status prints the status of one of the site's addresses, asked for through nginx's https on this server.
status() {
	curl -s -o /dev/null -w '%{http_code}' --max-time 15 --resolve "$HOST:443:127.0.0.1" $2 "https://$HOST$1" || true
}
# checks: with the guard, a visitor without the password gets 401 and every answer says noindex; behind the password
# (or with no guard) the pages answer 200, and the cookie banner's switch says TAGS (off on the test site, on on the
# real one; left out for a release from before the banner, and on a rollback). /blog/ comes from the CMS, so it's only
# reported.
checks() {
	bad=""
	if [ "$GUARD" = 1 ]; then
		[ "$(status / "")" = 401 ] || bad="$bad; / doesn't ask for the password"
		curl -s -o /dev/null -D - --max-time 15 --resolve "$HOST:443:127.0.0.1" "https://$HOST/" | tr -d '\r' |
			grep -qi '^x-robots-tag:.*noindex' || bad="$bad; no noindex header"
	fi
	if [ "$GUARD" = 0 ] || [ -n "$AUTH_OPT" ]; then
		for page in / /about-us/ /assets/css/qw-parts.css; do
			got=$(status "$page" "$AUTH_OPT")
			[ "$got" = 200 ] || bad="$bad; $page answered $got"
		done
		if [ -n "${TAGS:-}" ]; then
			curl -s --max-time 15 --resolve "$HOST:443:127.0.0.1" $AUTH_OPT "https://$HOST/" | grep -q "data-tags='$TAGS'" ||
				bad="$bad; the cookie banner's switch doesn't say $TAGS"
		fi
		got=$(status /blog/ "$AUTH_OPT")
		[ "$got" = 200 ] || echo "note: /blog/ answered $got (is the CMS running?)" >&2
	else
		echo "note: no CHECK_AUTH, so the pages behind the password weren't checked" >&2
	fi
	if [ -n "$bad" ]; then
		echo "checks failed$bad" >&2
		return 1
	fi
	echo "checks passed"
}
EOF
}

# archive_url COMMIT prints the address of COMMIT's archive on GitHub, for the repo the origin remote names, or nothing
# when origin isn't a repo on GitHub.
archive_url() {
	local remote repo
	remote=$(git remote get-url origin 2>/dev/null) || return 0
	case "$remote" in
	https://github.com/*) repo=${remote#https://github.com/} ;;
	git@github.com:*) repo=${remote#git@github.com:} ;;
	ssh://git@github.com/*) repo=${remote#ssh://git@github.com/} ;;
	*) return 0 ;;
	esac
	repo=${repo%/}
	repo=${repo%.git}
	case "$repo" in
	*[!A-Za-z0-9._/-]* | */*/* | /* | */) return 0 ;;
	?*/?*) printf 'https://codeload.github.com/%s/tar.gz/%s\n' "$repo" "$1" ;;
	esac
}

# download URL REL: on the server, puts the site/ and nginx/ of the archive at URL in releases/REL.part, and prints the
# fingerprint of what is there (the same commands as internal/release.ServerCommand). It fails if the server can't
# get the archive.
download() {
	{
		printf 'set -eu\ncd %s/releases\nURL=%s REL=%s\n' "$BASE" "$1" "$2"
		cat <<'EOF'
rm -rf "$REL.part"
mkdir "$REL.part"
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 2 --max-time 900 -o "$tmp" "$URL"
top=$(tar -tzf "$tmp" | head -n 1)
top=${top%%/*}
tar -xzf "$tmp" -C "$REL.part" --strip-components=1 "$top/site" "$top/nginx"
cd "$REL.part"
find site nginx -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum -b | sha256sum | cut -d' ' -f1
EOF
	} | on_host "sh -s"
}

if [ "$rollback" = 1 ]; then
	echo "website: back to the release before, on $DEPLOY_HOST"
	{
		common
		cat <<'EOF'
cur=$(release_of current) prev=$(release_of previous)
[ -n "$prev" ] || { echo "there's no release before to go back to" >&2; exit 3; }
point current "$prev"
if ! nginx_ok; then
	point current "$cur"
	exit 3
fi
point previous "$cur"
reload
echo "website: $prev is live again"
checks || true
EOF
	} | server
	exit 0
fi

case "$ref" in origin/*) git fetch -q origin ;; esac
commit=$(git rev-parse --verify --quiet "$ref^{commit}") || { echo "deploy: there's no commit $ref" >&2; exit 2; }
short=$(git rev-parse --short=12 "$commit")
rel="$(date -u +%Y%m%d-%H%M%S)-$short"
conf=$(mktemp)
trap 'rm -f "$conf"' EXIT
guard=true tags=on
[ "$SITE_GUARD" = 1 ] || guard=false
[ "$SITE_GUARD" = 0 ] || tags=off
git show "$commit:nginx/site.conf" | go run ./cmd/serverconf -host "$SITE_HOST" -guard="$guard" -from "$short" >"$conf"
echo "website: $short ($(git log -1 --format=%s "$commit")) to $DEPLOY_HOST as $SITE_HOST, guard $SITE_GUARD, tracking tags $tags"
# The checks look for the cookie banner's switch only in a release that has the banner.
want_tags=""
if git show "$commit:site/parts/header.html" 2>/dev/null | grep -q "data-tags="; then want_tags=$tags; fi

url=""
[ "$upload" = 1 ] || url=$(archive_url "$commit")
if [ "$dry" = 1 ]; then
	if [ -n "$url" ]; then
		echo "--- would have the server download $url, keep it if it's the same as git archive here (or else stop),"
		echo "    or upload site/ and nginx/ at $short if the server can't get it; then this server.conf, to $BASE/releases/$rel:"
	else
		echo "--- would upload site/ and nginx/ at $short, and this server.conf, to $BASE/releases/$rel:"
	fi
	cat "$conf"
else
	sent=0
	if [ -n "$url" ]; then
		want=$(git archive --format=tar "$commit" site nginx | go run ./cmd/releasehash)
		if got=$(download "$url" "$rel"); then
			if [ "$got" != "$want" ]; then
				on_host "rm -rf $BASE/releases/$rel.part"
				echo "deploy: the files the server downloaded aren't the commit's (fingerprint $got there, $want here); nothing changed." >&2
				echo "deploy/deploy.sh --upload sends them from here." >&2
				exit 5
			fi
			echo "files: downloaded by the server from GitHub, the same as git archive here ($want)"
			sent=1
		else
			on_host "rm -rf $BASE/releases/$rel.part"
			echo "note: the server couldn't download $url, so the files go from here" >&2
		fi
	fi
	if [ "$sent" = 0 ]; then
		git archive --format=tar "$commit" site nginx | on_host "set -e; mkdir -p $BASE/releases/$rel.part; tar -x -C $BASE/releases/$rel.part"
	fi
	on_host "set -e; cat >$BASE/releases/$rel.part/server.conf; mv $BASE/releases/$rel.part $BASE/releases/$rel" <"$conf"
fi

{
	common
	echo "REL=releases/$rel CHECK=$check TAGS=$want_tags"
	cat <<'EOF'
prev=$(release_of current)
point current "$REL"
if ! nginx_ok; then
	echo "nginx refused the new config: back to ${prev:-no release}" >&2
	if [ -n "$prev" ]; then point current "$prev"; else rm -f current; fi
	exit 3
fi
reload
if [ "$CHECK" = 1 ] && ! checks; then
	if [ -n "$prev" ]; then
		echo "back to $prev" >&2
		point current "$prev"
		nginx_ok && reload
	fi
	exit 4
fi
if [ -n "$prev" ] && [ "$prev" != "$REL" ]; then point previous "$prev"; fi
# Keep the last 5 releases: the current one, the one before, and the 3 newest others.
cur=$(basename "$(release_of current)") before=$(basename "$(release_of previous)")
ls -1t releases | grep -v -x -e "$cur" -e "$before" | tail -n +4 | while read -r old; do rm -rf "releases/$old"; done
echo "website: $REL is live"
EOF
} | server
