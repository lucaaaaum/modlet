{
  description = "modlet, the small moderation agent";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
        ollama = pkgs.ollama;
        ollama-cuda = (pkgs.ollama.override { acceleration = "cuda"; });
        ollama-rocm = (pkgs.ollama.override { acceleration = "rocm"; });
        golang-migrate = pkgs.buildGoModule rec {
          pname = "golang-migrate";
          version = "4.19.1";
          src = pkgs.fetchFromGitHub {
            owner = "golang-migrate";
            repo = "migrate";
            rev = "v${version}";
            sha256 = "sha256-Z8ufA2z5XeJ80Jfd6NSls/SurR8rMTO4zq88fQYGGpA=";
          };
          subPackages = [ "cmd/migrate" ];
          tags = [
            "postgres"
            "sqlite3"
          ];
          vendorHash = "sha256-gGwdRyq8uzDwuq6JyxhEp/7M68GN4HG/vQ+ynhxbU1w=";
        };
        shellPackages = with pkgs; [
          go_1_27
          gopls
          gotools
          go-tools
          golang-migrate
          ent-go
          postgresql
        ];
        # Local settings (MODLET_DATABASE_URL, etc.) live in a gitignored .env at the repo
        # root and are loaded into the shell here, so `nix develop` alone is
        # enough to run modlet without hardcoding anything.
        shellHook = ''
          if [ -f .env ]; then
            set -a
            source .env
            set +a
          fi
        '';
      in
      {
        packages = rec {
          modlet = pkgs.callPackage ./nix/packages/modlet/default.nix { src = self; };
          default = modlet;
        };
        devShells = {
          default = pkgs.mkShell {
            buildInputs = shellPackages ++ [ ollama ];
            inherit shellHook;
          };
          cuda = pkgs.mkShell {
            buildInputs = shellPackages ++ [ ollama-cuda ];
            inherit shellHook;
          };
          rocm = pkgs.mkShell {
            buildInputs = shellPackages ++ [ ollama-rocm ];
            inherit shellHook;
          };
          # Only what `go test` needs, so CI doesn't build or fetch the rest.
          ci = pkgs.mkShell {
            buildInputs = with pkgs; [
              go_1_27
              postgresql
            ];
          };
        };
      }
    )
    // {
      nixosModules = rec {
        modlet = import ./nix/modules/modlet.nix self;
        default = modlet;
      };
    };
}
