# sslmon — ドメイン / SSL CLI ツール

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT) [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)]()

**言語:** [English](README.md) | [中文](README-zh.md) | [日本語](README-ja.md)

ドメイン登録情報（WHOIS/RDAP）とSSL証明書の詳細を照会するコマンドラインツールです。純粋なGo実装、ゼロ依存、シングルバイナリでクロスプラットフォームに対応。

## クイックスタート

### ダウンロード

[Releases](https://github.com/firesh/sslmon-cli/releases) から各プラットフォームの最新バイナリをダウンロードするか、ソースからビルドします：

```bash
git clone https://github.com/firesh/sslmon-cli.git
cd sslmon-cli
make build        # ローカルビルド → ./sslmon
make build-all    # 全プラットフォーム向けクロスコンパイル → dist/
```

### 使い方

```bash
# ドメイン登録情報を照会
sslmon domain sslmon.dev

# SSL証明書をチェック
sslmon ssl sslmon.dev
sslmon ssl sslmon.dev --port 8443
```

## コマンド

### `sslmon domain <ドメイン>`

RDAP（WHOISフォールバック）でドメインの登録日・有効期限・レジストラ・ステータスを照会します。

**出力:** JSONオブジェクト：
- `domain` — 照会したドメイン
- `registrationDate` — 登録日（ISO 8601）
- `expirationDate` — 有効期限日（ISO 8601）
- `registrar` — レジストラ名
- `registrant` — 登録者情報（取得可能な場合）
- `status` — ドメインステータス
- `daysUntilExpiry` — 有効期限までの日数

### `sslmon ssl <ドメイン> [--port 443]`

SSL証明書の有効性・発行者・有効期限をチェックします。

**出力:** JSONオブジェクト：
- `domain` — 照会したドメイン
- `validFrom` — 証明書の有効開始日（ISO 8601）
- `validTo` — 証明書の有効期限日（ISO 8601）
- `issuer` — 証明書発行者のCN
- `subject` — 証明書サブジェクトのCN
- `isValid` — 証明書が現在有効かどうか
- `daysUntilExpiry` — 有効期限までの日数

## 例

```bash
$ sslmon domain sslmon.dev
{
  "domain": "sslmon.dev",
  "registrationDate": "2023-05-08T10:04:19Z",
  "expirationDate": "2027-05-08T10:04:19Z",
  "registrar": "CloudFlare, Inc.",
  "status": "client transfer prohibited",
  "daysUntilExpiry": 378
}

$ sslmon ssl sslmon.dev
{
  "domain": "sslmon.dev",
  "validFrom": "2026-02-01T00:00:00Z",
  "validTo": "2026-06-01T23:59:59Z",
  "issuer": "R12",
  "subject": "sslmon.dev",
  "isValid": true,
  "daysUntilExpiry": 32
}
```

## 対応プラットフォーム

| プラットフォーム | アーキテクチャ |
|------------------|----------------|
| Linux | amd64, arm64 |
| macOS | amd64, arm64 |
| Windows | amd64 |

## 関連プロジェクト

- [sslmon-mcp](https://github.com/firesh/sslmon-mcp) — 同じドメイン/SSL照会のMCPサーバー、Claude、Gemini、QwenなどのAIツールと直接統合。

## ライセンス

MIT
