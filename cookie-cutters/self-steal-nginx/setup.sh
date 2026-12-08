#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
MARKER_FILE="${MARKER_FILE:-/usr/local/etc/xray/.self-steal-nginx}"
NGINX_SITE_MARKER="# managed by cookie-cutters/self-steal-nginx/setup.sh"
XRAY_TEMPLATE_NAME="${XRAY_TEMPLATE_NAME:-server-xhttp.template.json}"
XRAY_CONFIG="${XRAY_CONFIG:-/usr/local/etc/xray/config.json}"
XRAY_KEYPAIR="${XRAY_KEYPAIR:-/usr/local/etc/xray/keypair.json}"
XRAY_TEMPLATE_DIR="${XRAY_TEMPLATE_DIR:-/usr/local/etc/xray-builder}"
NGINX_SITES_AVAILABLE="${NGINX_SITES_AVAILABLE:-/etc/nginx/sites-available}"
NGINX_SITES_ENABLED="${NGINX_SITES_ENABLED:-/etc/nginx/sites-enabled}"
LETSENCRYPT_LIVE="${LETSENCRYPT_LIVE:-/etc/letsencrypt/live}"

DOMAIN=""
EMAIL=""
CLIENT_USER=""
FORCE=0
WEB_ROOT="${WEB_ROOT:-}"
XRAY_BUILDER=""
SHARE_LINK=""
TMP_XRAY_CONFIG=""
TMP_XRAY_KEYPAIR=""
OLD_CONFIG_BACKUP=""
OLD_KEYPAIR_BACKUP=""
HAD_CONFIG=0
HAD_KEYPAIR=0
XRAY_CONFIG_INSTALLED=0

die() {
    printf 'error: %s\n' "$*" >&2
    rollback_xray || true
    exit 1
}

log() {
    printf '==> %s\n' "$*"
}

warn() {
    printf 'warning: %s\n' "$*" >&2
}

usage() {
    cat <<'EOF'
Usage: setup.sh -d DOMAIN [-e EMAIL] [-u USER] [--force]

Install a self-steal Xray server: Xray owns :443 with VLESS + XHTTP + REALITY,
and nginx serves the decoy site on 127.0.0.1:8443.

Options:
  -d, --domain DOMAIN   Domain whose A record points at this host (required)
  -e, --email EMAIL     Let's Encrypt account email (optional)
  -u, --user USER       First client comment (default: default); its link is printed
      --force           Replace a foreign nginx site or Xray config
  -h, --help            Show this help
EOF
}

parse_args() {
    while [ $# -gt 0 ]; do
        case "$1" in
            -d|--domain)
                [ $# -ge 2 ] || die "$1 requires a value"
                DOMAIN=$2
                shift 2
                ;;
            -e|--email)
                [ $# -ge 2 ] || die "$1 requires a value"
                EMAIL=$2
                shift 2
                ;;
            -u|--user)
                [ $# -ge 2 ] || die "$1 requires a value"
                CLIENT_USER=$2
                shift 2
                ;;
            --force)
                FORCE=1
                shift
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            --)
                shift
                break
                ;;
            *)
                die "unknown argument: $1"
                ;;
        esac
    done

    [ -n "$DOMAIN" ] || die "--domain is required"
}

validate_domain() {
    local domain
    domain=$(printf '%s' "$DOMAIN" | tr '[:upper:]' '[:lower:]')
    [ -n "$domain" ] || die "domain is empty"
    [ "${#domain}" -le 253 ] || die "domain is too long"
    case "$domain" in
        *..*|.*|*.)
            die "invalid domain: $domain"
            ;;
    esac
    if ! [[ "$domain" =~ ^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$ ]]; then
        die "invalid domain: $domain"
    fi
    DOMAIN=$domain
}

find_xray_builder() {
    if command -v xray-builder >/dev/null 2>&1; then
        XRAY_BUILDER=$(command -v xray-builder)
    elif [ -x "$SCRIPT_DIR/../../xray-builder" ]; then
        XRAY_BUILDER="$SCRIPT_DIR/../../xray-builder"
    else
        die "xray-builder not found; install it from the repository root with 'sudo bash install.sh' or add it to PATH"
    fi

    local help
    help=$("$XRAY_BUILDER" setup --help 2>&1 || true)
    grep -q -- '--template' <<<"$help" ||
        die "xray-builder at $XRAY_BUILDER is missing 'setup --template'; rebuild it from this checkout"
    grep -q -- '--port' <<<"$help" ||
        die "xray-builder at $XRAY_BUILDER is missing 'setup --port'; rebuild it from this checkout"
}

backup_file() {
    local path=$1
    [ -e "$path" ] || return 0

    local backup
    backup="${path}.bak.$(date +%Y%m%d%H%M%S)"
    cp -a -- "$path" "$backup"
    log "backed up $path to $backup"
}

port_listener() {
    ss -H -ltnp "sport = :$1" 2>/dev/null || true
}

wait_for_listener() {
    local port=$1
    local tries=${2:-20}
    local i=0
    while [ "$i" -lt "$tries" ]; do
        if ss -H -ltn "sport = :$port" | grep -q .; then
            return 0
        fi
        sleep 0.5
        i=$((i + 1))
    done
    return 1
}

cleanup_file() {
    if [ -n "${1:-}" ]; then
        rm -f -- "$1"
    fi
}

cleanup() {
    cleanup_file "$TMP_XRAY_CONFIG"
    cleanup_file "$TMP_XRAY_KEYPAIR"
    cleanup_file "$OLD_CONFIG_BACKUP"
    cleanup_file "$OLD_KEYPAIR_BACKUP"
}

rollback_xray() {
    if [ "$XRAY_CONFIG_INSTALLED" -ne 1 ]; then
        return 0
    fi
    XRAY_CONFIG_INSTALLED=0

    if [ "$HAD_CONFIG" -eq 1 ]; then
        cp -a -- "$OLD_CONFIG_BACKUP" "$XRAY_CONFIG"
    else
        rm -f -- "$XRAY_CONFIG"
    fi
    if [ "$HAD_KEYPAIR" -eq 1 ]; then
        cp -a -- "$OLD_KEYPAIR_BACKUP" "$XRAY_KEYPAIR"
    else
        rm -f -- "$XRAY_KEYPAIR"
    fi

    if [ "$HAD_CONFIG" -eq 1 ]; then
        systemctl restart xray || true
        warn "restored the previous Xray config and keypair"
    else
        systemctl stop xray || true
        warn "removed the new Xray config; there was no previous config to restore"
    fi
}

on_error() {
    local rc=$?
    rollback_xray || true
    exit "$rc"
}

preflight() {
    [ "$(id -u)" -eq 0 ] || die "must run as root"
    command -v apt-get >/dev/null 2>&1 || die "apt-get is required (Debian/Ubuntu only)"
    command -v systemctl >/dev/null 2>&1 || die "systemd is required"

    validate_domain
    find_xray_builder

    local client_template="$XRAY_TEMPLATE_DIR/client.template.json"
    [ -f "$client_template" ] ||
        die "missing $client_template; install xray-builder templates with 'sudo bash install.sh'"

    local server_template="$XRAY_TEMPLATE_DIR/$XRAY_TEMPLATE_NAME"
    [ -f "$server_template" ] ||
        die "missing $server_template; install xray-builder templates with 'sudo bash install.sh'"

    local xray_installed=1
    if ! command -v xray >/dev/null 2>&1; then
        xray_installed=0
        log "Xray is not installed; it will be installed"
    fi

    local xray_config="$XRAY_CONFIG"
    if [ -e "$xray_config" ] && [ ! -e "$MARKER_FILE" ]; then
        [ "$FORCE" -eq 1 ] ||
            die "existing Xray config at $xray_config is not managed by this script; re-run with --force to back it up and replace it"
        backup_file "$xray_config"
    fi
    if [ -e "$MARKER_FILE" ] && [ -e "$xray_config" ]; then
        warn "re-running on a managed install: keypair, users, and the XHTTP path will be replaced; existing share links will stop working"
    fi

    local site="$NGINX_SITES_AVAILABLE/$DOMAIN.conf"
    if [ -e "$site" ] && ! grep -qF "$NGINX_SITE_MARKER" "$site"; then
        [ "$FORCE" -eq 1 ] ||
            die "existing nginx site at $site is not managed by this script; re-run with --force to back it up and replace it"
        backup_file "$site"
    fi

    local owner
    owner=$(port_listener 443)
    if [ -n "$owner" ] && ! grep -q 'xray' <<<"$owner"; then
        die "port 443 is already in use: $owner"
    fi
    owner=$(port_listener 80)
    if [ -n "$owner" ] && ! grep -q 'nginx' <<<"$owner"; then
        die "port 80 is already in use: $owner"
    fi
    owner=$(port_listener 8443)
    if [ -n "$owner" ] && ! grep -q 'nginx' <<<"$owner"; then
        die "port 8443 is already in use: $owner"
    fi
    owner=$(port_listener 8080)
    if [ -n "$owner" ] && ! grep -q 'xray' <<<"$owner"; then
        die "port 8080 is already in use: $owner"
    fi

    if ! getent hosts "$DOMAIN" >/dev/null 2>&1; then
        warn "DNS for $DOMAIN does not resolve; certificate issuance will fail"
    fi
    if getent ahostsv6 "$DOMAIN" >/dev/null 2>&1; then
        warn "$DOMAIN has an IPv6 address; this recipe listens for Xray on IPv4 only"
    fi

    mkdir -p -- "$(dirname -- "$XRAY_CONFIG")"
    mkdir -p -- "$(dirname -- "$MARKER_FILE")"
    printf '%s\n' "$DOMAIN" > "$MARKER_FILE"
    log "claimed $xray_config for $DOMAIN"
    log "Xray installed: $xray_installed"
}

install_packages() {
    log "installing packages"
    apt-get update
    DEBIAN_FRONTEND=noninteractive apt-get install -y \
        nginx certbot curl ca-certificates openssl
}

install_xray() {
    if ! command -v xray >/dev/null 2>&1; then
        log "installing Xray"
        local installer
        installer=$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh) ||
            die "failed to download the Xray installer"
        bash -c "$installer" @ install
    fi
    systemctl enable xray
}

strip_ipv6_listen() {
    if [ -e /proc/net/if_inet6 ]; then
        return 0
    fi
    sed -i '/listen \[::\]:80;/d' "$1"
}

write_decoy_site() {
    WEB_ROOT="${WEB_ROOT:-/var/www/$DOMAIN}"
    mkdir -p "$WEB_ROOT"

    if [ ! -e "$WEB_ROOT/index.html" ]; then
        cat > "$WEB_ROOT/index.html" <<EOF
<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>$DOMAIN</title></head>
<body><h1>$DOMAIN</h1><p>This is a placeholder page. Replace it with real site content.</p></body>
</html>
EOF
        warn "wrote a placeholder page to $WEB_ROOT/index.html; replace it with real site content"
    fi
}

nginx_bootstrap() {
    local site="$NGINX_SITES_AVAILABLE/$DOMAIN.conf"

    if [ -f "$LETSENCRYPT_LIVE/$DOMAIN/fullchain.pem" ] &&
        [ -f "$site" ] &&
        grep -qF "$NGINX_SITE_MARKER" "$site" &&
        grep -q 'listen 127.0.0.1:8443 ssl http2;' "$site"; then
        log "existing final nginx site found; skipping the :80 bootstrap"
        return 0
    fi

    log "bootstrapping nginx on :80"

    cat > "$site" <<EOF
$NGINX_SITE_MARKER
server {
    listen 80;
    listen [::]:80;
    server_name $DOMAIN;

    location ^~ /.well-known/acme-challenge/ {
        root $WEB_ROOT;
        default_type text/plain;
        try_files \$uri =404;
    }

    location / {
        return 301 https://\$host\$request_uri;
    }
}
EOF

    strip_ipv6_listen "$site"
    ln -sfn -- "$site" "$NGINX_SITES_ENABLED/$DOMAIN.conf"
    nginx -t
    systemctl enable --now nginx
    systemctl reload nginx
}

issue_certificate() {
    log "requesting a certificate for $DOMAIN"

    local args=(
        certonly
        --webroot
        -w "$WEB_ROOT"
        -d "$DOMAIN"
        --non-interactive
        --agree-tos
        --keep-until-expiring
        --deploy-hook "systemctl reload nginx"
    )
    if [ -n "$EMAIL" ]; then
        args+=(-m "$EMAIL")
    else
        args+=(--register-unsafely-without-email)
        warn "no --email given; Let's Encrypt expiry notices will not be sent"
    fi

    certbot "${args[@]}"

    [ -f "$LETSENCRYPT_LIVE/$DOMAIN/fullchain.pem" ] ||
        die "certificate files are missing at $LETSENCRYPT_LIVE/$DOMAIN"
}

nginx_final() {
    local site="$NGINX_SITES_AVAILABLE/$DOMAIN.conf"
    log "installing the decoy nginx site"
    backup_file "$site"

    local rendered
    rendered=$(mktemp)
    {
        printf '%s\n' "$NGINX_SITE_MARKER"
        sed -e "s|__DOMAIN__|$DOMAIN|g" \
            -e "s|__WEB_ROOT__|$WEB_ROOT|g" \
            "$SCRIPT_DIR/nginx.conf"
    } > "$rendered"
    strip_ipv6_listen "$rendered"
    install -m 0644 "$rendered" "$site"
    rm -f "$rendered"

    ln -sfn -- "$site" "$NGINX_SITES_ENABLED/$DOMAIN.conf"
    nginx -t
    systemctl reload nginx
}

generate_xray_config() {
    TMP_XRAY_CONFIG=$(mktemp --suffix=.json)
    TMP_XRAY_KEYPAIR=$(mktemp --suffix=.json)

    log "generating the Xray config"
    "$XRAY_BUILDER" --no-restart \
        --config "$TMP_XRAY_CONFIG" \
        --keypair "$TMP_XRAY_KEYPAIR" \
        setup --destination "$DOMAIN" --port 443 \
        --template "$XRAY_TEMPLATE_NAME"
}

validate_xray_config() {
    xray run -test -config "$TMP_XRAY_CONFIG" ||
        die "the generated Xray config failed validation"
}

add_user_and_print_link() {
    if [ -z "$CLIENT_USER" ]; then
        CLIENT_USER="default"
        warn "no --user given; creating a client named 'default'"
    fi

    log "adding user $CLIENT_USER"
    "$XRAY_BUILDER" --no-restart \
        --config "$TMP_XRAY_CONFIG" \
        --keypair "$TMP_XRAY_KEYPAIR" \
        --user "$CLIENT_USER" add
    SHARE_LINK=$("$XRAY_BUILDER" \
        --config "$TMP_XRAY_CONFIG" \
        --keypair "$TMP_XRAY_KEYPAIR" \
        --user "$CLIENT_USER" share --format link --dest "$DOMAIN")
    printf '%s\n' "$SHARE_LINK"
}

install_xray_config() {
    HAD_CONFIG=0
    HAD_KEYPAIR=0
    if [ -e "$XRAY_CONFIG" ]; then
        HAD_CONFIG=1
        OLD_CONFIG_BACKUP=$(mktemp)
        cp -a -- "$XRAY_CONFIG" "$OLD_CONFIG_BACKUP"
    fi
    if [ -e "$XRAY_KEYPAIR" ]; then
        HAD_KEYPAIR=1
        OLD_KEYPAIR_BACKUP=$(mktemp)
        cp -a -- "$XRAY_KEYPAIR" "$OLD_KEYPAIR_BACKUP"
    fi

    backup_file "$XRAY_CONFIG"
    backup_file "$XRAY_KEYPAIR"

    XRAY_CONFIG_INSTALLED=1
    install -m 0644 "$TMP_XRAY_CONFIG" "$XRAY_CONFIG"
    install -m 0644 "$TMP_XRAY_KEYPAIR" "$XRAY_KEYPAIR"

    xray run -test -config "$XRAY_CONFIG" ||
        die "the installed Xray config failed validation"
}

restart_xray() {
    log "restarting Xray"
    systemctl enable xray
    systemctl restart xray

    if ! wait_for_listener 443 20; then
        warn "Xray did not listen on 443 within 10 seconds"
        systemctl status xray --no-pager -l || true
        journalctl -u xray -n 30 --no-pager || true
        die "Xray failed to start"
    fi
}

verify() {
    log "verifying listeners"
    local port
    for port in 80 443 8443; do
        if ! wait_for_listener "$port" 20; then
            if [ "$port" != "443" ]; then
                systemctl status nginx --no-pager -l || true
            fi
            die "nothing is listening on port $port"
        fi
    done

    log "verifying the REALITY target"
    local output
    output=$(timeout 10 openssl s_client \
        -connect 127.0.0.1:8443 \
        -servername "$DOMAIN" \
        -tls1_3 -alpn h2 -verify_return_error </dev/null 2>&1 || true)
    grep -q 'ALPN protocol: h2' <<<"$output" ||
        die "nginx did not negotiate HTTP/2 on 127.0.0.1:8443"
    grep -q 'Verify return code: 0 (ok)' <<<"$output" ||
        die "nginx did not present a verified certificate for $DOMAIN"

    log "verifying the public fallback"
    local code
    code=$(curl -fsS --resolve "$DOMAIN:443:127.0.0.1" \
        -o /dev/null -w '%{http_code}' "https://$DOMAIN/" || true)
    [ "$code" = "200" ] ||
        die "public fallback through :443 returned ${code:-no response}"

    log "checking certificate renewal"
    certbot renew --dry-run || warn "certbot renew --dry-run failed; check renewal separately"
}

summary() {
    log "setup complete"
    printf 'domain:       %s\n' "$DOMAIN"
    printf 'xray config:  %s\n' "$XRAY_CONFIG"
    printf 'decoy root:   %s\n' "$WEB_ROOT"
    printf 'renewal:      certbot timer, reload nginx deploy hook\n'
    if [ -n "$SHARE_LINK" ]; then
        printf 'share link:   %s\n' "$SHARE_LINK"
        warn "the share link contains credentials; do not paste it into shared logs"
    else
        printf 'add a user:   xray-builder --user alice add\n'
        printf 'share link:   xray-builder --user alice share --dest %s\n' "$DOMAIN"
    fi
}

main() {
    parse_args "$@"
    preflight
    install_packages
    install_xray
    write_decoy_site
    nginx_bootstrap
    issue_certificate
    nginx_final
    generate_xray_config
    add_user_and_print_link
    validate_xray_config
    install_xray_config
    restart_xray
    verify
    summary
}

trap on_error ERR
trap cleanup EXIT

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
    main "$@"
fi
