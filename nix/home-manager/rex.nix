{ lib, pkgs, self, ... }:
let
  roots = self.packages.${pkgs.stdenv.hostPlatform.system}.roots;
in
{
  xdg.configFile = {
    "rex/init.lua".source = ../../rex/init.lua;
    "rex/setup.lua".source = ../../rex/setup.lua;
    "rex/sidebar.lua".source = ../../rex/sidebar.lua;
    "rex/sessions.lua".source = ../../rex/sessions.lua;
    "rex/projects.lua".source = ../../rex/projects.lua;
    "rex/keybindings.lua".source = ../../rex/keybindings.lua;

    # Rex サーバーの PATH に依存しないよう、Nix で ghq と roots の実行パスを指定する。
    "rex/commands.lua".text = ''
      return {
        ghq = "${lib.getExe pkgs.ghq}",
        roots = "${lib.getExe roots}",
      }
    '';
  };
}
