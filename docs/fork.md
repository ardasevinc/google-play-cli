# Ardasevinc gplay fork

The macOS release comes from [our GitHub repository](https://github.com/ardasevinc/google-play-cli) and is installed via the [Ardasevinc Homebrew tap](https://github.com/ardasevinc/homebrew-tap).

```sh
brew install ardasevinc/tap/gplay
brew upgrade ardasevinc/tap/gplay
gplay version
gplay --account vyvo apps accessible list --output json
```

Use `--account` and `--package` explicitly in automation. `apps accessible list` queries Google, while `apps list` reads gplay's local registry.

## Release workflows

- Use `--dry-run` to preview without network calls. Use `--plan` to see the source, destination, and release versions a promotion or transition would replace.
- Production and form-factor production uploads and promotions default to draft. Promote, roll out, resume, or complete an existing release for production users with `--version-code N --confirm`. Keep the package, destination track, and version code from the reviewed plan in the apply command.
- A Google Play edit commit fails if changes are already in review. To intentionally cancel that review and resubmit, use `--changes-in-review cancel` on the command that commits.
- Release writes inside an explicit edit produce JSON with `editState: "staged"`, `editId`, and the Google response under `result`. Inspect and validate the edit before committing. Implicitly committed commands retain the upstream raw JSON response.
- Reads using the shared edit helper reuse an existing project edit. Coordinate work per package across worktrees, hosts, and the Play Console because a second edit can invalidate the first. Read back the release and version after commit. Establish review, managed-publishing, and tester availability separately when relevant.

## Ship a fork update

Run `make check` at the release commit. On the signing Mac, run `scripts/release-macos.sh VERSION dist/VERSION`. It builds both macOS architectures with the native Keychain backend and signs them as `com.ardasevinc.gplay` using Arda's personal Developer ID Application identity. Keep that identifier and team stable across releases. The signing key stays in the local Keychain.

Publish the exact commit under `vVERSION` with the two archives and `checksums.txt`. Update `Formula/gplay.rb` in the tap with that version and the archive hashes. Verify the installed version, code signature, Keychain account, and live app discovery after upgrading.
