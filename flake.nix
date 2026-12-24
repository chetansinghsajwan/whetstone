{
    description = "whetstone: tests for agent skills and agents";

    inputs = {
        nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

        # semgrep-core fails to build on the current unstable (a patchelf assertion), so semgrep comes
        # from the same older revision as the dotfiles. Drop it when unstable builds semgrep again.
        nixpkgs-semgrep.url = "github:nixos/nixpkgs/d5cc6833999746cffdfe0598f7bc801a57b887a9";
    };

    outputs = {
        nixpkgs,
        nixpkgs-semgrep,
        ...
    }: let
        # The systems the pinned pkl release binary exists for.
        systems = ["x86_64-linux" "aarch64-darwin"];
        forEachSystem = nixpkgs.lib.genAttrs systems;
    in {
        # The CLI, for repos that run their tests with it (`inputs.whetstone.packages.<system>.default`).
        packages = forEachSystem (
            system: {
                default = nixpkgs.legacyPackages.${system}.buildGoModule {
                    pname = "whetstone";
                    version = "0.1.0";
                    src = ./cli;
                    vendorHash = "sha256-sDh1v2UjReFgOE4fsC4znrt4bLiBs9v6JK92wuRFC48=";
                    subPackages = ["cmd/whetstone"];
                };
            }
        );

        # `nix develop` gives every tool that `task` and the git hooks call.
        devShells = forEachSystem (
            system: let
                pkgs = nixpkgs.legacyPackages.${system};
            in {
                default = pkgs.mkShell {
                    packages = with pkgs; [
                        # Task runner, git hooks (hk with its pkl config reader) and commit linting.
                        go-task
                        hk
                        (import ./nix/pkl.nix {inherit pkgs system;})
                        cocogitto

                        # Go: the compiler, and the formatter and linter (golangci-lint runs gofumpt too).
                        go
                        golangci-lint

                        # The API: Go code from the OpenAPI file, and the database migrations.
                        oapi-codegen
                        goose

                        # The local Postgres that holds the results (task start-database), and the Neon CLI (neon) for the cloud one.
                        postgresql
                        (import ./nix/neon.nix {inherit pkgs system;})

                        # The Google Cloud CLI (gcloud), to host the server.
                        google-cloud-sdk

                        # The frontend: Bun installs and runs it, Biome formats and lints the TypeScript and JSON.
                        bun
                        biome

                        # Formatters and linters for the other languages.
                        alejandra
                        statix
                        deadnix
                        taplo
                        dprint
                        rumdl
                        yamlfmt
                        actionlint
                        zizmor
                        typos

                        # Vulnerability scanners.
                        osv-scanner
                        gitleaks
                        nixpkgs-semgrep.legacyPackages.${system}.semgrep
                    ];
                };
            }
        );
    };
}
