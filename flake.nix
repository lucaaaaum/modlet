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
        go-migrate-sqlite = pkgs.buildGoModule rec {
          pname = "golang-migrate";
          version = "4.19.1";
          src = pkgs.fetchFromGitHub {
            owner = "golang-migrate";
            repo = "migrate";
            rev = "v${version}";
            sha256 = "sha256-Z8ufA2z5XeJ80Jfd6NSls/SurR8rMTO4zq88fQYGGpA=";
          };
          subPackages = [ "cmd/migrate" ];
          tags = [ "sqlite3" ];
          vendorHash = "sha256-gGwdRyq8uzDwuq6JyxhEp/7M68GN4HG/vQ+ynhxbU1w=";
        };
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "rosetta";
          version = "0.0.0-alfa";
          src = ./.;
          vendorHash = null;
          nativeBuildInput = with pkgs; [
            go
            gopls
            gotools
            go-tools
          ];
        };
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            gotools
            go-tools
            go-swag
            go-migrate-sqlite
            ent-go
          ];
        };
      }
    );
}
