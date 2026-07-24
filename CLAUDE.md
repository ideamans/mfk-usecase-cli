# CLAUDE.md — mfk-usecase-cli

マネーフォワードケッサイの**業務タスク特化** CLI。現在は請求書PDFの一括
ダウンロードのみ。**バイナリ名は `mfk-usecase`**（リポジトリ名とリリース
アーカイブ名は `mfk-usecase-cli`。`go install` すると main パッケージの
ディレクトリ名から `cmd` になるので注意）。

汎用の API 操作は姉妹プロジェクト [mfk-cli](https://github.com/ideamans/mfk-cli)
の担当。**役割が重ならないよう、データ取得系の機能はこちらに足さないこと。**

## 変更時の必須手順

**機能を追加した、フラグを増やした、既存の挙動を変えた — このいずれかをしたら、
3か所すべてを更新してから終わること。**

| 更新先 | 対象 | やり方 |
| --- | --- | --- |
| ① ドキュメント | `README.md` | 使い方が変わったときのみ |
| ② ヘルプ | cobra の `Short` / `Long` / `Use` の位置引数表記 | コード内。**カタログはここから生成される** |
| ③ **LLMナレッジ** | `internal/llmdocs/00-guide.md` | 認証・日付形式・位置引数・mfk-cli との使い分けが変わったら |
| | `internal/llmdocs/90-commands.md` | **生成物。手編集しない** → `go generate ./...` |
| | `plugins/mfk-usecase-cli/skills/*/SKILL.md` | 手順や前提が変わったとき |
| | `context7.json` の `rules` | 新しい落とし穴が生まれたとき |

③ を忘れやすい。ドキュメントとヘルプは人間が読んで気づくが、**LLMナレッジが
古いことには誰も気づかない**（エージェントが黙って間違えるだけ）。

判断に迷ったときの目安:

- **位置引数の順序や個数を変えた** → `00-guide.md` は必須。フラグではなく
  位置引数であることがエージェントの間違いどころ
- 日付形式を変えた → `00-guide.md` と `context7.json`
- コマンドを追加して mfk-cli と役割が重なりそうなら → まず `00-guide.md` の
  使い分け表を見直す。両方に同じ機能があると、エージェントはどちらを使うべきか
  判断できない

## リリース

`PluginVersion`（`internal/cmd/root.go`）と `plugin.json` の `version` と git タグ
の3つを揃える。テストとリリースワークフローが不一致を検出する。手順は
`plugins/mfk-usecase-cli/PUBLISH.md`。

## 確認

```bash
go generate ./...     # 生成物を作り直す
git diff --exit-code  # 差分が出たらコミット漏れ
go test ./...         # SKILL.md 検証とバージョン整合を含む
go run ./cmd llm | head
```

## 参照

- 標準: <https://github.com/ideamans/go-llm-cli-kit/blob/main/LLM.md>
- 生成物と原本の対応: `.claude/rules/ai-artifacts-policy.md`
- 再生成: `/regen-ai`
