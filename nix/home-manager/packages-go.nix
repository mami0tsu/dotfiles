{ pkgs, self, ... }:

let
  localPackages = self.packages.${pkgs.stdenv.hostPlatform.system};
in
{
  home.packages = [
    pkgs.gotools
    localPackages.roots
    localPackages.git-wt
  ];
}
