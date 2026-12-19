{
  fetchurl,
  lib,
  mkGithubReleaseArchive,
  stdenv,
}:

mkGithubReleaseArchive rec {
  pname = "arbitre";
  # renovate: datasource=github-releases depName=jdx/arbitre extractVersion=^v(?<version>.+)$
  version = "3.1.0";

  suffixes = {
    aarch64-darwin = "darwin_arm64";
    aarch64-linux = "linux_arm64";
    x86_64-linux = "linux_amd64";
  };
  hashes = {
    aarch64-darwin = "sha256-kwRZ2Y4wBsXR2zdYlxl18IDS5JYAQVpIyFbZXwI/UuQ=";
    aarch64-linux = "sha256-4K2qSRxAWR5iIMJ8MFEkvPnd6NDI39kmSWWpLnuJMVY=";
    x86_64-linux = "sha256-FY/GI2baNM80YeK2BspkAmxiu8HIWy5Ll9MaZO2aE+k=";
  };
  system = stdenv.hostPlatform.system;
  assetName = "arbitre_${version}_${suffixes.${system}}.tar.gz";

  src = fetchurl {
    url = "https://github.com/jdx/arbitre/releases/download/v${version}/${assetName}";
    hash = hashes.${system};
  };

  binaryPath = "arbitre";

  passthru.release = {
    owner = "jdx";
    repo = "arbitre";
    tag = "v${version}";
    asset = assetName;
  };

  meta = {
    description = "Static checker and local runner for GitHub Actions workflows";
    homepage = "https://arbitre.jdx.dev";
    license = lib.licenses.mit;
    platforms = builtins.attrNames suffixes;
    mainProgram = "arbitre";
  };
}
