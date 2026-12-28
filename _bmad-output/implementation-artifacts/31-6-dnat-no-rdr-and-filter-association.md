# Story 31.6: DNAT No RDR and Filter Association

## Status

in progress — tagged contract and unit tests; no disposable appliance run

## Contract

- OPNsense `stable/26.1` and `stable/26.7` `DNat.xml` define Boolean `nordr` and OptionField `pass`.
- `pass` values are empty (Manual), `pass` (Pass), and `rule` (Register rule).
- `BaseField::setNodes` changes only posted keys. `setRuleAction` uses `setBase` with no overlay, so an omitted field is not cleared.
- `nordr` with a target or local port fails model validation.
- `associated-rule-id` is not owned by this resource.

## Implementation

- `no_redirect` and `filter_rule_association` are optional. Unset values are omitted from the request.
- Explicit values are sent, including `pass=""`.
- `target` and `local_port` are optional in schema and required by config validation unless `no_redirect` is true.
