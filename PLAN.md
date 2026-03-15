# AI News Delivery App - 実装計画

## Context

AIニュース配信アプリを構築する。ユーザーがWebアプリから登録・ログインし、配信時間帯・ジャンル・配信先メールアドレスを設定。AI（Claude/OpenAI/Gemini）がジャンルに基づきWeb検索でニュースを調査・要約し、DynamoDBに保存。Webアプリでの閲覧とメール配信の両方で届ける。

---

## ディレクトリ構成

```
/news-app
├── frontend/          # Next.js (静的エクスポート → S3 + CloudFront)
├── backend/           # Go (Lambda functions)
├── infra/             # Terraform
└── Makefile           # ビルド・デプロイ用
```

---

## Phase 1: 基盤構築

### 1-1. Backend Go プロジェクト初期化

```
/backend
├── cmd/
│   ├── api-settings/main.go      # 設定CRUD用Lambda
│   ├── api-articles/main.go      # 記事取得用Lambda
│   ├── api-auth/main.go          # 認証関連Lambda（Cognitoトリガー等）
│   └── news-collector/main.go    # ニュース収集用Lambda（EventBridge起動）
├── internal/
│   ├── handler/                   # HTTPハンドラー
│   │   ├── settings.go
│   │   ├── articles.go
│   │   └── auth.go
│   ├── middleware/
│   │   └── auth.go                # Cognito JWT検証ミドルウェア
│   ├── model/                     # データ構造体
│   │   ├── user.go
│   │   ├── settings.go
│   │   ├── article.go
│   │   └── schedule.go
│   ├── repository/                # DynamoDB操作
│   │   ├── settings.go
│   │   ├── articles.go
│   │   └── schedules.go
│   ├── service/                   # ビジネスロジック
│   │   ├── collector.go           # ニュース収集オーケストレーション
│   │   ├── scheduler.go           # EventBridge スケジュール管理
│   │   └── email.go               # SESメール送信
│   ├── ai/                        # AIプロバイダー
│   │   ├── provider.go            # インターフェース定義（Search + Summarize）
│   │   ├── claude.go
│   │   ├── openai.go
│   │   ├── gemini.go
│   │   ├── rotation.go            # ラウンドロビン
│   │   └── factory.go
│   ├── news/                      # ニュースソース
│   │   ├── fetcher.go             # RSSフェッチ
│   │   ├── rss.go
│   │   ├── search.go              # AI Web検索によるニュース調査
│   │   └── sources.go             # ジャンル→ソース設定
│   └── config/
│       └── config.go              # 環境変数・SSMパラメータ
├── go.mod
├── go.sum
└── Makefile
```

**主要Goライブラリ:**
- `github.com/aws/aws-lambda-go` - Lambdaハンドラー
- `github.com/aws/aws-sdk-go-v2` - AWS SDK (DynamoDB, SES, EventBridge, SSM, Cognito)
- `github.com/awslabs/aws-lambda-go-api-proxy` - API Gateway → net/http アダプター
- `github.com/mmcdole/gofeed` - RSS/Atomフィードパース
- `github.com/lestrrat-go/jwx` - Cognito JWT検証
- 各AI SDK (anthropic-sdk-go, go-openai, google genai)

### 1-2. DynamoDB テーブル設計

**`news-app-users`** - ユーザー情報
| Key | 属性 |
|-----|------|
| `pk`: `USER#<cognito_sub>` | `email`, `display_name`, `auth_provider` (email/google) |
| `sk`: `PROFILE` | `created_at`, `updated_at` |

**`news-app-settings`** - ユーザー設定
| Key | 属性 |
|-----|------|
| `pk`: `USER#<cognito_sub>` | `preferred_times`, `genres`, `ai_provider` |
| `sk`: `SETTINGS` | `delivery_email` (配信先アドレス、ログインメールと別可), `created_at`, `updated_at` |

**`news-app-articles`** - 記事データ（AI調査結果）
| Key | 属性 |
|-----|------|
| `pk`: `USER#<cognito_sub>` | `delivery_date`, `genre`, `title`, `summary` (markdown) |
| `sk`: `ARTICLE#<timestamp>#<ulid>` | `sources` (元記事URL一覧), `ai_provider`, `ai_model` |
|  | `search_queries` (AIが使用した検索クエリ), `email_sent`, `created_at` |

GSI `gsi-delivery-date`: pk=`delivery_date`, sk=`pk` → 日付別クエリ用

**`news-app-schedules`** - スケジュール管理
| Key | 属性 |
|-----|------|
| `pk`: `SCHEDULE#<id>` | `user_id`, `cron_expression`, `rule_arn`, `enabled`, `genres` |
| `sk`: `META` | `created_at` |

### 1-3. Cognito 認証設計

**User Pool:**
- Email + パスワード サインアップ/サインイン
- Google フェデレーテッドサインイン（Google Identity Provider連携）
- メール検証必須
- パスワードポリシー: 8文字以上

**App Client:**
- SPA用（シークレットなし）
- OAuth 2.0フロー: Authorization Code with PKCE
- Hosted UI または Amplify UI Components

**API Gateway認証:**
- Cognito User Pool Authorizer
- JWTトークンを `Authorization: Bearer <id_token>` で送信
- Lambda内で `cognito_sub` をユーザーIDとして使用

### 1-4. Terraform 基盤（stg / prod 環境分離）

```
/infra
├── modules/                        # 共通モジュール（環境非依存）
│   ├── cognito/                    # User Pool, App Client, Google IdP, ドメイン
│   ├── dynamodb/                   # 4テーブル + GSI
│   ├── lambda/                     # 4関数, IAMロール, arm64
│   ├── api-gateway/                # REST API (非HTTP API), Cognito Authorizer
│   ├── eventbridge/                # Scheduler用IAM
│   ├── ses/                        # メール送信設定
│   ├── frontend/                   # S3 + CloudFront + OAC
│   ├── ssm/                        # AIプロバイダーAPIキー保管
│   └── monitoring/                 # CloudWatch
├── envs/
│   ├── stg/                        # ステージング環境
│   │   ├── main.tf                 # modulesを呼び出し、stg用パラメータ
│   │   ├── variables.tf
│   │   ├── outputs.tf
│   │   ├── backend.tf              # S3 backend (stg用stateファイル)
│   │   └── terraform.tfvars
│   └── prod/                       # 本番環境
│       ├── main.tf                 # modulesを呼び出し、prod用パラメータ
│       ├── variables.tf
│       ├── outputs.tf
│       ├── backend.tf              # S3 backend (prod用stateファイル)
│       └── terraform.tfvars
```

**環境分離の方針:**
- `modules/` に全リソース定義、`envs/stg/` と `envs/prod/` から呼び出し
- 環境ごとに異なるもの: DynamoDBテーブル名プレフィックス、Lambda関数名、API Gatewayステージ、CloudFrontドメイン、Cognitoユーザープール
- stgで検証してからprodにデプロイ
- tfstateはS3バックエンドで環境別に管理

**API Gateway:**
- REST API形式を採用（HTTP APIではない）
- REST APIのステージ: `stg`, `prod`
- Cognito User Pool Authorizerでエンドポイント保護
- リソースポリシー、使用量プラン、APIキー管理が可能

---

## Phase 2: ニュースパイプライン

### 2-1. ニュース調査フロー

```
ジャンル設定
  ↓
1. RSSフィード取得（ジャンル別の主要ソース）
  ↓
2. AIによるWeb検索・調査
   - ジャンルに基づき検索クエリを生成
   - Web検索API（Google Custom Search or Tavily等）で最新ニュースを取得
   - AIが検索結果を分析・重要記事を選定
  ↓
3. AI要約生成
   - RSS + Web検索で収集した記事をまとめてAIに送信
   - ジャンルごとにダイジェスト形式で要約
  ↓
4. DynamoDBに保存（検索クエリ、ソースURL含む）
  ↓
5. SESでメール配信（ユーザー指定の配信先アドレス宛）
```

### 2-2. AIプロバイダー実装

```go
type Provider interface {
    // ジャンルに基づきニュースを検索・調査
    Search(ctx context.Context, req SearchRequest) (*SearchResponse, error)
    // 収集した記事を要約
    Summarize(ctx context.Context, req SummarizeRequest) (*SummarizeResponse, error)
    Name() string
}
```

- Claude → OpenAI → Gemini の順に実装
- Web検索: AIのツール利用機能（Claude tool_use, OpenAI function calling）でWeb検索を実行、または外部検索API経由
- `rotation.go`: ラウンドロビン（当日の記事数 % プロバイダー数）

### 2-3. news-collector Lambda
- EventBridge Scheduler（タイムゾーン `Asia/Tokyo` 対応）でトリガー
- フロー: ユーザー設定読込 → ジャンル別にRSS + AI検索 → AI要約 → DynamoDB保存 → SESメール送信
- タイムアウト: 5分、メモリ: 512MB

---

## Phase 3: API & メール

### 3-1. APIエンドポイント

```
# 認証不要
GET    /api/v1/health

# Cognito認証必須（以下すべて）
GET    /api/v1/settings          # 自分の設定取得
PUT    /api/v1/settings          # 設定更新（時間帯・ジャンル・AIプロバイダー・配信先メール）
GET    /api/v1/articles          # 自分の記事一覧（date, genre でフィルタ）
GET    /api/v1/articles/{id}     # 記事詳細
POST   /api/v1/collect/trigger   # 手動トリガー（テスト用）
```

認証: API Gateway REST API + Cognito User Pool Authorizer

### 3-2. メール送信
- SES + Go `html/template`（`go:embed`でテンプレート埋め込み）
- 宛先: ユーザーが設定画面で登録した `delivery_email`
- 件名: `[News Digest] 2026-03-16 07:00 - Technology, Business`
- ジャンルごとのセクション + ソースリンク + Webアプリへのリンク

---

## Phase 4: フロントエンド

```
/frontend/src
├── app/
│   ├── layout.tsx             # 共通レイアウト（ヘッダー、認証状態表示）
│   ├── page.tsx               # ホーム（今日のダイジェスト）
│   ├── login/page.tsx         # ログイン（Email + Google）
│   ├── signup/page.tsx        # サインアップ
│   ├── settings/page.tsx      # 設定（時間帯・ジャンル・AIプロバイダー・配信先メール）
│   ├── history/page.tsx       # 過去のダイジェスト閲覧
│   └── articles/[id]/page.tsx # 記事詳細
├── components/
│   ├── ArticleCard.tsx
│   ├── ArticleDetail.tsx
│   ├── SettingsForm.tsx       # 時間帯、ジャンル、AI、配信先メール設定
│   ├── AuthForm.tsx           # ログイン/サインアップフォーム
│   ├── GoogleSignInButton.tsx
│   ├── GenreBadge.tsx
│   ├── Header.tsx
│   └── ProtectedRoute.tsx     # 認証ガード
├── lib/
│   ├── api.ts                 # APIクライアント（JWT付きfetch）
│   ├── auth.ts                # Cognito認証ヘルパー（Amplify or amazon-cognito-identity-js）
│   └── types.ts
└── hooks/
    ├── useAuth.ts             # 認証状態管理
    ├── useSettings.ts
    └── useArticles.ts
```

- `next.config.js`: `output: 'export'`（静的エクスポート）
- 認証ライブラリ: `aws-amplify` (Auth module) or `amazon-cognito-identity-js`
- Tailwind CSS
- 未ログイン時はログインページにリダイレクト

---

## 実装順序

| 順番 | 内容 | 成果物 |
|------|------|--------|
| 1 | Go module初期化 + model/config定義 | `/backend` 基本構造 |
| 2 | Terraform: modules + stg環境 (Cognito, DynamoDB, IAM, SSM) | stg認証基盤 + テーブル |
| 3 | `api-auth` + `api-settings` Lambda | 認証 + 設定CRUD |
| 4 | ニュースフェッチャー（RSS + AI検索）+ AIプロバイダー(Claude) | ニュース調査・要約 |
| 5 | `news-collector` Lambda | 定期実行パイプライン → DynamoDB保存 |
| 6 | Terraform: EventBridge, SES | スケジュール・メール |
| 7 | `api-articles` Lambda + メール送信 | 記事API + メール |
| 8 | Terraform: API Gateway REST API (Cognito Authorizer) | stg API公開 |
| 9 | Next.js初期化 + 認証画面 + 各ページ | フロントエンド |
| 10 | Terraform: S3, CloudFront (stg) | stgデプロイ完了 |
| 11 | stg環境でE2E検証 | 動作確認 |
| 12 | Terraform: prod環境構築 | prodデプロイ完了 |

---

## 検証方法

1. **認証**: Cognito Hosted UIまたはフロントエンドからEmail/Googleログインを確認
2. **Backend単体**: `go test ./...` で各パッケージのユニットテスト
3. **API動作**: `curl` + JWT トークンでAPIエンドポイントに直接リクエスト
4. **ニュース収集**: `POST /api/v1/collect/trigger` で手動トリガーし、DynamoDBとメールを確認
5. **フロントエンド**: `next dev` でローカル確認後、S3デプロイしてCloudFront経由で確認
6. **E2E**: サインアップ → 設定登録 → スケジュール実行 → 記事表示 → メール受信の一連フロー

---

## 設計判断

- **Cognito認証**: Email + Google対応。API Gateway Cognito Authorizerで保護
- **Lambda分割**: API系(高速応答)とcollector(長時間実行)で分離、IAM権限も最小化
- **AI調査**: RSSフィード＋AIによるWeb検索の二段構え。AIのtool use機能で検索実行
- **配信先メール**: ログインメールとは別にユーザーが設定可能
- **静的エクスポート**: Node.jsサーバー不要、S3+CloudFrontでほぼ無料運用
- **DynamoDB On-Demand**: 低トラフィックで費用最適
- **Graviton (arm64)**: Lambdaコスト20%削減
