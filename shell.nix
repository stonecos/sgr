{ pkgs ? import <nixpkgs> { }, enableLint ? false }:
pkgs.mkShell {
  buildInputs = [ pkgs.go ]
    ++ (if enableLint then [ pkgs.golangci-lint ] else [ ]);

  shellHook = ''
    go version
  '';
}
