# nixpkgs has no Neon CLI package, and the npm package needs Node. The upstream release is a single
# self-contained binary. It carries its JavaScript as a payload, so patching or stripping it would break it.
# `neonctl` is the old wrapper package that depends on `neon`, so the binary is installed as `neon` only.
{
    pkgs,
    system,
}: let
    release = "9.23.0";
    asset =
        {
            x86_64-linux = {
                name = "linux-x64";
                hash = "sha256-wlTAOAkjs/swm0CGjr5dPxnEhSXXF7nD+4GWRhln2kg=";
            };
            # Upstream has no arm64 macOS build, so this one runs under Rosetta.
            aarch64-darwin = {
                name = "macos-x64";
                hash = "sha256-fWgYtOGLaqEval/F4A9Ah7erAX7o7a7B6Oq9fltG54M=";
            };
        }.${
            system
        };
in
    pkgs.stdenv.mkDerivation {
        pname = "neon";
        version = release;
        src = pkgs.fetchurl {
            url = "https://github.com/neondatabase/neon-pkgs/releases/download/neon%40${release}/neon-${asset.name}";
            inherit (asset) hash;
        };
        dontUnpack = true;
        dontStrip = true;
        dontPatchELF = true;
        installPhase = "install -Dm755 $src $out/bin/neon";
    }
