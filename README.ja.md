# README Finder

[English](./README.md) | **日本語**

> ワークスペース内のすべての `README.md` から `# Overview` セクションを収集し、あいまい検索で目的のディレクトリへ一瞬で移動できる、軽量・高速なターミナル UI ツールです。

[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](./LICENSE)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey.svg)](#動作要件)
[![Built with Bubble Tea](https://img.shields.io/badge/TUI-Bubble%20Tea-ff69b4.svg)](https://github.com/charmbracelet/bubbletea)

# Overview

`readme-finder` はカレントディレクトリ配下を再帰的に走査し、各 `README.md` の `# Overview` セクションを抽出して、インタラクティブな逐次検索 UI に表示します。一覧から選ぶだけで、シェルがそのディレクトリへ `cd` できる状態になります。パスをコピー＆ペーストする必要はありません。このセクション自体が、本リポジトリに対して本ツールが索引する対象です。プロジェクトが自身のドッグフーディングを実践しています。

## 目次

- [なぜ作ったか](#なぜ作ったか)
- [特徴](#特徴)
- [デモ](#デモ)
- [動作要件](#動作要件)
- [インストール](#インストール)
- [シェル連携](#シェル連携)
- [使い方](#使い方)
- [仕組み](#仕組み)
- [`# Overview` 規約](#-overview-規約)
- [設定](#設定)
- [プロジェクト構成](#プロジェクト構成)
- [開発](#開発)
- [コントリビューション](#コントリビューション)
- [ライセンス](#ライセンス)

## なぜ作ったか

モノレポや多数のプロジェクトが並ぶディレクトリでは、「どこに何があるか」を一番手早く思い出させてくれるのは、各 `README.md` 冒頭の一段落の要約です。`readme-finder` は、そうした散在する要約を一つの検索可能なインデックスにまとめ、ディレクトリ間移動の手間を取り除きます。

## 特徴

- **再帰的な探索** — カレントディレクトリ配下のすべての `README.md`（大文字小文字を区別しない）を探索します。隠しディレクトリや `node_modules`・`dist` などのノイズはスキップします。
- **`# Overview` の抽出** — 各ファイルから `# Overview` セクションのみを抽出するため、検索インデックスが要点に絞られます。1 つのファイルに複数の Overview があっても、それぞれ取り込みます。
- **逐次あいまい検索** — 入力に応じて、ファイルパスと Overview 本文の両方をリアルタイムに絞り込みます。一致箇所はハイライトされ、関連度順に並びます。
- **コピー不要のジャンプ** — 選択すると `cd` コマンドを出力し、付属のシェル関数がそれを実行して、目的のディレクトリに即座に移動します。
- **高速・自己完結** — 単一の静的リンク Go バイナリ。ランタイムもインタプリタも不要で、依存も最小限です。
- **クロスプラットフォーム** — macOS・Linux・Windows でビルドできます。

## デモ

```text
 README Finder

 Found 12 Overview(s).

 PATH                          OVERVIEW
 Search Overviews: logger
 > internal/log/README.md      Structured, leveled logging with zero-allocation hot path...
   pkg/audit/README.md         Audit-log writer that fans out to multiple sinks...

 ↑↓ or Ctrl+P / Ctrl+N navigate  ·  Ctrl+U clear  ·  Ctrl+W delete word  ·  Enter select
```

## 動作要件

- **Go 1.24 以降**（ソースからビルドする場合のみ）
- `cd` 連携には **POSIX シェル**（`bash` または `zsh`）または **PowerShell 5.1 以降** が必要です。バイナリ自体はどの環境でも動作しますが、シェルフックは親プロセスのディレクトリを変更するためにシェルの評価機能を利用します。

## インストール

### ソースからビルド（推奨）

```bash
git clone https://github.com/tamutamu/readme-finder-go.git
cd readme-finder-go
go build -o bin/readme-finder ./cmd/readme-finder
```

[`just`](https://github.com/casey/just) がインストールされている場合は、次のコマンドも使えます。

```bash
just build      # ./bin/readme-finder を生成
just install    # ビルドして GOBIN へ go install
```

### `go install` を使う場合

```bash
go install github.com/tamutamu/readme-finder-go/cmd/readme-finder@latest
```

`GOBIN`（通常は `$(go env GOPATH)/bin`）が `PATH` に含まれていることを確認してください。

## シェル連携

`readme-finder` は、それ単体では親シェルのディレクトリを変更できません（これはどのプロセスでも同じです）。代わりに `cd` コマンドを出力し、小さなシェル関数がそれを評価します。

### bash / zsh

お使いのシェル設定ファイル（`~/.zshrc` や `~/.bashrc`）に次の 1 行を追記してください。

```bash
eval "$(readme-finder --setup)"
```

これにより `rfd` 関数が定義されます。

```bash
rfd() {
  local output=$(readme-finder --print </dev/tty)
  if [[ -n "$output" ]]; then
    eval "$output"
  fi
}
```

シェルを再読み込み（または新しいターミナルを起動）すれば準備完了です。

### PowerShell

`--setup-pwsh` フラグで PowerShell 用の関数を生成できます。PowerShell プロファイル（`$PROFILE`）に次の 1 行を追記してください。

```powershell
Invoke-Expression (readme-finder --setup-pwsh)
```

これにより `rfd` 関数が定義されます。

```powershell
function rfd {
    $output = readme-finder --print
    if ($output) {
        Invoke-Expression $output
    }
}
```

`notepad $PROFILE` または `code $PROFILE` でプロファイルを開いて上記の行を追記し、再読み込みします。

```powershell
. $PROFILE
```

> **補足:** PowerShell のコマンド置換（`$( )`）は標準入力とターミナルの接続を切断しないため、`/dev/tty` へのリダイレクトは不要です。

## 使い方

1. 任意の場所で `rfd` と入力し、**Enter** を押します。
2. 検出された Overview の一覧が表示されます。
3. 文字を入力すると、その場で絞り込まれます。
4. 目的のディレクトリにカーソルを合わせて **Enter** を押します。
5. 選択したディレクトリへシェルが自動的に `cd` します。

### キー操作

| キー | 動作 |
| --- | --- |
| `↑` / `Ctrl+P` | カーソルを上へ |
| `↓` / `Ctrl+N` | カーソルを下へ |
| *文字入力* | 一覧を逐次絞り込み |
| `Ctrl+W` | 直前の検索ワードを削除 |
| `Ctrl+U` | 検索クエリ全体をクリア |
| `Enter` | 選択中の項目を確定 |
| `Esc` / `Ctrl+C` | ディレクトリを変更せずキャンセル |

### コマンドラインフラグ

| フラグ | 説明 |
| --- | --- |
| `--setup` | bash/zsh 用の `rfd` 関数を出力します（`eval` と組み合わせて使用）。 |
| `--setup-pwsh` | PowerShell 用の `rfd` 関数を出力します（`Invoke-Expression` と組み合わせて使用）。 |
| `--print` | ピッカーを起動し、`cd` コマンドのみを出力します（`rfd` が内部的に使用）。 |

フラグなしで実行すると、ピッカーを起動し、改行付きで `cd` コマンドを出力します。

## 仕組み

1. **クロール** — カレントディレクトリを起点にツリーを走査し、`README.md` という名前のファイルを収集します。隠しディレクトリ（`.` で始まるもの）と設定済みのスキップ対象（`node_modules`、`dist`）は除外されます。
2. **パース** — 各ファイルから `# Overview` 見出しを探します。`# Overview` 見出しから次の見出しまでのテキストを取得し、空白を整形して要約に切り詰めます。
3. **検索** — クエリをトークンに分割し、すべてのトークンがパスまたは要約のどこかに一致する必要があります。一致はランク付けされ、パスレベルかつ前方の一致が上位に表示されます。一致範囲は UI 上でハイライトされます。
4. **選択と出力** — 選んだ項目のディレクトリを `cd` コマンドとして出力し、`rfd` シェル関数がそれを評価します。

## `# Overview` 規約

`readme-finder` がインデックス化するのは、レベル 1 の `# Overview` 見出し配下のコンテンツのみです。ディレクトリを検索対象にするには、その `README.md` に次のようなセクションを追加します。

```markdown
# My Service

# Overview
受信した Webhook を処理し、署名を検証して、ワーカープール向けに
ジョブをキューイングします。`/hooks` HTTP エンドポイントを所有します。

## Details
...
```

マッチングのルール:

- 見出しは **レベル 1**（`# Overview`）である必要があります。`## Overview` は無視されます。
- マッチングは **大文字小文字を区別しません**（`# overview`、`# OVERVIEW` でも動作）。
- 先頭の空白は 3 つまで、末尾の閉じ `#` は任意で許容されます。
- 取得は、任意のレベルの次の見出しで終了します。

## 設定

デフォルト値は [`internal/config/config.go`](./internal/config/config.go) にあります。

| 設定 | デフォルト | 意味 |
| --- | --- | --- |
| `SkipDirNames` | `node_modules`, `dist` | クロール時に除外するディレクトリ名。 |
| `SummaryMaxLength` | `240` | 各 Overview 要約の最大長（ルーン単位）。 |
| `PageSize` | `10` | ピッカーで 1 ページに表示する行数。 |

## プロジェクト構成

```text
.
├── cmd/readme-finder/      # メインのエントリポイント
└── internal/
    ├── app/                # CLI の組み立て、フラグ解析、オーケストレーション
    ├── config/             # デフォルト設定
    ├── crawler/            # README.md の再帰的探索
    ├── domain/             # コア型（SearchItem, Match）
    ├── parser/             # # Overview セクションの抽出
    ├── search/             # トークン化・ランク付けされた部分一致検索
    └── ui/                 # Bubble Tea によるインタラクティブピッカー
```

本コードベースは、クリーンな層状設計に従っています。中心に純粋なドメイン型を置き、クロール・パース・検索・表示をそれぞれ独立した、個別にテスト可能なパッケージとして実装しています。

## 開発

本プロジェクトはタスクランナーとして [`just`](https://github.com/casey/just) を使用します。

| コマンド | 説明 |
| --- | --- |
| `just build` | バイナリを `./bin` にコンパイルします。 |
| `just run` | `go run` でアプリを実行します。 |
| `just test` | すべてのテストを実行します（`go test -v ./...`）。 |
| `just fmt` | コードを整形します（`go fmt`）。 |
| `just vet` | 静的解析を実行します（`go vet`）。 |
| `just install` | ビルドして `GOBIN` へ `go install` します。 |
| `just clean` | ビルド成果物を削除します。 |

`just` がない場合も、対応する Go コマンドをそのまま使えます。

```bash
go test ./...
go vet ./...
go build ./cmd/readme-finder
```

中核パッケージ（`crawler`、`parser`、`search`、`ui`、`app`）には、テーブル駆動のユニットテストが付属しています。

## コントリビューション

コントリビューションを歓迎します。手順は次のとおりです。

1. リポジトリをフォークし、フィーチャーブランチを作成します。
2. 変更を加え、可能な範囲でテストを伴わせます。
3. PR を開く前に `just fmt`・`just vet`・`just test` を実行します。
4. 変更内容とその動機を説明したプルリクエストを作成します。

バグ報告や機能要望も、GitHub Issues から同様に歓迎します。

## ライセンス

[MIT License](./LICENSE) のもとで公開されています。
