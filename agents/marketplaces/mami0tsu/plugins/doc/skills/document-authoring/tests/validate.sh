#!/bin/sh
set -eu

test_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd -P)
author=$test_dir/../scripts/author
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cd "$scratch"

reject() {
    expected=$1
    shift
    if "$@" >stdout 2>stderr; then
        printf 'Expected rejection: %s\n' "$*" >&2
        exit 1
    fi
    # 不正な入力で標準出力にデータを出すと、後続処理が受け取ることがある。
    [ ! -s stdout ]
    grep -Fq -- "$expected" stderr || { cat stderr >&2; exit 1; }
}

"$author" config > config.json
grep -Fq '"language": "auto"' config.json
grep -Fq '"maxRevisionPasses": 2' config.json

printf '%s\n' '{"language":"ja","template":"my template.md"}' > settings.json
"$author" config settings.json > config.json
grep -Fq '"language": "ja"' config.json
grep -Fq '"template": "my template.md"' config.json
grep -Fq '"maxRevisionPasses": 2' config.json

printf '%s\n' '{"maxRevisionPasses":-1}' > invalid.json
reject maxRevisionPasses "$author" config invalid.json
printf '%s\n' '{"maxRevisonPasses":1}' > invalid.json
reject 'field not allowed' "$author" config invalid.json
printf '%s\n' '{ broken json' > invalid.json
reject 'invalid JSON' "$author" config invalid.json
reject 'cannot read file' "$author" config missing.json

cat > constraints.cue <<'CUE'
package authoring
#Config: {language: "en"}
CUE
"$author" config --constraints constraints.cue > config.json
grep -Fq '"language": "en"' config.json
reject 'conflicting values' "$author" config --constraints constraints.cue settings.json

"$author" plan "$test_dir/fixtures/plan.json" > plan.json
grep -Fq '"id": "next-action"' plan.json
sed '/"purpose": /d' plan.json > invalid.json
reject 'purpose: field is required' "$author" plan invalid.json
sed 's/"kind": "paragraph"/"kind": "timeline"/' plan.json > invalid.json
reject '.kind:' "$author" plan invalid.json

"$author" document "$test_dir/fixtures/document.json" > document.json
grep -Fq '"text": "Send the updated agenda to the team before 10:00."' document.json
printf '%s\n' '{"title":"T","sections":[{"blocks":[{"id":"example","kind":"paragraph"}]}]}' > invalid.json
reject '.text: field is required' "$author" document invalid.json
printf '%s\n' '{"title":"T","sections":[{"blocks":[{"id":"same","kind":"paragraph","text":"A"},{"id":"same","kind":"paragraph","text":"B"}]}]}' > invalid.json
reject 'list.UniqueItems' "$author" document invalid.json
printf '%s\n' '{"title":"T","sections":[{"blocks":[{"id":"table","kind":"table","headers":["A","B"],"rows":[["one"]]}]}]}' > invalid.json
reject '.rows' "$author" document invalid.json
printf '%s\n' '{"title":"T","sections":[{"blocks":[{"id":"plot","kind":"chart","alt":"Trend","path":"plot.png"}]}]}' > invalid.json
reject '.source: field is required' "$author" document invalid.json
printf '%s\n' '{"title":"T","sections":[{"blocks":[{"id":"plot","kind":"image","alt":"Trend","path":"assets/../plot.png"}]}]}' > invalid.json
reject '.path:' "$author" document invalid.json
printf '%s\n' '{"title":"T","sections":[{"blocks":[{"id":"example","kind":"paragraph","text":"A","citations":["missing"]}]}]}' > invalid.json
reject '_unknownCitationIDs' "$author" document invalid.json
printf '%s\n' '{"title":"T","sources":[{"id":"guide","title":"First title"},{"id":"guide","title":"Second title"}],"sections":[{"blocks":[{"id":"example","kind":"paragraph","text":"A"}]}]}' > invalid.json
reject '_sourceIDs' "$author" document invalid.json
printf '%s\n' '{"title":"T","sources":[{"id":"one","title":"First title","url":"https://example.test/guide"},{"id":"two","title":"Second title","url":"https://example.test/guide"}],"sections":[{"blocks":[{"id":"example","kind":"paragraph","text":"A"}]}]}' > invalid.json
reject '_sourceURLs' "$author" document invalid.json

cat > constraints.cue <<'CUE'
package authoring
#Document: { title: =~"^Tomorrow" }
CUE
"$author" document --constraints constraints.cue document.json > /dev/null
sed 's/Tomorrow/Today/' document.json > invalid.json
reject 'title:' "$author" document --constraints constraints.cue invalid.json
cat > replacement.cue <<'CUE'
package authoring
#Document: { title!: "Custom title", body!: string }
CUE
printf '%s\n' '{"title":"Custom title","body":"Custom content"}' > custom.json
"$author" document --schema replacement.cue custom.json > custom-output.json
grep -Fq '"body": "Custom content"' custom-output.json

mkdir no-tools
# CLI が CUE の不在を調べる箇所まで進めるよう、dirname を実行パスに残す。
ln -s "$(command -v dirname)" no-tools/dirname
reject 'required executable not found: cue' env PATH="$scratch/no-tools" "$author" config
printf '%s\n' 'Configuration and schema tests passed.'
