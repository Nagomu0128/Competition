#!/bin/bash
# 使い方: ./makefile.sh <コンテストの種類> <コンテスト番号>
# 例:     ./makefile.sh ABC 300
#   -> atcoder/ABC/300/{a,b,c}/main.go を作成する
set -euo pipefail

if [ $# -ne 2 ]; then
  echo "使い方: $0 <コンテストの種類> <コンテスト番号>  (例: $0 ABC 300)" >&2
  exit 1
fi

contest_type=$(printf '%s' "$1" | tr '[:lower:]' '[:upper:]')
contest_number=$2

if [[ ! $contest_type =~ ^[A-Z]+$ ]]; then
  echo "エラー: コンテストの種類は英字で指定してください: $1" >&2
  exit 1
fi
if [[ ! $contest_number =~ ^[0-9]+$ ]]; then
  echo "エラー: コンテスト番号は数字で指定してください: $2" >&2
  exit 1
fi

root=$(cd "$(dirname "$0")" && pwd)
contest_dir="atcoder/$contest_type/$contest_number"

for problem in a b c; do
  file="$contest_dir/$problem/main.go"
  # 解答済みのコードを上書きしない
  if [ -e "$root/$file" ]; then
    echo "スキップ (既に存在): $file"
    continue
  fi
  mkdir -p "$root/$contest_dir/$problem"
  cat > "$root/$file" <<'GO'
package main

func main() {
}
GO
  echo "作成: $file"
done
