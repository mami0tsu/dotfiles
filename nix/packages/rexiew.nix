{
  fetchurl,
  lib,
  mkGithubReleaseArchive,
}:

mkGithubReleaseArchive rec {
  pname = "rexiew";
  # renovate: datasource=github-releases depName=babarot/rexiew extractVersion=^v(?<version>.+)$
  version = "0.2.0";
  archiveName = "rexiew_darwin_arm64.tar.gz";

  src = fetchurl {
    url = "https://github.com/babarot/rexiew/releases/download/v${version}/${archiveName}";
    hash = "sha256-liPFcmlXvQ/5B7trz4cqCCp9xpH3aYfUZyGItDnNiHQ=";
  };

  binaryPath = "rexiew";
  postInstall = ''
    install -Dm644 rexiew.lua "$out/share/rexiew/rexiew.lua"
    substituteInPlace "$out/share/rexiew/rexiew.lua" --replace-fail '@rexiew@' "$out/bin/rexiew"
  '';

  passthru.release = {
    owner = "babarot";
    repo = "rexiew";
    tag = "v${version}";
    asset = archiveName;
  };

  meta = {
    description = "Review an agent's diff in Rex and send comments back to it";
    homepage = "https://github.com/babarot/rexiew";
    license = lib.licenses.mit;
    platforms = [ "aarch64-darwin" ];
    mainProgram = "rexiew";
  };
}
