# Tasks

- [x] 1.1 Replace the bundled `net/http` + `crypto/tls` client with a system downloader (curl → wget → PowerShell) and drop the archive decoders by publishing raw per-platform binaries.
- [x] 1.2 Publish raw binaries from the release workflow and extend `checksums.txt` so the updater can verify them.
- [x] 2.1 Add `update.Decide` policy reasons and `oar upgrade --check --json` for agent-side decisions.
- [x] 2.2 Measure: 7.64 MB → 3.84 MB local build (`-s -w`, `CGO_ENABLED=0`); tests cover staged install, checksum rejection, and the file:// end-to-end path.
