# GraphQL Memo Server

GoでGraphQLサーバーとGraphQLクライアントを使うWebサーバーアプリケーション

## 構成

このアプリケーションは2つのサーバーで構成されています:

1. **GraphQLサーバー** (ポート8080) - gqlgenを使用したGraphQL API
2. **Webサーバー** (ポート8081) - GraphQLクライアントとしてREST APIとWebインターフェースを提供

クライアントから直接GraphQLサーバーにアクセスするのではなく、WebサーバーがGraphQLクライアントとして機能し、サーバー間でGraphQL通信を行います。

## 機能

- メモのCRUD操作（作成、読み取り、更新、削除）
- UUIDによるメモの識別
- インメモリストレージ（メモリ内でデータ保持）
- Webインターフェース（ブラウザからメモ管理）

## セットアップ

```bash
# 依存関係のインストール
go mod download

# ビルド
go build -o bin/graphql-server ./cmd/graphql-server
go build -o bin/web-server ./cmd/web-server
```

## 実行方法

### Docker Composeを使う場合（推奨）

```bash
# アプリケーション起動
docker compose up -d

# ログ確認
docker compose logs -f

# アプリケーション停止
docker compose down
```

起動後、`http://localhost:8081/` でWebインターフェースにアクセスできます。

**注意**: GraphQLサーバー（ポート8080）は内部ネットワークでのみアクセス可能で、外部には公開されません。すべての操作はWebサーバー経由で行います。

### ローカルで実行する場合

#### 1. GraphQLサーバーを起動

```bash
./bin/graphql-server
# または
PORT=8080 go run ./cmd/graphql-server/main.go
```

サーバーが起動すると、`http://localhost:8080/` でGraphQL Playgroundにアクセスできます。

#### 2. Webサーバーを起動（別のターミナルで）

```bash
./bin/web-server
# または
GRAPHQL_ENDPOINT=http://localhost:8080/query WEB_PORT=8081 go run ./cmd/web-server/main.go
```

Webサーバーが起動すると、`http://localhost:8081/` でWebインターフェースにアクセスできます。

## Webインターフェース

ブラウザで `http://localhost:8081/` にアクセスすると、以下の操作が可能です:

- メモの作成
- メモ一覧の表示
- メモの編集
- メモの削除

## REST API エンドポイント

Webサーバーは以下のREST APIを提供します:

### メモ一覧取得
```bash
curl http://localhost:8081/api/memos
```

### メモ作成
```bash
curl -X POST http://localhost:8081/api/memos \
  -H "Content-Type: application/json" \
  -d '{"content":"テストメモ"}'
```

### メモ取得（ID指定）
```bash
curl "http://localhost:8081/api/memo?id=<MEMO_ID>"
```

### メモ更新
```bash
curl -X PUT http://localhost:8081/api/memo/update \
  -H "Content-Type: application/json" \
  -d '{"id":"<MEMO_ID>","content":"更新されたメモ"}'
```

### メモ削除
```bash
curl -X DELETE http://localhost:8081/api/memo/delete \
  -H "Content-Type: application/json" \
  -d '{"id":"<MEMO_ID>"}'
```

## GraphQLクエリ例

GraphQL Playground (`http://localhost:8080/`) で以下のクエリを試すことができます:

### メモ作成
```graphql
mutation {
  createMemo(content: "サンプルメモ") {
    id
    content
    createdAt
  }
}
```

### メモ一覧取得
```graphql
query {
  memos {
    id
    content
    createdAt
  }
}
```

### メモ取得
```graphql
query {
  memo(id: "your-memo-id") {
    id
    content
    createdAt
  }
}
```

### メモ更新
```graphql
mutation {
  updateMemo(id: "your-memo-id", content: "更新されたコンテンツ") {
    id
    content
    createdAt
  }
}
```

### メモ削除
```graphql
mutation {
  deleteMemo(id: "your-memo-id")
}
```

## プロジェクト構造

```
.
├── cmd/
│   ├── graphql-server/    # GraphQLサーバーのエントリーポイント
│   └── web-server/        # Webサーバーのエントリーポイント
├── graph/
│   ├── schema/            # GraphQLスキーマ定義
│   ├── model/             # 生成されたモデル
│   ├── generated.go       # gqlgen生成コード
│   ├── resolver.go        # Resolver構造体
│   └── schema.resolvers.go # Resolver実装
├── storage/
│   └── memo.go            # メモストレージ実装
├── client/
│   └── graphql_client.go  # GraphQLクライアント実装
├── static/
│   └── index.html         # Webインターフェース
├── gqlgen.yml             # gqlgen設定
└── go.mod
```

## スキーマを更新した場合

`graph/schema/schema.graphql`を更新した場合は、以下の手順でコードを再生成します：

```bash
# 1. gqlgenをインストール（初回のみ）
go install github.com/99designs/gqlgen@latest

# 2. gqlgenでコード再生成
gqlgen generate

# 3. 生成されたresolverスタブに実装を追加
# graph/schema.resolvers.go を編集して、各resolverメソッドを実装

# 4. 必要に応じてストレージ層も更新
# storage/memo.go を編集

# 5. ビルドして動作確認
go build ./cmd/graphql-server
go build ./cmd/web-server
```

**注意**: `graph/schema.resolvers.go`は部分的に自動生成されるファイルです。既存の実装は保持されますが、新しいフィールドやメソッドのシグネチャが変更された場合は手動で修正する必要があります。

## 技術スタック

- Go 1.25
- [gqlgen](https://github.com/99designs/gqlgen) - GraphQLサーバー生成
- [google/uuid](https://github.com/google/uuid) - UUID生成
- HTML/CSS/JavaScript - Webインターフェース
