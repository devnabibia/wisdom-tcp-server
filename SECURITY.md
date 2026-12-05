# Security Policy

## Supported deployment baseline

- Use TLS for traffic that crosses an untrusted network. Configure both
  `TLS_CERT_FILE` and `TLS_KEY_FILE` on the server and set
  `TLS_SERVER_NAME` on the client.
- Keep the metrics listener private or restrict it with a firewall. It exposes
  operational counters and health status without authentication.
- Set sensible `MAX_CONNECTIONS` and `MAX_CONNECTIONS_PER_IP` values for the
  host's resource limits.
- Put the service behind network-level filtering and upstream DDoS protection.
- Do not treat Proof-of-Work as authentication or as a complete DDoS defense.

## Reporting a vulnerability

Please do not publish exploitable details in a public issue. Contact the
repository maintainer privately through GitHub's security advisory feature.
