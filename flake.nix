{
  description = "";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/a72d333baf3f2a2165b118a0dda3d96b8fd82ce7"; # master
    home-manager = {
      url = "github:nix-community/home-manager/6249d08823f93dc35cb6fdfaeab58acce9de216a"; # master
      inputs.nixpkgs.follows = "nixpkgs";
    };
    nix-darwin = {
      url = "github:nix-darwin/nix-darwin/6243c96409db44b509eb82bd0fefb04944c30bea"; # master
      inputs.nixpkgs.follows = "nixpkgs";
    };
    nixvim = {
      url = "github:nix-community/nixvim";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    nix-homebrew = {
      url = "github:zhaofengli/nix-homebrew/b279e781fbfede43b2b20e7278cf3c5312ca3301"; # main
      inputs.brew-src.follows = "brew-src";
    };
    brew-src = {
      url = "github:Homebrew/brew/7.0.21";
      flake = false;
    };
    homebrew-core = {
      url = "github:Homebrew/homebrew-core";
      flake = false;
    };
    homebrew-cask = {
      url = "github:Homebrew/homebrew-cask";
      flake = false;
    };
  };

  outputs =
    {
      home-manager,
      nix-darwin,
      nix-homebrew,
      nixpkgs,
      self,
      ...
    }@inputs:
    let
      system = "aarch64-darwin";
      pkgs = import nixpkgs {
        inherit system;
        config.allowUnfreePredicate = package:
          builtins.elem (nixpkgs.lib.getName package) [
            "claude-code"
            "claude-desktop"
            "codex-desktop"
          ];
      };

      systems = [
        "aarch64-darwin"
        "aarch64-linux"
      ];

      forAllSystems = nixpkgs.lib.genAttrs systems;

      localPackages = import ./nix/packages {
        inherit pkgs;
        inherit (pkgs) callPackage;
      };

      getLintTools =
        pkgs:
        let
          lintPackages = import ./nix/packages {
            inherit pkgs;
            inherit (pkgs) callPackage;
          };
        in
        [
          lintPackages.arbitre
          pkgs.shellcheck
          lintPackages.textlint
          pkgs.yamllint
        ];

      getTestTools = pkgs: [
        pkgs.cue
        pkgs.go-task
        (pkgs.python3.withPackages (pythonPackages: [
          pythonPackages.jsonschema
          pythonPackages.pyyaml
        ]))
        pkgs.renovate
      ];

      getDarwinConfig =
        username: useremail:
        nix-darwin.lib.darwinSystem {
          inherit system;
          specialArgs = {
            inherit
              inputs
              username
              useremail
              ;
            nix-homebrew = inputs.nix-homebrew;
            self = inputs.self;
          };
          modules = [
            ./nix/nix-darwin/configuration.nix
            home-manager.darwinModules.home-manager
            nix-homebrew.darwinModules.nix-homebrew
          ];
        };
    in
    {
      darwinConfigurations.ci = getDarwinConfig "ci" "mami0tsu.jp+ci@gmail.com";
      darwinConfigurations.mami0tsu = getDarwinConfig "mami0tsu" "mami0tsu.jp@gmail.com";
      packages.${system} = localPackages;
      packages.aarch64-linux =
        let
          pkgs = import nixpkgs { system = "aarch64-linux"; };
          packages = import ./nix/packages { inherit pkgs; inherit (pkgs) callPackage; };
        in
        { inherit (packages) arbitre gh-actions-lock nodejs; };
      packages.x86_64-linux =
        let
          pkgs = import nixpkgs { system = "x86_64-linux"; };
          packages = import ./nix/packages { inherit pkgs; inherit (pkgs) callPackage; };
        in
        { inherit (packages) arbitre difit gh-actions-lock knap nodejs textlint; };
      devShells = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
        in
        {
          agent-plugins = pkgs.mkShellNoCC {
            UV_PYTHON = pkgs.lib.getExe pkgs.python3;
            packages = [
              pkgs.git
              pkgs.go-task
              pkgs.python3
              pkgs.uv
            ];
          };
          lint = pkgs.mkShellNoCC {
            packages = getLintTools pkgs;
          };
          test = pkgs.mkShellNoCC {
            packages = getTestTools pkgs;
          };
        }
      );
      checks.${system} =
        pkgs.lib.mapAttrs (
          name: package:
          pkgs.runCommand "${name}-smoke-test"
            {
              nativeBuildInputs = [ package ];
            }
            ''
              ${pkgs.lib.getExe package} --version
              touch "$out"
            ''
        ) (pkgs.lib.filterAttrs (_: package: package.meta ? mainProgram) localPackages)
        // {
          # CUE のバージョンはサブコマンドで確かめるため、Nixpkgs の検査を使う。
          cue = localPackages.cue.tests.version;
          git-open-src-syntax = pkgs.runCommand "git-open-src-syntax" { nativeBuildInputs = [ pkgs.zsh ]; } ''
            zsh -n ${localPackages.git-open-src}/git-open
            touch "$out"
          '';
          zsh-defer-src-syntax =
            pkgs.runCommand "zsh-defer-src-syntax" { nativeBuildInputs = [ pkgs.zsh ]; }
              ''
                zsh -n ${localPackages.zsh-defer-src}/zsh-defer.plugin.zsh
                touch "$out"
              '';
        };
    };
}
