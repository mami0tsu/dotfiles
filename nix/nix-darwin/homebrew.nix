{
  inputs,
  nix-homebrew,
  username,
  ...
}:
let
  flakeLock = builtins.fromJSON (builtins.readFile "${inputs.self}/flake.lock");
  brewVersion = flakeLock.nodes.brew-src.original.ref;
in
{
  nix-homebrew = {
    enable = true;
    user = username;
    package = inputs.brew-src // {
      name = "brew-${brewVersion}";
      version = brewVersion;
    };

    autoMigrate = true;
    enableRosetta = false;

    # core を指定すると nix-homebrew が Formula と Cask の両方で API を無効にする。
    taps = {
      "homebrew/homebrew-core" = inputs.homebrew-core;
      "homebrew/homebrew-cask" = inputs.homebrew-cask;
    };
  };

  homebrew = {
    enable = true;
    user = username;

    global.autoUpdate = false;
    onActivation = {
      autoUpdate = false;
      upgrade = true;
      # cleanup = "uninstall"; # Homebrew からの移行完了後に設定
    };

    brews = [ ];
    casks = [
      "discord"
      "google-chrome"
      "orbstack"
      "rex-app"
      "slack"
      "visual-studio-code"
    ];
  };
}
