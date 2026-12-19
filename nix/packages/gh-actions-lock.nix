{
  fetchurl,
  lib,
  mkGithubReleaseBinary,
  stdenv,
}:

mkGithubReleaseBinary rec {
  pname = "gh-actions-lock";
  # renovate: datasource=github-releases depName=github/gh-actions-lock extractVersion=^v(?<version>.+)$
  version = "0.5.1";
  assets = {
    aarch64-darwin = "darwin-arm64";
    aarch64-linux = "linux-arm64";
    x86_64-linux = "linux-amd64";
  };
  hashes = {
    aarch64-darwin = "sha256-Ij+j6EOlYKI5ZKXQ4Df1AK1CtODFe5lfHsmXZjVa4R4=";
    aarch64-linux = "sha256-tR8LqWeElQv5RScsfg0/n7TFPTeLNwcPjrbNvnGxkKg=";
    x86_64-linux = "sha256-lACfKHz8wEb/NxgkgkwgOopEyYHKLaw0QFJ0SJfCnDo=";
  };
  system = stdenv.hostPlatform.system;
  assetName = assets.${system};

  src = fetchurl {
    url = "https://github.com/github/gh-actions-lock/releases/download/v${version}/${assetName}";
    hash = hashes.${system};
  };

  executable = "gh-actions-lock";

  passthru.release = {
    owner = "github";
    repo = "gh-actions-lock";
    tag = "v${version}";
    asset = assetName;
  };

  meta = {
    description = "GitHub CLI extension for generating and verifying workflow dependency lockfiles";
    homepage = "https://github.com/github/gh-actions-lock";
    license = lib.licenses.mit;
    platforms = builtins.attrNames assets;
    mainProgram = "gh-actions-lock";
  };
}
