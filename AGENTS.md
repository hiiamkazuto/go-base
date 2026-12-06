# AGENTS.md

Clean Architecture と自動品質ゲート（`mise` / `hk` / `golangci-lint` / `go-test-coverage`）を採用した Go リポジトリ。

## 検証手順

変更完了前に必ず以下を実行する：

```sh
mise run fix         # フォーマット・lint・go.mod の自動修正
mise run verify      # 静的解析・race 付きテスト・govulncheck・ビルド
mise run test-cover  # カバレッジ閾値チェック（正本: .testcoverage.yml）
```

## アーキテクチャ

厳格な Clean Architecture（`adapter → usecase → domain ← infra`）を採用し、依存方向は `.golangci.yml` の `depguard` で機械強制する。

- `cmd/<app>/`: プロセス起動・終了制御（`main.go`）と手動 DI の配線（`di.go`）
- `internal/domain/`: 純粋なビジネスルール、エンティティ、ドメインエラー、リポジトリ IF
- `internal/usecase/`: アプリケーションユースケース、境界 DTO、ユースケースエラー
- `internal/adapter/`: 外部入出力ハンドラ（利用側インターフェース経由で `usecase` のみに依存）
- `internal/infra/`: `domain` のインターフェースを実装する永続化・外部接続層

## ツール管理・実装規約

- Go の正確なパッチバージョンは `go.mod` のみで管理する（`mise.toml` と `Dockerfile` はマイナー指定＋`GOTOOLCHAIN=auto`）。
- Linter や外部バイナリは `mise.toml`、Go 製コード生成ツールは `go get -tool <pkg>`（`go tool`）で管理する。
- Go 標準ライブラリを優先し、エラーは `%w` でラップして `errors.Is` / `errors.As` で判定する。
- テストは標準 `testing` で並列実行可能なテーブル駆動テストを書く。
