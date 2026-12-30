{ pkgs }:

let
  buildPlugin =
    {
      pname,
      owner,
      repo,
      rev,
      hash,
      nvimSkipModules ? [ ],
    }:
    pkgs.vimUtils.buildVimPlugin {
      inherit pname nvimSkipModules;
      version = rev;
      src = pkgs.fetchFromGitHub {
        inherit owner repo rev;
        sha256 = hash;
      };
    };
in
{
  ddc-buffer = buildPlugin {
    pname = "ddc-buffer";
    owner = "matsui54";
    repo = "ddc-buffer";
    # renovate: datasource=git-refs packageName=https://github.com/matsui54/ddc-buffer currentValue=main
    rev = "bc2416de3629693f88e66870ca11090571f265ec";
    hash = "sha256-snNlvHeIGsi7Iz36AWItf7IsVHopvrsEmDTf0MR8mUw=";
  };
  ddc-source-rg = buildPlugin {
    pname = "ddc-source-rg";
    owner = "Shougo";
    repo = "ddc-source-rg";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddc-source-rg currentValue=main
    rev = "de4f4db7fcb981683ef51c1e5816ba7411f4ec65";
    hash = "sha256-X+DG8mpn49DQ1nBW3rRoj/XBNsFvU+EnJ2w255BKTB4=";
  };
  ddc-filter-matcher_length = buildPlugin {
    pname = "ddc-filter-matcher_length";
    owner = "Shougo";
    repo = "ddc-filter-matcher_length";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddc-filter-matcher_length currentValue=main
    rev = "003f7b05becf4e34f704800cdf20a167ac0326b2";
    hash = "sha256-sZARUPCAocmC8pyvWe92gT0fTpcQFU/q7wA6RpNrctk=";
  };
  ddc-filter-sorter_head = buildPlugin {
    pname = "ddc-filter-sorter_head";
    owner = "Shougo";
    repo = "ddc-filter-sorter_head";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddc-filter-sorter_head currentValue=main
    rev = "692cb5e6af0617e1d545697fcff5fb43e4f2b6c5";
    hash = "sha256-4PXXIASxl2HvrRCD9Xj94qZtwzZn/vETCuJc+T0PiSs=";
  };
  ddc-filter-converter_remove_overlap = buildPlugin {
    pname = "ddc-filter-converter_remove_overlap";
    owner = "Shougo";
    repo = "ddc-filter-converter_remove_overlap";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddc-filter-converter_remove_overlap currentValue=main
    rev = "685ab33137e50d2c3e7a0f0beb89fd1b2ae81168";
    hash = "sha256-CcJT/jHCuBTNtpQ3lVtF/K0mb2GS7G6UkC8k04cDqc8=";
  };
  ddc-filter-converter_truncate_abbr = buildPlugin {
    pname = "ddc-filter-converter_truncate_abbr";
    owner = "Shougo";
    repo = "ddc-filter-converter_truncate_abbr";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddc-filter-converter_truncate_abbr currentValue=main
    rev = "0dd6b50a675d2fb9beb18ba4cd35dbd23b3f58dd";
    hash = "sha256-HbnHmRj7OiJJx9vcBEdsHUjh2XtEtHn87Qz3yguuWug=";
  };

  ddu-vim = buildPlugin {
    pname = "ddu-vim";
    owner = "Shougo";
    repo = "ddu.vim";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu.vim currentValue=main
    rev = "11804f1d7ee709ebaf4d6aaa2a7ae06e7da5e592";
    hash = "sha256-AiJuxCrc05JrG43srbvgVzAqkj7UT+5h6A57ZNt4n2o=";
  };
  ddu-commands-vim = buildPlugin {
    pname = "ddu-commands-vim";
    owner = "Shougo";
    repo = "ddu-commands.vim";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-commands.vim currentValue=main
    rev = "17ce3ff47baea6b3a38509221e95cdf90c9c3021";
    hash = "sha256-Pcrhb2iNK4mH1ygB1gE0Ve8IVNAGW+6jrjyY0qLDMWo=";
  };
  ddu-ui-ff = buildPlugin {
    pname = "ddu-ui-ff";
    owner = "Shougo";
    repo = "ddu-ui-ff";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-ui-ff currentValue=main
    rev = "40f4e67a45a9daa35c8df1c8f45a84bba5500124";
    hash = "sha256-z/AN1DYUQ7Axpjq+yOeCiWEFnuWYquvMcZkUYxSa1pk=";
  };
  ddu-ui-filer = buildPlugin {
    pname = "ddu-ui-filer";
    owner = "Shougo";
    repo = "ddu-ui-filer";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-ui-filer currentValue=main
    rev = "0dd1fd06988f98d2e83afb7df88f41ecd6822df0";
    hash = "sha256-JvYwkZ/kjP8PlUojH0/h8HQXDwRJF7fOfNr1EBBc0KA=";
  };
  ddu-source-buffer = buildPlugin {
    pname = "ddu-source-buffer";
    owner = "shun";
    repo = "ddu-source-buffer";
    # renovate: datasource=git-refs packageName=https://github.com/shun/ddu-source-buffer currentValue=main
    rev = "1238c09bccb1d4814f36d83ef864cbb2b2ca9895";
    hash = "1isdzz3d6av3dq4swal8v5msc39qmmw2g83biw09q68larw5vhcw";
  };
  ddu-source-file = buildPlugin {
    pname = "ddu-source-file";
    owner = "Shougo";
    repo = "ddu-source-file";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-source-file currentValue=main
    rev = "dc1f5b73bbb707bb0ab60972814822c8ab97f025";
    hash = "sha256-KjwK7cljPy7gBj+DK2eocGxG6EkQBPLmnL/QlwYWF1Y=";
  };
  ddu-source-file_rec = buildPlugin {
    pname = "ddu-source-file_rec";
    owner = "Shougo";
    repo = "ddu-source-file_rec";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-source-file_rec currentValue=main
    rev = "e4cd38a167bebca453f7244d999267ce66814b1b";
    hash = "sha256-8W6q8irRJsQBA19x/SKs67uDaueNPRb9nso4svQyqTY=";
  };
  ddu-source-line = buildPlugin {
    pname = "ddu-source-line";
    owner = "Shougo";
    repo = "ddu-source-line";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-source-line currentValue=main
    rev = "e13f2bf42f3343bea5e869199e6976fe7f82a9b0";
    hash = "sha256-SYAj9AfqjHVTELe81rxHFVjmdwkIAvw98QNd3EyhNUA=";
  };
  ddu-source-rg = buildPlugin {
    pname = "ddu-source-rg";
    owner = "shun";
    repo = "ddu-source-rg";
    # renovate: datasource=git-refs packageName=https://github.com/shun/ddu-source-rg currentValue=main
    rev = "42b928ed4e921c71cf185db0bb6b3cb6c85d0399";
    hash = "sha256-v7oOAxhTEUzLQ4XwPk3FrjemIu11ryfFB8bqh7+EFC0=";
  };
  ddu-kind-file = buildPlugin {
    pname = "ddu-kind-file";
    owner = "Shougo";
    repo = "ddu-kind-file";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-kind-file currentValue=main
    rev = "0360d94a0fe63e92fcb5ea07d2398eb60686e703";
    hash = "sha256-epuwN8ZmKGu4WWDpPB82g7I5xBza2tG93cQKkl/ERbM=";
  };
  ddu-filter-matcher_files = buildPlugin {
    pname = "ddu-filter-matcher_files";
    owner = "Shougo";
    repo = "ddu-filter-matcher_files";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-filter-matcher_files currentValue=main
    rev = "21a40f6ceb528f486af8e20c7783cd8bf29fe411";
    hash = "sha256-qaJIelWaVRot+1OElEz9tIKdCy4BT1Mpv0qShS9mm70=";
  };
  ddu-filter-matcher_relative = buildPlugin {
    pname = "ddu-filter-matcher_relative";
    owner = "Shougo";
    repo = "ddu-filter-matcher_relative";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-filter-matcher_relative currentValue=main
    rev = "5102718f559d5644a6d08070ca6f7024b687ddf4";
    hash = "sha256-vVnMcpzVwCfH7NcmYYCdsGn1iQSwwdtl1jgp4jS2JOo=";
  };
  ddu-filter-matcher_substring = buildPlugin {
    pname = "ddu-filter-matcher_substring";
    owner = "Shougo";
    repo = "ddu-filter-matcher_substring";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-filter-matcher_substring currentValue=main
    rev = "01eae40a1aedec5093d6b20f48441acc8bc4436c";
    hash = "sha256-GhlaKrspqJHgW/Brsu6GBTsHk7q6qvREzOmysSX1Mjk=";
  };
  ddu-filter-sorter_alpha = buildPlugin {
    pname = "ddu-filter-sorter_alpha";
    owner = "Shougo";
    repo = "ddu-filter-sorter_alpha";
    # renovate: datasource=git-refs packageName=https://github.com/Shougo/ddu-filter-sorter_alpha currentValue=main
    rev = "7bf4e74ac8ee11bfbef30b1b50b1b6c0b248a5c6";
    hash = "sha256-G6MjjRM4F8wtc/NbgddTCjNKqBmQVzAIbT+hjKu1MIw=";
  };
  moody-nvim = buildPlugin {
    pname = "moody-nvim";
    owner = "svampkorg";
    repo = "moody.nvim";
    # renovate: datasource=git-refs packageName=https://github.com/svampkorg/moody.nvim currentValue=main
    rev = "2d82cdaac7d853f1ab9ea6d740a4a3bb3999e08b";
    hash = "sha256-mtpNXa9279wNm5rT0A/F8fUzN3ChUKbPNpzw5hzixMw=";
    nvimSkipModules = [ "moody.statuscolumn" ];
  };
}
