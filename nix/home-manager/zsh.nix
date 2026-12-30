{
  config,
  pkgs,
  self,
  ...
}:
let
  inherit (self.packages.${pkgs.stdenv.hostPlatform.system}) nodejs;
in
{
  # Home Manager が compinit より前に fpath に追加する site-functions に配置する。
  home.packages = [ pkgs.zsh-completions ];

  programs.zsh = {
    enable = true;
    dotDir = "${config.xdg.configHome}/zsh";

    autosuggestion.enable = true;
    syntaxHighlighting.enable = true;

    initContent = ''
      # システム設定
      unsetopt correct
      setopt hist_reduce_blanks
      zstyle ':completion:*:default' menu select=1

      # fnm の system が Homebrew より先に Nix の Node.js を見つけるようにする。
      path=(${nodejs}/bin "$path[@]")
      eval "$(fnm env --shell zsh --version-file-strategy local --resolve-engines=true)"

      function _use_project_node() {
        local dir="$PWD" engine=""
        # 一番近い指定を使い、Git worktree の外にはさかのぼらない。
        while true; do
          [[ -s "$dir/.node-version" || -s "$dir/.nvmrc" ]] && break
          if [[ -f "$dir/package.json" ]] &&
             engine=$(${pkgs.gojq}/bin/gojq -er '.engines.node | strings | select(length > 0)' "$dir/package.json" 2>/dev/null); then
            break
          fi
          if [[ -e "$dir/.git" || "$dir" == / ]]; then
            fnm use --log-level quiet system
            return
          fi
          dir="''${dir:h}"
        done

        # fnm の選択はシェルごとのリンクに反映される。
        (builtin cd -q -- "$dir" && fnm use --log-level quiet </dev/null) && return
        fnm use --log-level quiet system
        # npm 付属の semver で Nix 版が engines.node を満たす場合は警告しない。
        if [[ -z "$engine" ]] || ! ${nodejs}/bin/node \
          ${nodejs}/lib/node_modules/npm/node_modules/semver/bin/semver.js \
          -r "$engine" ${nodejs.version} >/dev/null; then
          print -u2 -- "fnm: $dir の指定を解決できないため、Nix の Node.js ${nodejs.version} を使います。"
        fi
      }

      autoload -Uz add-zsh-hook
      add-zsh-hook chpwd _use_project_node
      _use_project_node

      eval "$(git-wt --init zsh)"

      # GitHub CLI の認証
      function _github_token() {
        setopt localoptions noxtrace
        local token

        if ! token="$(GH_TOKEN= GITHUB_TOKEN= command gh auth token --hostname github.com 2>/dev/null)" || [[ -z "$token" ]]; then
          print -u2 -- "GitHub CLI の認証を準備できません。保存済みの github.com 認証を読み出せませんでした。"
          print -u2 -- "通常のターミナルで GH_TOKEN= GITHUB_TOKEN= gh auth status --hostname github.com を確認し、必要なら GH_TOKEN= GITHUB_TOKEN= gh auth login --hostname github.com --web を実行してください。"
          return 1
        fi

        print -r -- "$token"
      }

      function _run_with_github_token() {
        setopt localoptions noxtrace
        local command_name="$1"
        local token
        shift

        if ! token="$(_github_token)"; then
          return 1
        fi

        GH_TOKEN="$token" GITHUB_TOKEN= command "$command_name" "$@"
      }

      function codex() {
        _run_with_github_token codex "$@"
      }

      function claude() {
        local argument

        for argument in "$@"; do
          case "$argument" in
            --settings | --settings=*)
              print -u2 -- "claude: --settings is managed by Home Manager"
              return 2
              ;;
          esac
        done

        _run_with_github_token claude --settings "${config.home.homeDirectory}/.claude/permissions.json" "$@"
      }

      # ghq wrapper
      function ghq() {
        if (( $# > 0 )); then
          command ghq "$@"
          return
        fi

        local ghq_root selected
        ghq_root="$(command ghq root)"

        selected="$(
          command ghq list --full-path |
            roots --root-file .git/config --root-file main.tf --depth 5 |
            while IFS= read -r path; do
              print -r -- "''${path#''${ghq_root}/}"$'\t'"''${path}"
            done |
            fzf --height 40% --reverse --delimiter=$'\t' --with-nth=1 |
            cut -f2
        )"

        [[ -n "$selected" ]] && cd -- "$selected"
      }

      # Rex サーバーと同じバージョンの CLI を使うため、REX_BIN_DIR を PATH の先頭に置く。
      if [[ -n "$REX_BIN_DIR" ]]; then
        export PATH="$REX_BIN_DIR:$PATH"
      fi
    '';

    history = {
      path = "${config.xdg.stateHome}/zsh_history";
      size = 1000000;
      save = 1000000;
      share = true;
      ignoreAllDups = true;
      saveNoDups = true;
    };

    sessionVariables = {
      LANG = "ja_JP.UTF-8";
      EDITOR = "nvim";
      GOPATH = "${config.xdg.dataHome}/go";
      TENV_AUTO_INSTALL = "true";
      FZF_DEFAULT_OPTS = "--bind 'ctrl-k:up,ctrl-j:down,ctrl-n:down,ctrl-p:up'";
    };

    shellAliases = {
      cat = "bat";
      ls = "eza -l -h --git --group-directories-first --time-style=long-iso";
      tf = "tofu";
      v = "nvim";
      vim = "nvim";
      cdr = "cd $(git rev-parse --show-toplevel)";
    };
  };
}
