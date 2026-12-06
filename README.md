# go-base

Clean Architecture・`mise`・`hk`・`golangci-lint` v2・`go-test-coverage`・GitHub Actions CI を備えた Go 開発ベースリポジトリです。

## クイックスタート

```sh
mise trust
mise run setup
mise run verify
```

サンプル HTTP サーバーの起動：

```sh
go run ./cmd/server
```

## 利用可能なタスク

| コマンド | 内容 |
| --- | --- |
| `mise run setup` | `mise` でツールをインストールし、`hk` の Git フックを登録 |
| `mise run fix` | フォーマット・lint・`go.mod` を自動修正 |
| `mise run check` | `hk` の全静的チェックを実行（`golangci-lint`, `go mod tidy`, `actionlint`, `gitleaks`） |
| `mise run test` | `-race -shuffle=on` 付きでユニットテストを実行 |
| `mise run test-cover` | テスト実行＋カバレッジ閾値チェック（`.testcoverage.yml`） |
| `mise run vuln` | `govulncheck ./...` で脆弱性スキャンを実行 |
| `mise run build` | 全パッケージをビルド |
| `mise run verify` | ローカル全体検証（`check`, `test-cover`, `vuln`, `build`） |

## 新規プロジェクトのベースとして流用するとき

別プロジェクトに流用する際は、`depguard` と `goimports` が正しく機能するよう、`github.com/hiiamkazuto/go-base` を以下の**すべて**で一括置換してください：

- `go.mod`
- `.golangci.yml`（`depguard` ルールと `goimports.local-prefixes`）
- Go の import パス（`cmd/`・`internal/`）
