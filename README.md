# daily-app

Google認証、WebSocketによるリアルタイムチャット、Todo管理、OpenWeatherMapを用いた天気予報機能をまとめたGo製のWebアプリケーションです。PostgreSQLは `docker-compose.yml` で構築し、フロントエンドのUI実装にはAIを活用しています。また、`.env`と`.http` は `.gitignore` で除外しています。

## 主な機能

- **Google認証・セッション管理**：Google OAuthによるログインフローとセッション・ミドルウェアによる認可制御
- **リアルタイムチャット（WebSocket）**：ルーム単位でのメッセージ送受信と履歴取得
- **Todo管理**：タスクの作成・取得・更新・削除（CRUD）
- **天気予報連携**：OpenWeatherMap APIを利用した天気情報の取得・表示

## 技術スタック

- **Backend**：Go
- **Database**：PostgreSQL（`docker-compose.yml` で管理）
- **Realtime**：WebSocket
- **External API**：Google OAuth / OpenWeatherMap API
- **Frontend**：HTML / CSS / JavaScript（AIを活用して作成）

## ディレクトリ構成

- `db/`：PostgreSQL接続処理（`db.go`）
- `handler/`：HTTP・WebSocketハンドラおよび認証ミドルウェア（`Auth_middleware.go`, `Authhandler.go`, `Chathandler.go`, `openwethermap.go`, `Todohandler.go`）
- `model/`：ドメインモデル定義（`chat.go`, `Todo.go`, `user.go`）
- `repository/`：DBアクセス・永続化処理（`Authrepository.go`, `Chatrepository.go`, `Sessionrepository.go`, `Todorepository.go`）
- `route/`：ルーティング設定（`route.go`）
- `web/`、`login.html`、`test1.html`、`test.http`：動作確認・画面検証用ファイル
- `docker-compose.yml`：PostgreSQLコンテナ定義
- `main.go`：環境変数読み込み、依存関係の組み立て、ワーカー起動、サーバー起動

## 工夫した点・設計判断

- **レイヤー分離構成**：`route` / `handler` / `repository` / `model` / `db` に責務を分け、機能ごとの見通しや修正しやすさを意識しました。
- **チャット保存処理の堅牢化（Worker Pool・UUIDv7・UTC統一）**：メッセージ保存ではバッファ付きチャネルとワーカープール（`StartMessageWorkers`）を採用し、DB書き込み負荷の平準化とタイムアウト制御（`context.WithTimeout`）を行いました。あわせてメッセージIDに `uuid.NewV7()` を利用し、送信時刻をUTCに正規化して保存しています。
- **用途に応じた同期/非同期の使い分け**：リアルタイム性や書き込み頻度が特徴となるチャット保存にはワーカー構成を用い、ユーザー操作の成否を即座に返したいTodoや認証などの処理は同期的なリポジトリ処理としてシンプルに実装しました。
- **バッファチャネルによる詰まり解消**：バッファ付きチャネルのバッファが埋まった際はWebSocketの接続を解除し、処理の詰まりを解消するように構成しています。
- **環境変数による設定管理**：APIキーや認証情報などの機密値はコードに直書きせず、環境変数から読み込む構成にしています。

## 起動方法

### 1. 環境変数の用意

プロジェクト直下に `.env` を作成し、必要な環境変数を設定してください。

- DB接続用（`ALL_DB_` プレフィックスの各種設定）
- `GOOGLE_CLIENT_ID`
- `GOOGLE_CLIENT_SECRET`
- `GOOGLE_REDIRECT_URL`（未設定時は `http://localhost:8080/auth/google/callback`）
- OpenWeatherMap API用の環境変数

### 2. PostgreSQLの起動

```bash
docker compose up -d
```

### 3. Goサーバーの起動方法

```bash
go run main.go
```
起動後、http://localhost:8080 にアクセスすると利用できます。

## 今後の予定・改善したい点

- [ ] **WebAuthn（パスキー）対応**：Google認証に加えて、より安全で手軽なパスキー認証の実装
- [ ] **OAuthの追加**：Google以外のLINE / GitHub / Microsoft認証の追加
- [ ] **テストコードの整備**：主要なハンドラ・リポジトリに対するユニットテストや結合テストの追加
- [ ] **負荷テスト・パフォーマンス検証**：チャット保存のワーカープール周りのスループット測定とチューニング
- [ ] **アプリ本体のDocker化**：現在はPostgreSQLのみ `docker-compose.yml` で起動しているため、Goアプリ本体も含めた一括起動構成への改善

