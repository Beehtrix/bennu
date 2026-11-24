{
  description = "qudy, the Go source generator behind bennu's go:generate lines";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      # A tag of github.com/bilus/qudy. The go:generate lines run this binary.
      version = "0.0.6";
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      mkPackage = system:
        let pkgs = import nixpkgs { inherit system; };
        in pkgs.buildGoModule {
          pname = "qudy";
          inherit version;
          src = pkgs.fetchFromGitHub {
            owner = "bilus";
            repo = "qudy";
            rev = "v${version}";
            hash = "sha256-B/SnkCvAg5yc1X7Co5MD8EWGkkTJ2EcXJKbCYu24KGw=";
          };
          vendorHash = "sha256-oblsGaWnI6Z4Y3CfvVvlNpWxXLVbMzLmp9URPJazPoA=";
          subPackages = [ "cmd/qudy" ];
        };
    in {
      packages = nixpkgs.lib.genAttrs systems (system: rec {
        qudy = mkPackage system;
        default = qudy;
      });
    };
}
