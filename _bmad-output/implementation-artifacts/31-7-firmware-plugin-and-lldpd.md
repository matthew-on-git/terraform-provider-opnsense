# Story 31.7: Firmware Plugin Install and LLDP Settings

## Status

in progress — unit contract implemented; no appliance package install

## Contract

- Core stable/26.7 `FirmwareController` install and remove are POST actions. They return `status` and `msg_uuid` and start `firmware install` or `firmware remove`.
- `running` reports whether a firmware job is active. `upgradestatus` reports `done`, `error`, or `reboot` from the firmware log.
- `info` lists plugins. An `os-` package with `installed=1` is the acceptance check.
- Plugins 26.7.11 `Lldpd/General.xml` has `enabled`, `cdp`, `fdp`, `edp`, `sonmp`, `agentx`, and `interface`.
- Settings use `POST /api/lldpd/general/set` and `POST /api/lldpd/service/reconfigure`.
