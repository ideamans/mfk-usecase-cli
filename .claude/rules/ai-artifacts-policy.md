# 生成物 — 手編集しないこと

| 生成物 | 原本 |
| --- | --- |
| `internal/llmdocs/90-commands.md` | `internal/cmd/*.go` の cobra コマンド定義（`internal/gen-llmdocs` が描画） |

手書き（編集してよい）:

- `internal/llmdocs/00-guide.md` — mfk-cli との使い分け、認証、コマンド、注意点
- `plugins/mfk-usecase-cli/skills/*/SKILL.md`
- `context7.json`

生成物を直接編集しても次の `go generate ./...` で消え、それまでは CI が古い差分で
落ちる。カタログを良くしたいときはコマンドの `Short` / `Long` / `Use` を直すこと。

再生成は `/regen-ai`、または `go generate ./... && go test ./...`。
