# Running behind a tunnel

A tunnel lets the internet reach PressFleet without opening ports on the host: a client on the host (such as `cloudflared`) keeps an outbound connection to the provider's edge, and the edge sends visitors' requests down it. This suits a server at home or in an office, behind NAT, or one you'd rather not expose at all.

PressFleet works behind a tunnel today, with the routing below and a few [known limitations](#known-limitations). First-class support, which removes the limitations, is tracked in the [Tunnels and Edge Proxies milestone](https://github.com/rchouinard/pressfleet/milestone/11) ([#405](https://github.com/rchouinard/pressfleet/issues/405)).

This page covers the Docker Compose install. Read [Preparing the host](host-preparation.md) first; its port and DNS sections are what this page changes.

## How it fits together

```
visitor ──HTTPS──▶ provider's edge ──tunnel──▶ cloudflared (on the host)
                   (edge certificate)             │
                                                  ├─ /.well-known/acme-challenge/*  ──▶ Traefik :80
                                                  └─ everything else  ──HTTPS──▶ Traefik :443
                                                                                 (PressFleet's certificates)
```

Traefik still terminates TLS and still gets certificates from Let's Encrypt: the dashboard and custom domains with HTTP-01, previews with HTTP-01 or the [DNS-01 wildcard](host-preparation.md#optional-a-wildcard-certificate). The edge has certificates of its own for visitors. Whatever the provider, the tunnel needs two rules, in this order:

1. **ACME challenges to port 80.** Requests for `/.well-known/acme-challenge/` on any host name go to `http://localhost:80`, where Traefik answers Let's Encrypt's HTTP-01 challenges.
2. **Everything else to port 443.** Other requests go to `https://localhost:443`, with the visitor's host name as the TLS server name (SNI), and without verifying the certificate. The hop never leaves the host, and Traefik serves its self-signed default certificate until Let's Encrypt has issued the real one.

Don't send everything to port 80. Traefik redirects plain HTTP to HTTPS there, the browser follows the redirect to the edge, and the edge sends it to port 80 again: a redirect loop. The tunnel must also pass the original `Host` header through, which every common tunnel does by default.

## Cloudflare Tunnel

### Locally or remotely managed

A Cloudflare tunnel gets its routing rules (ingress rules) from one of two places, and it matters which:

- **Locally managed:** created with `cloudflared tunnel create <name>`. The rules live in `config.yml` on the host.
- **Remotely managed:** created in the Cloudflare Zero Trust dashboard. The rules are routes in the dashboard, under the tunnel's public hostnames.

A locally managed tunnel run without a `config.yml` connects normally but has no rules, and answers `503` with an empty body for every request. `cloudflared`'s log says so when it starts:

```
WRN No ingress rules were defined in provided config (if any) nor from the cli, cloudflared will return 503 for all incoming HTTP requests
```

That happens when a tunnel created on the command line is run with a token (`cloudflared tunnel run --token-file ...`, as `cloudflared service install` sets it up) and nothing else.

### Locally managed: `config.yml`

Write `/etc/cloudflared/config.yml` (one of the paths `cloudflared` reads by default, also when it runs with a token):

```yaml
ingress:
  # Optional: SFTP and database sessions; see "SFTP and database sessions" below.
  # - hostname: sftp.agency.example
  #   service: ssh://localhost:2222

  # Let's Encrypt HTTP-01 challenges go to Traefik's plain-HTTP entry point.
  - path: ^/\.well-known/acme-challenge/
    service: http://localhost:80

  # Every other host name routed to this tunnel goes to PressFleet's Traefik.
  - service: https://localhost:443
    originRequest:
      matchSNItoHost: true   # present the visitor's host name as SNI
      noTLSVerify: true      # loopback hop; self-signed until ACME succeeds
```

The last rule has no `hostname`, so it catches every host name routed to the tunnel: the dashboard, previews, and every client domain you add later, with no change here. Check the file, then restart the service:

```sh
sudo cloudflared tunnel --config /etc/cloudflared/config.yml ingress validate
sudo cloudflared tunnel --config /etc/cloudflared/config.yml ingress rule https://fleet.agency.example/
sudo systemctl restart cloudflared
sudo journalctl -u cloudflared -n 20   # no "No ingress rules" warning; "Registered tunnel connection"
```

`ingress rule` prints the rule a URL matches; try one ACME challenge URL (`http://fleet.agency.example/.well-known/acme-challenge/test`) too.

### Remotely managed: dashboard routes

Add the same two rules as routes on the tunnel, for each host name: the dashboard domain, the preview wildcard (`*.preview.agency.example`), and each client domain as it goes live. For each, first the challenge route:

- **Path:** `^/\.well-known/acme-challenge/`
- **Service:** `HTTP`, `localhost:80`

then the route for everything else:

- **Path:** empty
- **Service:** `HTTPS`, `localhost:443`
- **Additional application settings, TLS:** turn on **No TLS Verify** and **Match SNI to Host**.

Routes are matched in order, so the challenge route must come first. A remotely managed tunnel has no catch-all for host names you haven't listed, so add each client domain before it goes live.

### DNS

Each host name points at the tunnel with a proxied `CNAME` to `<tunnel-UUID>.cfargotunnel.com`:

```sh
cloudflared tunnel route dns <tunnel> fleet.agency.example
cloudflared tunnel route dns <tunnel> '*.preview.agency.example'
```

`cloudflared tunnel route dns` writes only to the zone you authorized at `cloudflared tunnel login`. For other zones, add the `CNAME` in the Cloudflare dashboard, proxied. `cloudflared tunnel list` prints the UUID.

**Client domains** must be zones in the same Cloudflare account as the tunnel, because a `cfargotunnel.com` target only works from a proxied record in that account. A client whose DNS is elsewhere needs to move the zone to your account, or you need Cloudflare for SaaS (custom hostnames). Create the record before going live.

### Edge certificates and the preview domain

Cloudflare's free edge certificate (Universal SSL) covers a zone's apex and **one level** of subdomains: `agency.example` and `*.agency.example`, but not `*.preview.agency.example`. With a preview base domain two levels down, visitors get a TLS handshake failure from the edge, before the request reaches the host, even though Traefik has a valid wildcard certificate. Either:

- use a preview base domain one level down that the free certificate covers, ideally a zone of its own (`agency-preview.example`), since the [DNS section](host-preparation.md#dns) recommends dedicating the preview base domain to PressFleet; or
- order an edge certificate that covers the deeper wildcard (Advanced Certificate Manager, or Total TLS).

Using the apex of your main zone (`agency.example`) also works, but then the wildcard answers for every name without a record of its own, and a site whose slug matches an existing record (`www`, `mail`, the dashboard's name) can't be reached on its preview domain, since explicit records win.

### Installing behind the tunnel

Set up the tunnel's rules and the DNS records **before** `pressfleet init`, so the dashboard's certificate can be issued at once. Then:

- **`doctor`** can't see Cloudflare's addresses on the host, so the dashboard and preview DNS checks warn ("could not verify it points here") instead of passing. That is expected; they don't stop `init`, and `--skip-preflight` isn't needed for it. Leave `public_ip` unset.
- **If the dashboard shows a certificate warning,** Traefik couldn't get its certificate before the tunnel was routed. Traefik doesn't retry a failed certificate until it restarts: fix the routing, then `pfc restart traefik` ([`pfc`](operating.md)). `pfc logs traefik | grep -i acme` shows the result.
- **Going live:** the DNS check compares the domain's addresses with the host's, which Cloudflare's addresses don't match. Tick **Skip the DNS check** in the **Go live** dialog (API: `"skip_dns_check": true`). Make sure the domain's record and, for a remotely managed tunnel, its routes are in place first: the check is what would have caught a missing one.

### Closing direct access

A tunnel makes inbound ports unnecessary, but PressFleet still publishes ports 80 and 443 on every interface. Behind a home or office router, don't forward them. On a cloud server, close them in the provider's firewall (security group). Host firewalls such as `ufw` don't apply to Docker-published ports ([Docker and host firewalls](host-preparation.md#firewall-and-ports)). Check from outside the host that `curl -I http://<host's public IP>/` fails. #405 adds a setting to publish them on loopback only.

### SFTP and database sessions

The [SFTP gateway](configuration.md#sftp-gateway) and [database sessions](configuration.md#database-sessions) speak SSH on `sftp.port` (2222), which a proxied Cloudflare record can't carry, so the command the dashboard shows (`sftp -P 2222 <site>@<dashboard domain>`) won't connect. Three ways to reach it:

**1. Through the tunnel, with `cloudflared` on each developer's machine.** Route a host name outside the preview wildcard to the gateway, as the first rule in `config.yml` (or as a route with service `SSH`, `localhost:2222`):

```yaml
  - hostname: sftp.agency.example
    service: ssh://localhost:2222
```

and point its DNS at the tunnel (`cloudflared tunnel route dns <tunnel> sftp.agency.example`). Developers install `cloudflared` and connect through it:

```sh
sftp -o ProxyCommand='cloudflared access ssh --hostname %h' <site-slug>@sftp.agency.example
ssh -N -L 3307:mariadb:3306 -o ProxyCommand='cloudflared access ssh --hostname %h' <site-slug>@sftp.agency.example
```

or put it in `~/.ssh/config` once:

```
Host sftp.agency.example
  ProxyCommand cloudflared access ssh --hostname %h
```

Graphical clients that can't run a proxy command (FileZilla, Cyberduck, TablePlus) connect to a local listener instead:

```sh
cloudflared access tcp --hostname sftp.agency.example --url localhost:2222
# then connect the client to localhost:2222
```

Without a Cloudflare Access application on the host name, anyone with `cloudflared` can reach the gateway, which still requires a registered SSH key. Add an Access application with a policy for your developers to put a sign-in in front of it; `cloudflared` opens the browser to sign in.

**2. Over a private network.** With Cloudflare WARP or Tailscale, developers connect to the host's private or tailnet address on port 2222 with any client and no proxy command. For WARP, route the host's private address through the tunnel with `cloudflared tunnel route ip add <host IP>/32 <tunnel>`, enroll developers' devices in your Zero Trust organization, and, for a locally managed tunnel, turn on private routing in `config.yml`:

```yaml
warp-routing:
  enabled: true
```

**3. Directly.** Keep port 2222 reachable, ideally only from developers' addresses, as on a host without a tunnel. This is the only way the audit log sees developers' real addresses.

With 1 and 2, the dashboard's SFTP and database session commands still name `<dashboard domain>:2222`; developers substitute their own host name and port. Through `cloudflared`, the audit log records the tunnel's address for SFTP connections instead of the developer's.

## Other tunnels and edges

The two rules in [How it fits together](#how-it-fits-together) are what any provider needs.

- **ngrok and other HTTP tunnels:** route challenge paths to port 80 and everything else to 443 as above, keeping the `Host` header and setting the SNI to the visitor's host name. Each host name, including the preview wildcard and every client domain, has to be a domain the provider serves for you, which may need a paid plan.
- **TLS passthrough tunnels** (ngrok TLS endpoints, HAProxy in TCP mode): send port 443 to Traefik's 443 untouched, and plain HTTP on port 80 to Traefik's 80, so HTTP-01 still works. Traefik then serves its own certificates to visitors. PressFleet doesn't yet accept the PROXY protocol, so every visitor's address is the tunnel's (#405).
- **A CDN with proxied DNS** (Cloudflare's orange cloud pointing at the host's public IP): not a tunnel, so ports 80 and 443 stay open, but the DNS check and the client address behave as described below.
- **Tailscale:** Funnel only serves `*.ts.net` names, so it can't serve the dashboard domain, previews, and client domains. A tailnet is a good way to reach the [SFTP gateway](#sftp-and-database-sessions) privately. A dashboard reachable only on the tailnet can't get its HTTP-01 certificate, because Let's Encrypt validates from the internet.

## Known limitations

Until first-class support lands ([#405](https://github.com/rchouinard/pressfleet/issues/405)):

| Area | Behind a tunnel |
| --- | --- |
| **Visitors' addresses** | Traefik trusts no forwarded headers, so every request arrives from the platform network's gateway (`10.200.2.1` with the default address pools). WordPress's [login rate limit](configuration.md#wordpress-security-set) (10 a minute per address) is then shared by every visitor of a site, so a burst of failed logins from anyone briefly blocks logins for everyone. The dashboard's login throttle, the audit log, sessions, and access logs show the gateway too. |
| **`doctor`** | The dashboard and preview DNS checks warn. They can't tell whether a host name actually reaches the platform. |
| **Go-live and aliases** | The DNS check has to be skipped, so nothing checks that a new domain is routed to the tunnel before the job runs. If the certificate then fails, fix the route and `pfc restart traefik`. |
| **Uptime and TLS checks** | The [checks](configuration.md#uptime-and-tls-checks) request each site's public URL from the host, through the edge. The certificate-expiry metric then reports the edge's certificate, not Traefik's, so the **TLS certificate expiring** alert doesn't watch the certificates PressFleet renews; the **renewal failing** alert still does. An edge access policy or bot protection that blocks the host's own requests makes sites look down. |
| **SFTP** | The dashboard's commands name the dashboard domain and `sftp.port` ([above](#sftp-and-database-sessions)). |

## Troubleshooting

| Symptom | Likely cause and fix |
| --- | --- |
| Every host name answers `503` with an empty body | The tunnel has no ingress rules: see [Locally or remotely managed](#locally-or-remotely-managed). |
| `502 Bad Gateway`, or Cloudflare's "unable to reach the origin" page | `cloudflared` can't reach Traefik. Check `pfc ps` and that the rules name `localhost:80` and `localhost:443`. |
| The browser reports too many redirects | Everything is sent to port 80. Send all but the challenge path to `https://localhost:443`. |
| A TLS handshake failure from the edge, while the host's certificate is fine | The edge certificate doesn't cover the name, typically `*.preview.agency.example` on the free plan: see [Edge certificates](#edge-certificates-and-the-preview-domain). |
| Traefik's self-signed certificate, and `Invalid response from http://<domain>/.well-known/acme-challenge/...: 503` in its log | The challenge reached the tunnel before it had rules for the domain. Fix the routing, then `pfc restart traefik`. |
| The wildcard certificate fails with `failed to create TXT record ... An identical record already exists` | An earlier attempt was interrupted (for example, Traefik restarted mid-challenge) and left `_acme-challenge` TXT records behind, and Let's Encrypt reused its pending authorization. The failed attempt cancels that authorization, so `pfc restart traefik` gets a new one and succeeds. Delete the leftover TXT records in the zone afterwards. |
| `404` on a preview name | No site has that slug. Expected. |

More in [Troubleshooting](troubleshooting.md#certificates-and-acme).
