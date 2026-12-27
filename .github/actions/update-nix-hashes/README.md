# Update Nix hashes

Renovate が Nix パッケージや textlint の依存関係を変更した後に、hash を更新するローカルアクションです。
実行には Node.js 24 以降、Git、flake に対応した Nix を使います。
コミット済みの `dist/index.js` を使うため、実行時に依存パッケージをインストールする必要はありません。

リポジトリをチェックアウトして Nix を導入した後、ワークフローから次のように呼び出します。

```yaml
- uses: ./.github/actions/update-nix-hashes
  with:
    mode: changed
```

| モード | 動作 |
| --- | --- |
| `changed`（既定） | `HEAD` から変更されたパッケージと textlint の依存関係、リビジョンが変更されたプラグインの hash を更新します。 |
| `all` | `legacy-plugins.nix` に定義した全プラグインの hash を更新します。 |
| `check` | ファイルを変更せず、`legacy-plugins.nix` に定義した全プラグインの hash を検証します。 |

どのモードでも、処理が成功すると最後に `nix flake check --no-build --no-update-lock-file` を実行します。

Renovate の `postUpgradeTasks` は、変更をコミットする前にコマンドを実行します。
Renovate は GitHub ランナー上で実行し、事前に導入した Nix と Node.js、pnpm、gh を使います。
Nix の保存先を `/nix/store` に保つことで、公式バイナリキャッシュを利用できます。
PR の設定検証と Renovate の実行前に、保存先と `nix-update` の起動を確認します。

```sh
node .github/actions/update-nix-hashes/dist/index.js
```

ローカルで検証するときは、このコマンドに `--changed`、`--all`、`--check` のいずれかを渡します。
CLI 引数の指定は、環境変数 `INPUT_MODE` の指定より優先されます。

CI と Renovate はルートの `package.json` の `packageManager` で指定した pnpm を使います。
Nix で textlint をビルドするときは、`flake.lock` で固定した nixpkgs の pnpm を使います。

Nix はルートの `package.json` の `engines.node` で Node.js のメジャーバージョンを選び、`flake.lock` でパッチバージョンまで固定します。
Renovate と配布元検証の CI は、Home Manager と同じ Nix パッケージ `.#nodejs` を使います。

GitHub Actions は `runs.using` で指定した `node24` でこのアクションを実行します。
型検査には Node.js 26 系の型定義 `@types/node` を使います。

実装を変更したときは、リポジトリのルートで次のコマンドを実行します。

```sh
nix shell .#nodejs
cd .github/actions/update-nix-hashes
pnpm install --frozen-lockfile --ignore-scripts
pnpm run typecheck
pnpm run build
pnpm test
```

再生成した `dist/index.js` は、TypeScript のソースと一緒にコミットします。
CI はアクションを再ビルドし、生成物の差分を検査してから、テストとローカルアクションの実行を確認します。
Renovate も、アクションの依存関係を更新したときにこのファイルを再生成します。
