#!/bin/sh
set -eu

test_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd -P)
author=$test_dir/../scripts/author
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cd "$scratch"

"$author" render "$test_dir/fixtures/blocks.json" > stdout.md
# 空行やコードフェンスの変化まで検出するため、Markdown 全体を照合する。
diff -u "$test_dir/fixtures/blocks.md" stdout.md
"$author" render --output 'reports with spaces/result.md' "$test_dir/fixtures/blocks.json"
cmp stdout.md 'reports with spaces/result.md'

"$author" render "$test_dir/fixtures/citations.json" > citations.md
diff -u "$test_dir/fixtures/citations.md" citations.md
sed 's/"citations": \["guide"\]/"citations": []/' "$test_dir/fixtures/citations.json" > single.json
"$author" render single.json > single.md
grep -Fq '[^guide]: [Operator guide]' single.md
if grep -Fq '## 参考情報' single.md; then
    printf '%s\n' 'Unexpected reference list for sources cited only once.' >&2
    exit 1
fi

cat > template.md <<'TEMPLATE'
Title: {{ title }}
{% for section in sections %}
{% for block in section.blocks %}
{{ block.text }}
{% endfor %}
{% endfor %}
TEMPLATE
"$author" render --template template.md "$test_dir/fixtures/document.json" > custom.md
grep -Fxq "Title: Tomorrow’s agenda" custom.md
grep -Fxq 'Send the updated agenda to the team before 10:00.' custom.md

cat > replacement.cue <<'CUE'
package authoring
#Document: { body!: string }
CUE
printf '%s\n' '{{ body }}' > replacement.md
printf '%s\n' '{"body":"Custom body"}' > replacement.json
"$author" render --schema replacement.cue --template replacement.md replacement.json > custom.md
grep -Fxq 'Custom body' custom.md

assert_failed_without_overwriting() {
    if "$@" >stdout 2>stderr; then
        printf 'Expected rejection: %s\n' "$*" >&2
        exit 1
    fi
    [ ! -s stdout ]
    [ -s stderr ]
    grep -Fxq 'keep existing content' existing.md
}

# 内容のあるファイルを出力先に使い、失敗時の切り詰めを検出する。
printf '%s\n' 'keep existing content' > existing.md
printf '%s\n' '{}' > invalid.json
assert_failed_without_overwriting "$author" render --output existing.md invalid.json
printf '%s\n' '{% if broken %}' > invalid.md
assert_failed_without_overwriting "$author" render --template invalid.md --output existing.md "$test_dir/fixtures/document.json"
assert_failed_without_overwriting "$author" render --template existing.md --output ./existing.md "$test_dir/fixtures/document.json"
grep -Fq 'output would overwrite' stderr

mkdir no-knap
# CLI が Knap の不在を調べる箇所まで進めるよう、CUE と dirname を実行パスに残す。
ln -s "$(command -v cue)" no-knap/cue
ln -s "$(command -v dirname)" no-knap/dirname
assert_failed_without_overwriting env PATH="$scratch/no-knap" "$author" render --output existing.md "$test_dir/fixtures/document.json"
grep -Fq 'required executable not found: knap' stderr

printf '%s\n' 'Markdown rendering tests passed.'
