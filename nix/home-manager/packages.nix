{
  pkgs,
  self,
  ...
}:
let
  localPackages = self.packages.${pkgs.stdenv.hostPlatform.system};
in
{
  home.packages = with pkgs; [
    bat # v0.27.0
    coreutils # v9.12
    curl # v8.23.0
    delta # v0.25.0
    d2 # v0.11.0
    eza # v0.23.5
    findutils # v4.11.0
    gnugrep # v3.12
    gnused # v4.10
    gojq # v0.12.21
    # jq
    sops # v3.13.3
    tree # v2.3.2
    ripgrep # v16.0.0

    awscli2 # v2.36.31
    localPackages.apm
    localPackages.ax
    localPackages.claude-code
    localPackages.claude-desktop
    localPackages.codex
    localPackages.codex-desktop
    localPackages.cue
    localPackages.difit
    localPackages.knap
    localPackages.mddog
    docker_29 # v29.10.1
    fzf # v0.76.0
    ghq # v1.12.0
    git-secrets # v1.3.0
    go-task # v3.53.1
    tree-sitter # v0.27.1

    deno # v2.9.8
    fnm # v1.39.0
    go
    localPackages.nodejs
    rustup # v1.29.3
    tenv # v4.16.9
    uv # v0.13.13
  ];
}
