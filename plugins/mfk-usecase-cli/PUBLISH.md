# Publishing the mfk-usecase-cli plugin

## Before every release

1. `go generate ./...` — regenerate `internal/llmdocs/90-commands.md`, commit
   any diff.
2. `go test ./...` — includes `TestPluginSkills`, which enforces that
   `plugin.json.version` equals `PluginVersion` in `internal/cmd/root.go` and that
   the SKILL.md frontmatter stays within the Agent Skills standard.
3. `claude plugin validate plugins/mfk-usecase-cli`.
4. Bump `PluginVersion` and `plugin.json.version` together, in the same commit
   as the release tag. The release workflow refuses a mismatched tag.

## Registering in the marketplace (first release only)

Add to `.claude-plugin/marketplace.json` in `ideamans/claude-public-plugins`:

```json
{
  "name": "mfk-usecase-cli",
  "source": {
    "source": "git-subdir",
    "url": "https://github.com/ideamans/mfk-usecase-cli.git",
    "path": "plugins/mfk-usecase-cli"
  }
}
```

## Verifying the published result

```
/plugin marketplace add ideamans/claude-public-plugins
/plugin install mfk-usecase-cli@ideamans-plugins
/mfk-usecase-usage
```

```bash
gh skill install ideamans/mfk-usecase-cli/plugins/mfk-usecase-cli/skills/mfk-usecase-usage --agent copilot
```
