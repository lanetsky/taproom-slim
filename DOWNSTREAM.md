# Downstream notes

Taproom Slim is a downstream fork of **MetaCubeX/mihomo** (GPL-3.0).
Base: upstream tag `v1.19.36` (commit `d3dadabf36a8bc9b957f3b023e2b41d47cc17cd0`).
All modifications are removal commits on top of that tag; see `README.md` for the full list.

## Attribution

The approach and parts of the removal work (dropping hysteria1, openvpn, shadowquic, trusttunnel,
shadowsocksr, rule-bundle, debug HTTP endpoints and core self-update) were adapted from the removal
patches of **SaltyMonkey/justclash-core-slim** (GPL-3.0):
<https://github.com/SaltyMonkey/justclash-core-slim>.

No upstream features or fixes from justclash are imported: only removals, re-applied directly to the source tree.
Everything else in this repository is derived from MetaCubeX/mihomo under the same GPL-3.0 license.
