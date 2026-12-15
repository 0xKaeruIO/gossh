{
  description = "Python + Go dev environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";
  };

  outputs = { self, nixpkgs }:
    let
      system = "x86_64-linux";
      pkgs = nixpkgs.legacyPackages.${system};
    in
    {
      devShells.${system}.default = pkgs.mkShell {
        packages = with pkgs; [
          # Go 工具链
          go
          cmake
        ];

        # 每次进入环境时自动执行的提示脚本
        shellHook = ''
        go version
        '';
      };
    };
}
