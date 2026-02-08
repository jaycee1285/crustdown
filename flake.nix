{
  description = "Crustdown - Terminal Markdown Browser";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs { inherit system; };
        lib = pkgs.lib;
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "crustdown";
          version = "0.1.0";
          src = self;

          # If this ever mismatches, set to lib.fakeHash, build once, paste the "got:" value.
          vendorHash = "sha256-eSk15bvRO0DO0RG3/Z0VV+cGFs2ynTtfyjFnyLD/1lw=";

          subPackages = [ "." ];
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools go-tools git ];
        };
      }
    );
}
