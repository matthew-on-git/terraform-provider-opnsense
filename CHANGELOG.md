# Changelog

All notable changes to the OPNsense Terraform provider are documented here, following the [Terraform provider changelog format](https://developer.hashicorp.com/terraform/plugin/best-practices/versioning).

## [0.36.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.35.0...v0.36.0) (2026-12-29)


### Features

* **firmware:** install plugins and manage LLDP settings ([c11a4df](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/c11a4dfd9245812335bc0510bdb94da0185c85e5))
* **firmware:** install plugins and manage LLDP settings ([11f6e66](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/11f6e66d87559db908f3d5faac1df0fb4b57a4b4))

## [0.35.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.34.0...v0.35.0) (2026-12-28)


### Features

* **firewall:** manage DNAT no-redirect and filter association ([547dbd2](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/547dbd2dd5f618b50074194240d4516262d3ee40))

## [0.34.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.33.1...v0.34.0) (2026-12-28)


### Features

* **iface:** create interface assignments from an existing device ([90d647e](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/90d647ed4898d19adfe3bc0f82fb28abe72f6693))
* **iface:** create interface assignments from an existing device ([a841ae5](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/a841ae5929437eb96ab1b43f426c5e73fef2fa1f))

## [0.33.1](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.33.0...v0.33.1) (2026-12-17)


### Bug Fixes

* clear security scan and gateway hotfix gate ([a580002](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/a580002a4a546b914bc19aa7786d23161206b3cd))
* **kea:** accept stable hotfix firmware versions ([4e8733b](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/4e8733bce1f40bcbdf9f198af6a4aaa3f1339583))
* **kea:** accept stable hotfix firmware versions ([03287fa](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/03287faa3aa6e5b6883b64be32f6c2d93859a8ea))
* **security:** upgrade Go and x/net for current advisories ([397747c](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/397747cd7fab5977b21f50dc0532008f868217da))
* **system:** accept stable hotfix versions for gateway groups ([390b03d](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/390b03d223e69f59e125b50a6f14041ca11e8b7b))

## [0.33.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.32.1...v0.33.0) (2026-11-29)


### Features

* **trust:** gate keyless CA lifecycle on installed package revision ([c76202e](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/c76202ee6408592a2ef07e705fdf9441ae9e4b96))

## [0.32.1](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.32.0...v0.32.1) (2026-11-29)


### Bug Fixes

* **firewall:** allow JSON URL alias refresh intervals ([362b4b1](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/362b4b122fec2538b8222c2cb2ed97a2b7405a1f))

## [0.32.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.31.1...v0.32.0) (2026-11-25)


### Features

* **unbound:** add read-only general lookup ([aa8fda0](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/aa8fda00b28c7edf87e6d53208cf58bfe8f68ed3))
* **unbound:** add read-only general lookup ([1db2db2](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/1db2db2c6d2b3c9a94001720b673cd4ba753638a))

## [0.31.1](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.31.0...v0.31.1) (2026-11-24)


### Bug Fixes

* **wireguard:** preserve omitted peer PSK intent ([84d138d](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/84d138d20568e959c63e4ed83a68e909f099ba25))

## [0.31.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.30.0...v0.31.0) (2026-11-22)


### Features

* **unbound:** add read-only DNSBL lookup ([e7fe288](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/e7fe288842e8507edf1ab22282647c2ce8de669d))
* **unbound:** add read-only DNSBL lookup ([8829b1e](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/8829b1e87a128a44bf9da63f6a9c1290bd1c152a))

## [0.30.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.29.0...v0.30.0) (2026-11-21)


### Features

* **iface:** extend interface assignment controls ([8dbe0dd](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/8dbe0ddd9da0211d7987794ba1b79e335db8e3d3))
* **quagga:** add read-only static lookup ([98ae8d8](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/98ae8d8bcaa49af4cff39ebf11a91a52c584de5b))
* **quagga:** add read-only static lookup ([430143c](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/430143c337d7120d711dbb8d2e213c86a090b849))


### Bug Fixes

* **quagga:** support os-frr 2.1 compatibility ([fbb93a7](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/fbb93a78e58c299527ea9320131772a758a05e11))

## [0.29.0](https://github.com/matthew-on-git/terraform-provider-opnsense/compare/v0.28.0...v0.29.0) (2026-11-21)


### Features

* **quagga:** add read-only RIP lookup ([41578ab](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/41578ab2bccabb299e6e01b0f4b44d175e1e37ad))
* **quagga:** add read-only RIP lookup ([c386e5b](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/c386e5bdd7415ab5d1676e5c7bcdf51ee8f547a5))
* **system:** manage gateway monitoring controls ([869c225](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/869c225608d2521fab3ce45fc8cd19a957f3a1ef))


### Bug Fixes

* **dnsmasq:** preserve explicit client ID clears ([2e6924f](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/2e6924f50151aa79a7f1dc0bfbfa27af87217528))
* **firewall:** normalize empty alias content ([94a4a0a](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/94a4a0aa9e4de453165dd4a3e8dfd934fe5d5b9b))
* **unbound:** preserve unset advanced tuning defaults ([6645414](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/6645414e0af4024a9c22ca17f643fe577adf5ab8))
* **unbound:** support empty-domain global forwarders ([cdf560a](https://github.com/matthew-on-git/terraform-provider-opnsense/commit/cdf560a313888aa9860622c40a80a511e394daf1))

## 0.28.0 (2026-11-16)

FEATURES:

* Add a read-only `opnsense_quagga_ospf_general` lookup for the existing singleton. It reads the stable OSPF GET, requires identity `ospf`, and publishes only the public resource allowlist that the released OSPF node returns: enabled, router ID, cost reference, adjacency logging, default-route origination, origination metric, and CARP demote. A disabled flag stays false. A blank optional router ID, cost reference, or metric stays null. Literal cost reference 0 fails closed because the model minimum is 1. Literal metric 0 is a real value, not an unset sentinel. Missing required fields are not replaced with model defaults. Child arrays are not lookup state. `passive_interfaces` is absent from the released OSPF node, so it is not lookup state. The released OSPF node has no password or write-only secret.

UPGRADE NOTES:

* No OSPF general resource behavior changes. The lookup never writes or reconfigures. Identity is `ospf`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.28.0 publication path after successful main CI. v0.27.0 is already published, so this change does not append to that heading.

## 0.27.0 (2026-11-15)

FEATURES:

* Add a read-only `opnsense_quagga_ospf6_general` lookup for the existing singleton. It reads the stable OSPFv3 GET, requires identity `ospf6`, and publishes only the public resource allowlist that the released OSPFv3 node returns: enabled, router ID, default-route origination, origination metric, and CARP demote. A disabled flag stays false. A blank optional router ID or metric stays null. Literal metric 0 is a real value, not an unset sentinel. Missing required fields are not replaced with model defaults. Child arrays are not lookup state. The released OSPFv3 node has no password or write-only secret.

UPGRADE NOTES:

* No OSPFv3 general resource behavior changes. The lookup never writes or reconfigures. Identity is `ospf6`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.27.0 publication path after successful main CI. v0.26.0 is already published, so this change does not append to that heading.

## 0.26.0 (2026-11-15)

FEATURES:

* Add a read-only `opnsense_quagga_general` lookup for the existing singleton. It reads the stable FRR general GET, requires identity `general`, and publishes only the public resource allowlist that the released general node returns: enabled, profile, CARP, syslog, SNMP, syslog level, and firewall rules. A disabled flag stays false. Missing required fields are not replaced with model defaults. Volatile daemons and manual configuration are not lookup state. The released general node has no password or write-only secret.

UPGRADE NOTES:

* No FRR general resource behavior changes. The lookup never writes or reconfigures. Identity is `general`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.26.0 publication path after successful main CI. v0.25.0 is already published, so this change does not append to that heading.

## 0.25.0 (2026-11-15)

FEATURES:

* Add a read-only `opnsense_quagga_bgp_global` lookup for the existing singleton. It reads the stable BGP GET, requires identity `bgp`, and publishes only the public resource allowlist that the released general node returns: enabled, AS number, router ID, distance, graceful restart, network import check, enforce first AS, log neighbor changes, networks, and maximum paths. A disabled service stays false. A present blank router ID, distance, or maximum-paths value stays null. Missing required fields are not replaced with model defaults. Bestpath and child arrays are not lookup state. The released general node has no password or write-only secret.

UPGRADE NOTES:

* No BGP global resource behavior changes. The lookup never writes or reconfigures. Identity is `bgp`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.25.0 publication path after successful main CI. v0.24.0 is already published, so this change does not append to that heading.

## 0.24.0 (2026-11-14)

FEATURES:

* Add a read-only `opnsense_kea_dhcpv6_settings` lookup for the existing singleton. It reads the stable DHCPv6 GET, requires identity `kea-dhcpv6`, and publishes only the public resource allowlist that the released general model returns: enabled, manual configuration, interfaces, valid lifetime, and firewall rules. A disabled server stays false. A blank optional manual configuration stays null. Missing required fields are not replaced with model defaults. Socket retry, decline probation, MAC sources, lease expiry, and HA nodes are not lookup state. DHCP socket type is absent from the stable general model, so it is not lookup state and is not replaced with a default. The released general model has no password or write-only secret.

UPGRADE NOTES:

* No DHCPv6 settings resource behavior changes. The lookup never writes or reconfigures. Identity is `kea-dhcpv6`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.24.0 publication path after successful main CI. v0.23.0 is already published, so this change does not append to that heading.

## 0.23.0 (2026-11-13)

FEATURES:

* Add a read-only `opnsense_kea_dhcpv4_settings` lookup for the existing singleton. It reads the stable DHCPv4 GET, requires identity `kea-dhcpv4`, and publishes only the public resource allowlist: enabled, manual configuration, interfaces, valid lifetime, firewall rules, and DHCP socket type. A disabled server stays false. A blank optional manual configuration stays null. Missing required fields are not replaced with model defaults. Socket retry, decline probation, compatibility, lease expiry, and HA nodes are not lookup state. The released general model has no password or write-only secret.

UPGRADE NOTES:

* No DHCPv4 settings resource behavior changes. The lookup never writes or reconfigures. Identity is `kea-dhcpv4`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.23.0 publication path after successful main CI. v0.22.0 is already published, so this change does not append to that heading.

## 0.22.0 (2026-11-13)

FEATURES:

* Add a read-only `opnsense_kea_ctrl_agent` lookup for the existing singleton. It reads the stable control-agent GET, requires identity `kea-ctrl-agent`, and publishes only the public resource allowlist: enabled, listen address, and listen port. A disabled agent stays false. Missing required fields are not replaced with model defaults. The released general model has no password or write-only secret.

UPGRADE NOTES:

* No control-agent resource behavior changes. The lookup never writes or reconfigures. Identity is `kea-ctrl-agent`, not a UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.22.0 publication path after successful main CI. v0.21.0 is already published, so this change does not append to that heading.

## 0.21.0 (2026-11-13)

FEATURES:

* Add a read-only `opnsense_ipsec_psk` lookup for an existing pre-shared key UUID. The public allowlist is local identity, remote identity, key type, and description. The pre-shared key value is not lookup state. An omitted or returned secret stays absent rather than a synthetic value. Empty remote identity and description stay empty strings. A response without an identity or key type fails closed.

UPGRADE NOTES:

* No pre-shared-key resource behavior changes. The lookup never writes or reconfigures. Identity is the pre-shared-key UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.21.0 publication path after successful main CI. v0.20.0 is already published, so this change does not append to that heading.

## 0.20.0 (2026-11-12)

FEATURES:

* Add a read-only `opnsense_ipsec_key_pair` lookup for an existing key pair UUID. The public allowlist is name, key type, derived size, and fingerprint. Public and private key PEM payloads are not lookup state. An omitted private key stays absent rather than a synthetic secret. Empty derived size and fingerprint stay empty strings. A response without a name or key type fails closed.

UPGRADE NOTES:

* No key-pair resource behavior changes. The lookup never writes or reconfigures. Identity is the key-pair UUID. Fixture and protocol checks are not appliance proof. Merging this heading authorizes the automatic v0.20.0 publication path after successful main CI. v0.19.0 is already published, so this change does not append to that heading.

## 0.19.0 (2026-11-12)

FEATURES:

* Add a read-only `opnsense_interface_assignment` lookup for an existing `wan`, `lan`, or `optN` assignment. The public allowlist matches the resource contract. Device, description, MTU, hardware, tunnel, and response-only fields are not lookup state. Missing required fields, unknown names, and unsupported tunnel modes fail closed.

UPGRADE NOTES:

* No assignment resource behavior changes. The lookup never writes or reconfigures. Empty addresses stay empty strings with null prefix lengths. Identity is the assignment name, not a UUID. Live interface diagnostics remain separate data sources. Fixture and protocol checks are not appliance proof; older firmware, OpenTofu, and tunnel-mode assignments are not claimed. Merging this heading authorizes the automatic v0.19.0 publication path after successful main CI.

## 0.18.0 (2026-11-12)

FEATURES:

* Add a read-only `opnsense_dnsmasq_settings` lookup for the existing singleton. It reads the stable settings GET, requires identity `dnsmasq`, and publishes only the public resource allowlist. Empty DHCP integers stay null. Response-only `%domain`, stored `expand_hosts`, and child arrays are not lookup state.

## 0.17.0 (2026-11-11)

FEATURES:

* Add four GET-only runtime interface data sources: `opnsense_interface`, `opnsense_interface_all`, `opnsense_interfaces_overview`, and `opnsense_interfaces_overview_all`. Preserve the complete pinned public allowlist with typed optional nulls, exact device lookup, complete overview counts and deterministic collection ordering.

UPGRADE NOTES:

* No assignment/IP ownership or existing resource behavior changes. Runtime values are observations and may change between refreshes. Terraform state contains public inventory; protect state access. Configuration, wireless and arbitrary backend fields are excluded. Supported-appliance observations are separate evidence from fixture/Core checks; older firmware, OpenTofu and unobserved hardware are not claimed.

## 0.16.0 (2026-11-05)

FEATURES:

* Extend the existing FRR neighbor with 20 source-backed advanced attributes, config-owned sensitive authentication input, public password-free lookups, and peer-group strict CIDR listen ranges. Preserve existing addresses, grouped policy references, family semantics and pending activation recovery. Advanced writes require released capability or authoritative field-presence proof before mutation.

UPGRADE NOTES:

* Neighbor `remote_as` becomes Optional+Computed without changing its numeric type; mode takes precedence and peer-group inheritance remains possible. New public fields adopt on omission, while explicit false, zero weight and empty clears remain intent. Authentication is never adopted from the appliance; Sensitive state is not encryption and remote password drift cannot be proven. Existing schema-v0 migration is retained. Real legacy/OpenTofu and route-collector proof remain separate, unverified gates; this candidate does not close parent Story 31.0h. Refresh the version against published tags before merge; pending sibling changes are not dependencies.

## 0.15.0 (2026-11-05)

FEATURES:

* Extend the existing IPsec connection/child resources and UUID lookups with all 21 audited advanced controls, omission-preserving imported updates, explicit false/blank/zero handling, strict policy reads, and durable failed-activation recovery. Preserve CSV spelling/order for equivalent membership and retain all child ESP proposal selections, including combined `trap|start` startup behavior.

UPGRADE NOTES:

* No resource renames or legacy public type changes. Advanced numbers remain decimal strings; omitted advanced values adopt/preserve appliance truth without provider defaults. `ike_lifetime` is overtime grace (`over_time`), not total IKE lifetime; child `rekey_time` cannot be blank. Authentication/PSK/key ownership remains separate. The guarded 26.7.8_2 disabled-object lifecycle/activation matrix passed, including both persistent imports, all 21 lookups, drift/clears, Terraform deletion, zero leftovers, exact restoration and retirement. Negotiated IKE/packet traffic, older firmware and OpenTofu execution remain unverified; inherited legacy omission/read-completeness and proposal-order limitations remain deferred. Published through automatic tagging and GoReleaser after successful exact-merge main CI.

## 0.14.0 (Released)

FEATURES:

* Extend the existing Trust CA/certificate owners with released action-specific lifecycle contracts and a certificate UUID lookup. Preserve creation intent separately from volatile editor metadata, prevent description-only regeneration, and retain sensitive one-time keys returned by successful local-only creation. Explicit updates consume attempted action/token and retain unknown outcomes instead of replaying cryptographic operations after response loss.

UPGRADE NOTES:

* Existing resource names, UUID imports and configured certificate/private-key PEM input text remain compatible. New readable payloads are separate outputs; private material is Sensitive but remains in Terraform state. The provider conservatively rejects certificate-only CA import/update before writes, including on the patched 26.7.8_2 package where the upstream keyless condition was fixed. Keyless-CA provider support remains deferred; no substitute key or XML workaround is used. The recorded disposable 26.7.8_2 action/settings matrix passed; older-firmware and OpenTofu execution remain unverified and the Trust parent story remains open. Merging this new versioned heading enables automatic publication after successful main CI.

## 0.13.0 (Released)

FEATURES:

* Add provider-level `retries`, `min_backoff`, and `max_backoff` settings, with `OPNSENSE_RETRIES`, `OPNSENSE_MIN_BACKOFF`, and `OPNSENSE_MAX_BACKOFF` environment fallbacks, to tune retry behavior for slow or transiently failing OPNsense APIs. `retries` is a count; backoffs are whole seconds. Values must be between 1 and 2147483647. Omitted values preserve the existing 3 retries, 1 second minimum, and 30 second maximum.

UPGRADE NOTES:

* No action required. The new attributes are optional and default to the previous retry behavior.

## 0.12.0 (Released)

FEATURES:

* Add import-first `opnsense_trust_settings` resource and lookup for six audited Trust policies: omission-preserving partial updates, explicit false/empty cipher clears, durable saved/uncertain recovery without repeated set, and zero-API state-only Delete. HTTP-backed protocol evidence only; live acceptance and broader CA/certificate parity remain outstanding.

UPGRADE NOTES:

* Import the exact fixed ID `trust_settings` before applying. This owner never resets shared Trust configuration and excludes five unaudited TLS fields. Normal planning refresh may activate a pending saved change before state-only destruction.

## 0.11.0 (Released)

FEATURES:

* Extend `opnsense_interface_assignment` adoption and updates to IPv6 identity association (`idassoc6`) and legacy track-interface (`track6`), including parent interface, prefix/interface IDs, prefix range, association ID, and the legacy manual DHCPv6 override.

UPGRADE NOTES:

* Assignment adoption remains opt-in and requires an existing assignment and the expanded OPNsense API. Omitted fields preserve saved values; empty/default association settings remain distinct from explicit zero. No automatic mode migration or upstream DHCPv6 client ownership is introduced. Validate read/import with a no-change plan and test writes on a disposable interface before changing production networking.

## 0.10.1 (Released)

UPGRADE NOTES:

* NAT port-forward create/update with categories now requires read access to `/api/firewall/category/getItem/<uuid>`. Existing category UUID configuration and state remain unchanged.

BUG FIXES:

* Resolve NAT port-forward category UUIDs to names when writing the persisted `category` field, preserving UUID state and supporting explicit label clearing. Unknown or omitted categories leave existing labels unchanged; failed lookups abort before rule mutation.

## 0.10.0 (October 26, 2026)

FEATURES:

* Added `opnsense_kea_ddns_settings` resource and read-only four-field lookup for compatible stable OPNsense 26.7.7+, fixed `ddns` import identity, omission-preserving partial writes, explicit false/unknown handling, canonical durable save recovery, and zero-API state-only Delete (including pending activation; normal Core planning refresh may recover/activate first). Owns only `ddns.general` enabled/manual_config/server_ip/server_port; no manual files or DNS-delivery claim. Implementation, disabled-appliance proof, merge and publication remain separate gates.

* Added `opnsense_kea_dhcpv4_option` resource and UUID lookup for the eight stored generic-option fields on stable OPNsense 26.7.7+, with mutable unique description, omission-preserving optional intent, strict model/read validation, single-attempt writes and durable UUID-bound save/delete recovery. Ordered subnet/reservation linkage remains separate; the stored force flag is not a packet guarantee. The disabled-appliance 14-step Terraform lifecycle, 17 independent saved-field observations, in-use HTTP500 identity retention, deletion and exact restoration passed. Publication remains separately gated.

UPGRADE NOTES:

* These are independent, opt-in owners. Existing subnet/reservation option links and manual DDNS files/hooks are not adopted. DDNS create preserves omitted appliance settings; Delete abandons Terraform ownership without resetting the singleton, but normal Core planning refresh can recover/activate a pending save before Delete. Review ownership and the documented recovery boundaries before adoption.

## 0.9.0 (October 26, 2026)

FEATURES:

* Added `opnsense_system_gateway_group` resource and UUID-keyed data source for stable OPNsense 26.7.7+, with typed gateway-name tiers, immutable names, strict firmware/model/read validation and durable save/delete activation recovery. Route reconfigure does not apply PF. The 16-step isolated Terraform lifecycle, independent saved-field observations and exact cleanup/restoration passed. Populated first-tier clearing is rejected before any write because the stable API ignores it; later-tier clears are supported. Older versions, OpenTofu and actual traffic failover remain unverified.

## 0.8.1 (2026-10-25)

BUG FIXES:

* Accept installed `os-frr` 2.0 numeric package revisions (including `2.0_2`) for existing modern-model capability checks, fixing BGP refresh rejection. New plugin releases such as 2.1, prerelease/malformed versions, uninstalled/contradictory metadata and incompatible models remain rejected. The change has fixture/provider-protocol regression coverage, not a new live appliance or OpenTofu acceptance claim.

## 0.8.0 (2026-10-25)

UPGRADE NOTES:

* `opnsense_dnsmasq_settings.dhcp` is now a typed object instead of a set of strings. Remove legacy `dhcp = []` arguments or replace them with the documented object syntax. Empty/null version-0 DHCP state upgrades in place and refreshes from the appliance. Non-empty legacy sets fail with explicit recovery guidance instead of guessing DHCP configuration; back up state and appliance configuration, remove the legacy argument, remove only this singleton from state, and import it again as `dnsmasq`. State removal/import do not change the appliance.

BUG FIXES:

* Correct the nested Dnsmasq DHCP/RA read and write contract, preserve omitted nested settings, keep `%domain` response metadata out of writes, and validate reply delay, lease limits and mutually exclusive logging flags. Regression verification uses tagged 26.7.7-shaped fixtures and the provider protocol; live appliance lifecycle validation is not claimed.

## 0.7.0 (October 24, 2026)

UPGRADE NOTES:

* WireGuard multi-value fields now use Terraform sets; existing scalar state upgrades without replacement, but configuration must use set syntax. Server `peers` owns associations and peer `servers` is computed. Preserve complete memberships and existing PSKs before applying; omitting a peer PSK disables it on update. See the WireGuard resource migration guides.
* BGP compatibility now detects the installed `os-frr` package and model, requiring read permission for `/api/core/firmware/info`. Unknown or contradictory plugin capabilities fail closed. The FRR 2.0 live proof covers `os-frr` 2.0_1 on OPNsense 26.7.7; it does not establish live compatibility with every legacy plugin or OpenTofu.

FEATURES:

* Added `opnsense_interface_assignment` to adopt existing interface assignments and manage the documented safe IP/DHCP settings through the expanded OPNsense 26.7.6+ API.
* Added Kea DHCPv6 delegated-prefix-pool and HA-peer resources/data sources, and expanded DHCPv4/DHCPv6 subnet option and field coverage.
* Added an OpenVPN static-key data source and `opnsense_openvpn_generate_key` ephemeral resource. Ephemeral key generation requires Terraform 1.10+ and OPNsense 26.7.6+; its output cannot feed ordinary persisted resource attributes.
* Added an Unbound settings data source and expanded general, DNS blocklist, domain override and forwarding configuration coverage.
* Added core WireGuard settings resource/data source and expanded typed peer/server fields and relationships.

IMPROVEMENTS:

* Expanded firewall alias, filter-rule and NAT port-forward field coverage, including matching data-source fields.
* Expanded OpenVPN instance and client-overwrite field coverage and key handling.
* Added explicit IPv4/IPv6 BGP family support and installed-plugin-aware legacy/FRR 2.0 serialization, logical grouped-policy identity and canonical import handling.
* Raised the build/CI/release Go security baseline to 1.26.10 and aligned DevRail tooling to 1.12.24.

BUG FIXES:

* Preserve BGP family intent and UUIDs during version-0 state migration, grouped-policy associations on read/import, and saved-mutation activation recovery after interrupted or ambiguous API responses.
* Preserve WireGuard server membership during peer updates, normalize valid empty selectors, and retain saved write-only key rotations through activation failure/restart recovery. Data sources do not expose secrets.
* Harden lifecycle validation and state recovery for the expanded firewall, Kea, OpenVPN and Unbound surfaces.

## 0.6.0 (October 10, 2026)

FEATURES:

* Added `sequence` and `reflection` attributes to `opnsense_firewall_nat_port_forward` so NAT order and reflection survive create/recreate.

## 0.5.0 (September 29, 2026)

FEATURES:

* **New Resource:** `opnsense_kea_dhcpv4_settings`
* **New Resource:** `opnsense_kea_dhcpv4_subnet`
* **New Resource:** `opnsense_kea_dhcpv4_reservation`

## 0.4.4 (September 24, 2026)

BUG FIXES:

* Read WireGuard peer `tunnel_address` as an ordered multi-select value so peers with multiple Allowed IPs reconcile correctly.

## 0.4.3 (September 24, 2026)

BUG FIXES:

* Apply firewall filter rule changes through `/api/firewall/filter/apply` instead of the unsupported savepoint rollback flow.

## 0.4.0 (September 24, 2026)

FEATURES:

* Added HAProxy backend `health_check` relation support alongside `health_check_enabled`.
* Added HAProxy backend timeout and custom option fields: `timeout_connect`, `timeout_check`, `timeout_server`, and `custom_options`.
* Added HAProxy frontend `timeout_client` support.

IMPROVEMENTS:

* Preserve HAProxy frontend `linked_actions` order by modeling it as an ordered list and decoding OPNsense responses without sorting selected actions.
* Added a state upgrader for `opnsense_haproxy_frontend` to migrate existing `linked_actions` set state into the new list shape.
* Added support for os-haproxy 5 HTTP request action mapping.

BUG FIXES:

* Preserve WireGuard server descriptions when OPNsense returns an empty description on readback.
* Normalize ACME certificate empty `altNames` readback from object-shaped OPNsense responses.
* Defer HAProxy frontend certificate validation when certificate references are unknown during planning.

DEPENDENCIES:

* Updated the Go, `google.golang.org/grpc`, and `golang.org/x/text` security baseline.

## 0.3.1 (July 20, 2026)

BUG FIXES:

* Handle `altNames` returned as a JSON object in OPNsense 26.7 API responses for `opnsense_acme_certificate`.

DEPENDENCIES:

* Bumped toolchain to Go 1.25.12 to resolve govulncheck standard library vulnerabilities.
* Updated `golang.org/x/crypto` from 0.51.0 to 0.52.0.

## 0.3.0 (June 18, 2026)

FEATURES:

* **New Resource:** `opnsense_ddclient_settings`
* **New Resource:** `opnsense_haproxy_action`
* **New Resource:** `opnsense_haproxy_mapfile`
* **New Resource:** `opnsense_interface_lagg`
* **New Resource:** `opnsense_system_tunable`

* **New Data Source:** `opnsense_ddclient_settings`
* **New Data Source:** `opnsense_haproxy_action`
* **New Data Source:** `opnsense_haproxy_mapfile`
* **New Data Source:** `opnsense_interface_lagg`
* **New Data Source:** `opnsense_system_tunable`

IMPROVEMENTS:

* Added ACME certificate issuance/refid acceptance coverage and improved certificate handling.
* Added HAProxy frontend TLS certificate binding support and validation improvements.
* Added multi-domain edge composition examples covering ACME, DDClient, HAProxy, and migration validation.
* Added Vagrant acceptance runner support for serial full-provider validation against a local OPNsense appliance.
* Updated Registry documentation, examples, templates, support matrices, and planning artifacts for the expanded resource coverage.

BUG FIXES:

* Detect OPNsense reconfigure responses that return HTTP 200 with failed JSON status/result bodies.
* Return typed post-mutation reconfigure errors when OPNsense saves a mutation but the follow-up apply/reconfigure step fails.
* Preserve custom generated acceptance prechecks for Quagga OSPF/OSPFv3 resources.

## 0.2.0 (June 10, 2026)

FEATURES:

* **New Resource:** `opnsense_dnsmasq_boot`
* **New Resource:** `opnsense_dnsmasq_domain`
* **New Resource:** `opnsense_dnsmasq_host`
* **New Resource:** `opnsense_dnsmasq_option`
* **New Resource:** `opnsense_dnsmasq_range`
* **New Resource:** `opnsense_dnsmasq_tag`
* **New Resource:** `opnsense_quagga_ospf_area`

* **New Data Source:** `opnsense_acme_account`
* **New Data Source:** `opnsense_acme_certificate`
* **New Data Source:** `opnsense_acme_challenge`
* **New Data Source:** `opnsense_ddclient_account`
* **New Data Source:** `opnsense_dhcpv4_reservation`
* **New Data Source:** `opnsense_dhcpv4_subnet`
* **New Data Source:** `opnsense_dnsmasq_boot`
* **New Data Source:** `opnsense_dnsmasq_domain`
* **New Data Source:** `opnsense_dnsmasq_host`
* **New Data Source:** `opnsense_dnsmasq_option`
* **New Data Source:** `opnsense_dnsmasq_range`
* **New Data Source:** `opnsense_dnsmasq_tag`
* **New Data Source:** `opnsense_firewall_category`
* **New Data Source:** `opnsense_firewall_filter_rule`
* **New Data Source:** `opnsense_firewall_nat_outbound`
* **New Data Source:** `opnsense_firewall_nat_port_forward`
* **New Data Source:** `opnsense_haproxy_acl`
* **New Data Source:** `opnsense_haproxy_backend`
* **New Data Source:** `opnsense_haproxy_frontend`
* **New Data Source:** `opnsense_haproxy_healthcheck`
* **New Data Source:** `opnsense_haproxy_server`
* **New Data Source:** `opnsense_ipsec_child`
* **New Data Source:** `opnsense_ipsec_connection`
* **New Data Source:** `opnsense_ipsec_local`
* **New Data Source:** `opnsense_ipsec_remote`
* **New Data Source:** `opnsense_kea_dhcpv6_reservation`
* **New Data Source:** `opnsense_kea_dhcpv6_subnet`
* **New Data Source:** `opnsense_openvpn_client_overwrite`
* **New Data Source:** `opnsense_openvpn_instance`
* **New Data Source:** `opnsense_quagga_bgp_aspath`
* **New Data Source:** `opnsense_quagga_bgp_communitylist`
* **New Data Source:** `opnsense_quagga_bgp_neighbor`
* **New Data Source:** `opnsense_quagga_bgp_peergroup`
* **New Data Source:** `opnsense_quagga_bgp_redistribution`
* **New Data Source:** `opnsense_quagga_ospf_area`
* **New Data Source:** `opnsense_quagga_prefix_list`
* **New Data Source:** `opnsense_quagga_route_map`
* **New Data Source:** `opnsense_quagga_static_route`
* **New Data Source:** `opnsense_system_gateway`
* **New Data Source:** `opnsense_system_route`
* **New Data Source:** `opnsense_system_vip`
* **New Data Source:** `opnsense_system_vlan`
* **New Data Source:** `opnsense_trust_ca`
* **New Data Source:** `opnsense_unbound_acl`
* **New Data Source:** `opnsense_unbound_domain_override`
* **New Data Source:** `opnsense_unbound_host_alias`
* **New Data Source:** `opnsense_unbound_host_override`
* **New Data Source:** `opnsense_wireguard_peer`
* **New Data Source:** `opnsense_wireguard_server`

IMPROVEMENTS:

* Expanded generated Registry documentation and examples for 97 resources and 83 data sources.
* Added migration/import guidance for brownfield appliance adoption.
* Added a public upstream-blocked register and support-matrix planning artifacts.
* Added post-release research classifications for HASync configuration, HASync status/actions, and system tunables/sysctl.
* Added OpenCode BMad command shims under `.opencode/commands`.
* Added `toolchain go1.25.11` so validation uses the expected Go toolchain.

BUG FIXES:

* Added Dnsmasq option validation for fields OPNsense clears for incompatible option types.
* Corrected OSPF area no-summary option values to match OPNsense API values.

## 0.1.0 (June 1, 2026)

FEATURES:

* Initial release of the OPNsense Terraform provider — manage OPNsense appliance configuration (firewall, NAT, HAProxy, ACME, DNS, DHCP, VPN, dynamic routing, interfaces, certificates, and users) through its MVC API.
* Provider configuration via HCL or `OPNSENSE_*` environment variables, with credential validation against `/api/core/firmware/status`.

* **New Resource:** `opnsense_acme_account`
* **New Resource:** `opnsense_acme_certificate`
* **New Resource:** `opnsense_acme_challenge`
* **New Resource:** `opnsense_auth_group`
* **New Resource:** `opnsense_auth_user`
* **New Resource:** `opnsense_cron_job`
* **New Resource:** `opnsense_ddclient_account`
* **New Resource:** `opnsense_dhcpv4_reservation`
* **New Resource:** `opnsense_dhcpv4_subnet`
* **New Resource:** `opnsense_dnsmasq_settings`
* **New Resource:** `opnsense_firewall_alias`
* **New Resource:** `opnsense_firewall_category`
* **New Resource:** `opnsense_firewall_filter_rule`
* **New Resource:** `opnsense_firewall_nat_one_to_one`
* **New Resource:** `opnsense_firewall_nat_outbound`
* **New Resource:** `opnsense_firewall_nat_port_forward`
* **New Resource:** `opnsense_haproxy_acl`
* **New Resource:** `opnsense_haproxy_backend`
* **New Resource:** `opnsense_haproxy_frontend`
* **New Resource:** `opnsense_haproxy_healthcheck`
* **New Resource:** `opnsense_haproxy_server`
* **New Resource:** `opnsense_interface_bridge`
* **New Resource:** `opnsense_interface_gif`
* **New Resource:** `opnsense_interface_gre`
* **New Resource:** `opnsense_interface_loopback`
* **New Resource:** `opnsense_interface_neighbor`
* **New Resource:** `opnsense_interface_vxlan`
* **New Resource:** `opnsense_ipsec_child`
* **New Resource:** `opnsense_ipsec_connection`
* **New Resource:** `opnsense_ipsec_key_pair`
* **New Resource:** `opnsense_ipsec_local`
* **New Resource:** `opnsense_ipsec_manual_spd`
* **New Resource:** `opnsense_ipsec_pool`
* **New Resource:** `opnsense_ipsec_psk`
* **New Resource:** `opnsense_ipsec_remote`
* **New Resource:** `opnsense_ipsec_vti`
* **New Resource:** `opnsense_kea_ctrl_agent`
* **New Resource:** `opnsense_kea_dhcpv6_reservation`
* **New Resource:** `opnsense_kea_dhcpv6_settings`
* **New Resource:** `opnsense_kea_dhcpv6_subnet`
* **New Resource:** `opnsense_kea_ha_peer`
* **New Resource:** `opnsense_monit_alert`
* **New Resource:** `opnsense_monit_service`
* **New Resource:** `opnsense_monit_test`
* **New Resource:** `opnsense_openvpn_client_overwrite`
* **New Resource:** `opnsense_openvpn_instance`
* **New Resource:** `opnsense_openvpn_static_key`
* **New Resource:** `opnsense_quagga_bgp_aspath`
* **New Resource:** `opnsense_quagga_bgp_communitylist`
* **New Resource:** `opnsense_quagga_bgp_global`
* **New Resource:** `opnsense_quagga_bgp_neighbor`
* **New Resource:** `opnsense_quagga_bgp_peergroup`
* **New Resource:** `opnsense_quagga_bgp_redistribution`
* **New Resource:** `opnsense_quagga_general`
* **New Resource:** `opnsense_quagga_ospf6_general`
* **New Resource:** `opnsense_quagga_ospf6_interface`
* **New Resource:** `opnsense_quagga_ospf6_network`
* **New Resource:** `opnsense_quagga_ospf6_prefixlist`
* **New Resource:** `opnsense_quagga_ospf6_redistribution`
* **New Resource:** `opnsense_quagga_ospf6_routemap`
* **New Resource:** `opnsense_quagga_ospf_general`
* **New Resource:** `opnsense_quagga_ospf_interface`
* **New Resource:** `opnsense_quagga_ospf_neighbor`
* **New Resource:** `opnsense_quagga_ospf_network`
* **New Resource:** `opnsense_quagga_ospf_prefixlist`
* **New Resource:** `opnsense_quagga_ospf_redistribution`
* **New Resource:** `opnsense_quagga_ospf_routemap`
* **New Resource:** `opnsense_quagga_prefix_list`
* **New Resource:** `opnsense_quagga_rip`
* **New Resource:** `opnsense_quagga_route_map`
* **New Resource:** `opnsense_quagga_static`
* **New Resource:** `opnsense_quagga_static_route`
* **New Resource:** `opnsense_syslog_destination`
* **New Resource:** `opnsense_system_gateway`
* **New Resource:** `opnsense_system_route`
* **New Resource:** `opnsense_system_vip`
* **New Resource:** `opnsense_system_vlan`
* **New Resource:** `opnsense_trafficshaper_pipe`
* **New Resource:** `opnsense_trafficshaper_queue`
* **New Resource:** `opnsense_trafficshaper_rule`
* **New Resource:** `opnsense_trust_ca`
* **New Resource:** `opnsense_trust_cert`
* **New Resource:** `opnsense_unbound_acl`
* **New Resource:** `opnsense_unbound_dnsbl`
* **New Resource:** `opnsense_unbound_domain_override`
* **New Resource:** `opnsense_unbound_general`
* **New Resource:** `opnsense_unbound_host_alias`
* **New Resource:** `opnsense_unbound_host_override`
* **New Resource:** `opnsense_wireguard_peer`
* **New Resource:** `opnsense_wireguard_server`

* **New Data Source:** `opnsense_auth_group`
* **New Data Source:** `opnsense_auth_user`
* **New Data Source:** `opnsense_cron_job`
* **New Data Source:** `opnsense_firewall_alias`
* **New Data Source:** `opnsense_firewall_nat_one_to_one`
* **New Data Source:** `opnsense_interface_bridge`
* **New Data Source:** `opnsense_interface_gif`
* **New Data Source:** `opnsense_interface_gre`
* **New Data Source:** `opnsense_interface_loopback`
* **New Data Source:** `opnsense_interface_neighbor`
* **New Data Source:** `opnsense_interface_vxlan`
* **New Data Source:** `opnsense_ipsec_manual_spd`
* **New Data Source:** `opnsense_ipsec_pool`
* **New Data Source:** `opnsense_ipsec_vti`
* **New Data Source:** `opnsense_kea_ha_peer`
* **New Data Source:** `opnsense_monit_alert`
* **New Data Source:** `opnsense_monit_service`
* **New Data Source:** `opnsense_monit_test`
* **New Data Source:** `opnsense_quagga_ospf6_interface`
* **New Data Source:** `opnsense_quagga_ospf6_network`
* **New Data Source:** `opnsense_quagga_ospf6_prefixlist`
* **New Data Source:** `opnsense_quagga_ospf6_redistribution`
* **New Data Source:** `opnsense_quagga_ospf6_routemap`
* **New Data Source:** `opnsense_quagga_ospf_interface`
* **New Data Source:** `opnsense_quagga_ospf_neighbor`
* **New Data Source:** `opnsense_quagga_ospf_network`
* **New Data Source:** `opnsense_quagga_ospf_prefixlist`
* **New Data Source:** `opnsense_quagga_ospf_redistribution`
* **New Data Source:** `opnsense_quagga_ospf_routemap`
* **New Data Source:** `opnsense_syslog_destination`
* **New Data Source:** `opnsense_system_info`
* **New Data Source:** `opnsense_trafficshaper_pipe`
* **New Data Source:** `opnsense_trafficshaper_queue`
* **New Data Source:** `opnsense_trafficshaper_rule`

IMPROVEMENTS:

* n/a (initial release).

BUG FIXES:

* n/a (initial release).

---

## Repository tooling history

Earlier entries below track the DevRail repository scaffold and tooling, not the provider itself.

## [Unreleased]

### Changed

- Updated beta banner to v1 stable

## [1.0.0] - 2026-03-01

### Added

- Makefile with all 7 language ecosystems (Python, Bash, Terraform, Ansible, Ruby, Go, JavaScript/TypeScript)
- `make init` / `make _init` config scaffolding target
- CI workflows: lint, format, test, security, scan, docs
- Pre-commit hooks for all supported languages (commented out by default)
- Agent instruction files (CLAUDE.md, AGENTS.md, .cursorrules, .opencode/agents.yaml)
- DevRail compliance badge in README
- Retrofit guide for adding DevRail to existing repositories
- `.devrail.yml` with all 7 languages listed (commented out)
- `.editorconfig`, `.gitignore`, `DEVELOPMENT.md`, `CHANGELOG.md`, `LICENSE`
