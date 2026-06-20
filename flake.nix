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
          ];
        };
      }
    );
}
