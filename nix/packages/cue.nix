{
  cue,
  fetchFromGitHub,
  lib,
}:

let
  version = "0.18.0";
in
# CUE だけを先に更新し、Nixpkgs が追いついたら上流のパッケージに戻す。
if lib.versionAtLeast cue.version version then
  cue
else
  cue.overrideAttrs (finalAttrs: {
    inherit version;

    src = fetchFromGitHub {
      owner = "cue-lang";
      repo = "cue";
      tag = "v${finalAttrs.version}";
      hash = "sha256-PRnJ3xNrS7Pn1RmqgHFcQK1CVwrlAbdNCaUik5Vc53c=";
    };

    vendorHash = "sha256-r64zVsr0dokz5O48KJFubL3MA5xWSeMUH6FpNrPRrUI=";
  })
