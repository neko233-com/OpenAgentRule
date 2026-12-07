# Contributing

Thanks for helping improve OpenAgentRule.

## Before opening a PR

1. Search existing issues and discuss substantial changes first.
2. Add or update tests for behavior changes. Run:

   ```bash
   go test ./... -count=1
   go vet ./...
   ```

3. Keep changes scoped. Do not reformat unrelated files or rewrite another capability's spec.
4. Update `README.md`, command help, and the bilingual website docs when user-facing behavior changes.
5. For website changes, keep the site dependency-free and verify keyboard navigation, mobile layout, language switching, and reduced-motion behavior.

## Specification changes

OAR can manage its own development. For a non-trivial feature, create a change with `oar propose <change-id> --capability <name>`, complete the proposal and tasks, and archive it after validation.

Use stable task IDs for parallel work. Do not claim another contributor's active lease unless it has expired or they explicitly release it.

## Evidence and honesty

Report commands actually run and results actually observed. For UI or game changes, include screenshots/video and relevant logs when possible. Never fabricate test output, engine verification, stars, adoption numbers, or release assets.

## Pull requests

Explain the problem, the approach, and verification performed. Include screenshots for website changes and note any platform-specific behavior that was not tested.

By contributing, you agree that your contributions are licensed under the MIT License.
