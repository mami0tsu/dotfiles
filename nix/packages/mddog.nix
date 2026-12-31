{
  fetchurl,
  lib,
  mkGithubReleaseArchive,
}:

mkGithubReleaseArchive rec {
  pname = "mddog";
  # renovate: datasource=github-releases depName=qu8n/mddog extractVersion=^v(?<version>.+)$
  version = "2.2.0";
  archiveName = "mdd-macos-arm64.tar.gz";

  src = fetchurl {
    url = "https://github.com/qu8n/mddog/releases/download/v${version}/${archiveName}";
    hash = "sha256-s/VraWSJZBJuO8Zxsri3VvfUW0Ku/8rDbsdLzNcDndE=";
  };

  binaryPath = "mdd";

  passthru.release = {
    owner = "qu8n";
    repo = "mddog";
    tag = "v${version}";
    asset = archiveName;
  };

  meta = {
    description = "Terminal Markdown viewer with diagrams, math, and images";
    homepage = "https://mddog.dev/";
    license = lib.licenses.mit;
    platforms = [ "aarch64-darwin" ];
    mainProgram = "mdd";
  };
}
