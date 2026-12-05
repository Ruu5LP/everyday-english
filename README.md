# Everyday English

日常会話や旅行で使える英語を学びたい人向けの、ローカル試作品です。Laravel GoとReactで作っています。

- 英語学習記事・英会話動画・音声の自動更新、カテゴリ絞り込み
- メールアドレス・パスワードによるローカル登録とログイン
- Chrome拡張で保存した表現の自動翻訳とカード形式の復習
- データはこのパソコンのSQLiteに保存されます

Googleログイン、メール認証、パスワード再設定、外部公開は対象外です。実際にお使いのパスワードや個人情報は入力しないでください。

## 記事・動画・音声の更新

トップページを開くと、ENGLISH JOURNALの英語学習記事一覧、バイリンガール英会話・VOA Learning EnglishのYouTubeフィード、Hapa英会話 Podcast・BBC Learning Englishの音声フィードをバックグラウンドで取得します。その後はアプリを起動している間、6時間ごとに更新します。ページを開いたままでも定期的に表示が更新されます。アプリを停止している間は更新されません。

取得に失敗した場合は配信元ごとに前回の結果を残します。取得前は登録済みの記事と動画を表示します。記事の分類はタイトルに基づくため、実際の内容と異なる場合があります。画像は配信元から読み込みます。公開する際は各配信元の利用条件や画像利用について確認が必要です。

取得先が別のドメインへリダイレクトした場合は追跡せず、その配信元の前回の結果を維持します。配信元が移転した場合は取得先の確認と更新が必要です。

## 起動方法

Go 1.27.4以降、Node.js 24.11以降（または22.18以降）が必要です。プロジェクトフォルダで次を順番に実行します。

```sh
npm ci
cp .env.example .env
go run . key:generate
go run . migrate
npm run build
go run . serve
```

ブラウザで http://127.0.0.1:8000 を開いてください。終了はターミナルで `Ctrl+C` です。2回目以降は `go run . serve` で起動できます。記事や画面のコードを変更した場合は、必要に応じて `npm run build` を再実行してください。

ログインに使うユーザーや単語帳は `storage/database.sqlite` に保存されます。このデータベースと `.env` はGit管理対象外です。


## Chrome拡張の使い方

1. 上記の手順でアプリを起動し、ブラウザでログインします。未ログインの場合は保存途中でログインできます。
2. Chromeで `chrome://extensions` を開き、「デベロッパーモード」をオンにします。
3. 「パッケージ化されていない拡張機能を読み込む」を押し、このプロジェクトの `chrome-extension` フォルダを選びます。
4. 任意のHTTPまたはHTTPSページで単語・フレーズを選択して右クリックし、「単語帳に保存」を選びます。
5. 開いた画面で選択内容と元ページを確認し、必要なら意味を入力して保存します。

選択した文字とページのURLをこのパソコンで動くアプリに渡します。パソコン版Chromeでは英語を日本語に端末内で自動翻訳します。初回は翻訳データの準備が必要です。翻訳結果は保存前や単語帳で修正できます。意味が空の保存済み単語も単語帳を開くと翻訳されます。保存操作にはアプリを起動しておく必要があります。Chrome内部のページなど、HTTP/HTTPS以外のページでは使えません。拡張機能を変更した場合は `chrome://extensions` で更新ボタンを押してください。

元URLから認証情報、主な機密パラメータ、フラグメントを除去します。すべての秘密情報を自動検出できるわけではないため、保存前にURLを確認してください。フラグメントでページ内の場所を指定するリンクは、その位置が引き継がれません。

## コードの構成

単語帳のサーバー処理は `handlers/vocabulary/` にまとめています。`custom.go` は利用者自身が保存した表現、`presets.go` はサイト内の定型フレーズ、`translations.go` は自動翻訳された意味の保存、`index.go` は両方の一覧表示を担当します。データはそれぞれ既存の `custom_phrases`、`saved_phrases` テーブルに保存します。

記事・動画・音声の自動更新は `learning/updates/` にあります。`catalog.go` が更新と表示用の一覧をまとめ、`fetch.go` と `cache.go` が取得とキャッシュ、`articles.go`・`videos.go`・`podcast.go` が配信元ごとの解析を担当します。

## 検証

```sh
go test ./...
go test -race ./...
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
node --test tests/extension/background.test.mjs
npm run check
npm run types:check
npm run types:check:extension
npm run test:frontend
npm run build
npm audit --audit-level=moderate
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

[開発ルール](AGENTS.md)、[セキュリティ](SECURITY.md)、[仕様](docs/spec.md)も参照してください。
