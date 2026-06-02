# Go言語にマイグレーションした readme-finder 用のタスク定義

# Windows環境でのsh未検出エラーを防ぐためのシェル設定
set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

# OSごとの拡張子設定
binary_name := "readme-finder"
binary_ext := if os_family() == "windows" { ".exe" } else { "" }
binary_path := "bin/" + binary_name + binary_ext

# デフォルトタスク（タスク一覧を表示）
default:
    @just --list

# プロジェクトをビルドする
build:
    @echo "Building readme-finder..."
    go build -o {{binary_path}} ./cmd/readme-finder

# アプリケーションを実行する
run *args:
    go run ./cmd/readme-finder {{args}}

# テストを実行する
test:
    go test -v ./...

# コードのフォーマットを確認・適用する
fmt:
    go fmt ./...

# 静的解析を実行する
vet:
    go vet ./...

# ローカル環境にインストールする（GOBINに配置）
install: build
    go install ./cmd/readme-finder

# ビルド成果物を削除する
clean:
    {{ if os_family() == "windows" { "if (Test-Path bin) { Remove-Item -Recurse -Force bin }" } else { "rm -rf bin" } }}
