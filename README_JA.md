<!-- SEERCAT-CUSTOM(fork-update) -->
# SeerCat · Sub2API

[简体中文](README.md) · [English](README_EN.md) · 日本語

SeerCat は [Sub2API](https://github.com/Wei-Shaw/sub2api) を基に [gokele](https://github.com/gokele/sub2api) が独自に保守する AI API ゲートウェイです。複数のアカウントへの振り分け、利用枠の管理、エラーの調査を管理画面から行えます。

## インストールと更新

[リリースページ](https://github.com/gokele/sub2api/releases/latest)から、同じバージョンの Linux amd64 用アーカイブと `checksums.txt` をダウンロードします。`sha256sum -c checksums.txt` で検証してから展開してください。アーカイブには管理画面を内蔵した実行ファイル `sub2api` だけが入っています。実行には PostgreSQL と Redis が必要です。

移行前にデータベース、設定、データディレクトリ、実行ファイルをバックアップしてください。既存の鍵と `DATA_DIR` はそのまま使用します。Gemini CLI または Antigravity の OAuth を使う場合は、[環境変数の一覧](README_CN.md#google-oauth)を確認してください。

移行後は管理画面のバージョン表示から更新を確認できます。v0.2.30 からの初回更新には通常の再起動が必要です。v0.2.31-seerCat.1 以降、Linux では標準でホットアップグレードが使用できます。`CONFIG_FILE` と `DATA_DIR` がどちらも未設定の場合、実行ファイルと同じディレクトリの `config.yaml` が優先されます。

## GPT-6.3 Astra の互換設定

接続先が `persistent` を要求する場合に限り、対象の OpenAI API キーまたは OAuth アカウントで互換設定を有効にします。対象リクエストの推論強度を `disabled` から `persistent` に変換します。グループの上限設定が優先されます。

一括編集の初期値は「変更なし」です。HTTP または SSE の Responses リクエストが失敗した場合は、上流イベントの `gpt63_persistent` で送信時の推論強度を確認できます。

[変更履歴](FORK-NOTICE.md) · [ローカルビルド](DEV_GUIDE.md) · [上流の日本語ドキュメント](https://github.com/Wei-Shaw/sub2api/blob/v0.2.31/README_JA.md)

Copyright (c) 2026 Wesley Liddick

[GNU LGPL v3.0 以降](LICENSE) · [GNU GPL v3 全文](LICENSE-GPL-3.0)
