# Story 31.5: Create Interface Assignment

## Status

in progress — unit contract implemented; disposable appliance create proof outstanding

## Story

As an operator managing API-backed network configuration,
I want to create an interface assignment for a device that already exists,
so that the appliance allocates an `optN` and the provider can then set a static address safely.

## Acceptance Criteria

1. Omitting `name` and setting `device` calls `assignment/add_item` with only the device and optional description.
2. The allocated `wan`, `lan`, or `optN` is stored as the resource identity.
3. The following `assignment/set_item` sends a static address together with `type4=staticv4` or `type6=staticv6`.
4. Setting `name` still adopts an existing assignment and does not call `add_item`.
5. Omitting both `name` and `device` fails configuration validation.
6. Destroy still does not call `del_item`.
7. Unit tests cover the create split. Disposable appliance create/readback/restoration is recorded separately before this story is done.

## Implementation Record

- `opnsense_interface_assignment.name` is optional and computed. A configured name still requires replacement and adopts the existing assignment.
- Create posts `/api/interfaces/assignment/add_item` and then uses the existing set/reconfigure/read-back path.
- The add payload cannot contain `ipaddr` or a type. OPNsense 26.7 `NetworkInterface::serializeToConfig` allocates the next `optN` and returns it as the add UUID.
- Docs, the resource example, and the support matrix distinguish unit coverage from appliance create proof.
