# terraform-provider-opnsense

Terraform provider for managing OPNsense appliances through the OPNsense REST/MVC API.

<!-- badges-start -->
[![DevRail compliant](https://devrail.dev/images/badge.svg)](https://devrail.dev)
[![License: MPL-2.0](https://img.shields.io/badge/License-MPL--2.0-brightgreen.svg)](LICENSE)
<!-- badges-end -->

## Quick Start

```hcl
terraform {
  required_providers {
    opnsense = {
      source = "matthew-on-git/opnsense"
    }
  }
}

provider "opnsense" {
  uri        = "https://opnsense.example.com"
  api_key    = var.opnsense_api_key
  api_secret = var.opnsense_api_secret
}
```

Credentials can also be supplied with `OPNSENSE_URI`, `OPNSENSE_API_KEY`, `OPNSENSE_API_SECRET`, and `OPNSENSE_ALLOW_INSECURE`. Retry behavior can be tuned with the `retries`, `min_backoff`, and `max_backoff` provider arguments or the `OPNSENSE_RETRIES`, `OPNSENSE_MIN_BACKOFF`, and `OPNSENSE_MAX_BACKOFF` environment variables.

## Support

The current implementation exposes 108 resources, 93 data sources, and one Terraform 1.10+ ephemeral resource across firewall, HAProxy, ACME, DNS/Dnsmasq, DHCP/Kea, Dynamic DNS, VPN, FRR/Quagga, interfaces, system, auth, trust, syslog, Monit, cron, and traffic shaping. Audit-derived parity claims remain evidence-gated.

See [`_bmad-output/planning-artifacts/support-matrix.md`](_bmad-output/planning-artifacts/support-matrix.md) for the current Supported / Coming / Needs research / Upstream-blocked product matrix. Confirmed upstream blockers are summarized in [`docs/upstream-blocked.md`](docs/upstream-blocked.md).

## Usage

The Makefile is the universal execution interface. Every target produces consistent behavior whether invoked by a developer, CI pipeline, or AI agent.

| Target | Purpose |
|---|---|
| `make help` | Show available targets (default) |
| `make lint` | Run all linters for declared languages |
| `make format` | Run all formatters for declared languages |
| `make fix` | Auto-fix formatting issues in-place |
| `make test` | Run project test suite |
| `make security` | Run language-specific security scanners |
| `make scan` | Run universal scanning (trivy, gitleaks) |
| `make docs` | Generate documentation |
| `make check` | Run all of the above; report composite summary |
| `make install-hooks` | Install pre-commit and pre-push hooks |

All targets except `help` and `install-hooks` delegate to the dev-toolchain Docker container (`ghcr.io/devrail-dev/dev-toolchain:1.12.24`).

## Documentation

Registry documentation is generated with `tfplugindocs` into `docs/`. The provider index documents authentication, minimum OPNsense version, permissions, support status, and migration/import guidance.

For brownfield appliance migration, see [`docs/migration-import.md`](docs/migration-import.md) for dependency-ordered import examples and no-change plan troubleshooting.

## Contributing

See [DEVELOPMENT.md](DEVELOPMENT.md) for development standards, coding conventions, and contribution guidelines.

This project follows [Conventional Commits](https://www.conventionalcommits.org/). All commits use the `type(scope): description` format.

## License

This project is licensed under MPL-2.0. See [LICENSE](LICENSE) for details.
