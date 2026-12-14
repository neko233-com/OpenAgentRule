## MODIFIED Requirements

### Requirement: Verified, fastest-route downloads

Update sources MUST accept either a tag-less release root or a flat local artifact directory containing `checksums.txt` and platform binaries. Plain local paths MUST be converted to file URLs for the system downloader. The Windows CI upgrade smoke test MUST exercise this flat layout.

#### Scenario: CI supplies one local artifacts directory

- **WHEN** `OAR_UPDATE_BASE` points directly at a directory containing the raw binary and `checksums.txt`
- **THEN** `oar upgrade --force` downloads from that directory without appending a duplicate version path and replaces the verified executable
