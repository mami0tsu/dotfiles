{
  fetchurl,
  lib,
  stdenvNoCC,
  unzip,
}:

stdenvNoCC.mkDerivation rec {
  pname = "claude-desktop";
  version = "19.39161.4";

  src = fetchurl {
    url = "https://downloads.claude.ai/releases/darwin/universal/${version}/Claude-bdcc341237f0c18e7a65968e2f60a781969860d6.zip";
    hash = "sha256-jMmZONvR8kejvkujS18mSzPYZWoS5BJqDs+9f7RU3uI=";
  };

  nativeBuildInputs = [ unzip ];

  sourceRoot = ".";
  dontFixup = true;

  installPhase = ''
    runHook preInstall

    mkdir -p "$out/Applications"
    cp -R Claude.app "$out/Applications/"

    runHook postInstall
  '';

  meta = {
    description = "Anthropic's official Claude AI desktop app";
    homepage = "https://claude.com/download";
    license = lib.licenses.unfree;
    platforms = lib.platforms.darwin;
  };
}
