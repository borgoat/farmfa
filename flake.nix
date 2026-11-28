{
  description = "farMFA development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      forAllSystems = nixpkgs.lib.genAttrs [
        "aarch64-darwin"
        "x86_64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
    in
    {
      devShells = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              age
              flutter
              go_1_26 # matches the toolchain in go.mod
              golangci-lint
              govulncheck
              httpie
              nodejs
              pnpm
              tmux # media/*.tape
              vhs # media/*.tape
              zensical # docs site
              zig
            ];
          };
        }
      );
    };
}
