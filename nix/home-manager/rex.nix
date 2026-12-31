{ config, darwinConfig, lib, pkgs, self, ... }:
let
  localPackages = self.packages.${pkgs.stdenv.hostPlatform.system};
  inherit (localPackages) rexiew;
  rex = "${darwinConfig.homebrew.prefix}/bin/rex";
  rex-agent = pkgs.buildGoModule {
    pname = "rex-agent";
    version = "0.1.0";
    src = lib.fileset.toSource {
      root = ../../agents/mcp;
      fileset = lib.fileset.unions [
        ../../agents/mcp/go.mod
        ../../agents/mcp/go.sum
        ../../agents/mcp/cmd/rex-agent
      ];
    };
    subPackages = [ "cmd/rex-agent" ];
    vendorHash = "sha256-YNpOGdH5TCcaOBQB9GQYATsr8qoRK9m1gse59bxvvQw=";
    nativeCheckInputs = [ pkgs.git localPackages.git-wt ];
    meta.mainProgram = "rex-agent";
  };
  worktrees = pkgs.writeShellScript "rex-worktrees" ''
    export PATH=${lib.makeBinPath [ pkgs.git localPackages.git-wt ]}:/usr/bin:/bin
    export REX_EXECUTABLE=${lib.escapeShellArg rex}
    exec ${lib.getExe rex-agent} worktrees \
      ${lib.escapeShellArg "${config.xdg.stateHome}/rex/worktrees"} "$@"
  '';
in
{
  home.packages = [ rexiew rex-agent ];

  launchd.agents.rex-worktrees = {
    enable = true;
    config = {
      ProgramArguments = [ "${worktrees}" "cleanup" ];
      StartInterval = 60;
    };
  };

  xdg.configFile = {
    "rex/init.lua".source = ../../rex/init.lua;
    "rex/rexiew.lua".source = "${rexiew}/share/rexiew/rexiew.lua";
    "rex/setup.lua".source = ../../rex/setup.lua;
    "rex/sidebar.lua".source = ../../rex/sidebar.lua;
    "rex/sessions.lua".source = ../../rex/sessions.lua;
    "rex/projects.lua".source = ../../rex/projects.lua;
    "rex/keybindings.lua".source = ../../rex/keybindings.lua;

    # Rex サーバーの PATH に依存しないよう、Nix で各コマンドの実行パスを指定する。
    "rex/commands.lua".text = ''
      return {
        rex = "${rex}",
        ghq = "${lib.getExe pkgs.ghq}",
        roots = "${lib.getExe localPackages.roots}",
        worktrees = "${worktrees}",
      }
    '';
  };
}
