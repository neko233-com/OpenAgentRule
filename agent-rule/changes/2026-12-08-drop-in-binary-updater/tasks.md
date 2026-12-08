# Tasks

- [x] 1.1 Delete `internal/update` (HTTP delegation, staging, checksum, replace) and every call site in the CLI.
- [x] 1.2 Turn `oar upgrade` into a network-free printout of the out-of-band update path.
- [x] 2.1 Rewrite the self-update spec, README and site copy around agent-decided updates.
- [x] 2.2 Measure: 3.84 MB → 3.75 MB; stdlib probes put the floor at 1.65 MB (fmt/os/flag) + 0.97 MB (encoding/json) + 0.20 MB (regexp) + 0.16 MB (crypto).
