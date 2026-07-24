# コマンドカタログ

cobra のコマンド定義から `go generate ./...` で生成しています。
手編集しないこと。直すのはコマンド定義側です。

## Global flags

| flag | type | default | description |
| --- | --- | --- | --- |
| `-k`, `--api-key` | string | — | マネーフォワードケッサイAPIキー（環境変数MFK_API_KEYより優先） |

## `mfk-usecase download-invoice`

指定した請求書IDのPDFをダウンロード

指定した請求書IDのPDFファイルをダウンロードします。
出力ディレクトリが存在しない場合は自動的に作成されます。

使用例:
  mfk-usecase download-invoice IN_XXXXXXXXXXXXX ~/Downloads/mfk-usecase

```
mfk-usecase download-invoice [請求書ID] [出力ディレクトリ]
```

## `mfk-usecase download-invoices`

指定期間の請求書PDFをダウンロード

指定した期間内の請求書PDFファイルをダウンロードします。
日付はYYYY-MM-DD形式で指定してください。
出力ディレクトリが存在しない場合は自動的に作成されます。

使用例:
  mfk-usecase -c 5 download-invoices 2024-09-01 2025-09-30 ~/Downloads/mfk-usecase

```
mfk-usecase download-invoices [開始日] [終了日] [出力ディレクトリ]
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `-c`, `--concurrency` | int | `5` | 並列ダウンロード数 |
