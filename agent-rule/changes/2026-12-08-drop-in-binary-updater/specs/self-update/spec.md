# self-update Specification Delta

## MODIFIED Requirements

### Requirement: Version reporting only

The binary MUST report its version through `oar --version`, and MUST NOT contain an HTTP client, TLS stack, background process, or persistent update state.

### Requirement: Out-of-band update guidance

`oar upgrade` MUST print the current version, the release page URL, the installer one-liners, and the raw-binary asset pattern for agents, then exit without touching the network or writing files.

## REMOVED Requirements

### Requirement: Automatic update on first use

<!-- no timer, no detached stager, no staged pending.json -->

### Requirement: Policy decides, not every command

<!-- the decision moved to the agent: `oar --version` plus the release page -->

### Requirement: No bundled TLS stack

<!-- superseded: there is no downloader in the binary at all -->
