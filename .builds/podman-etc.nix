{ pkgs ? import <nixpkgs> {} }:

let
    podmanSetupScript = let
        registriesConf = pkgs.writeText "registries.conf" ''
            [registries.search]
            registries = ['docker.io']
            [registries.block]
            registries = []
        '';
    in pkgs.writeScript "podman-setup" ''
        #!${pkgs.runtimeShell}

        echo ${pkgs.runtimeShell}
        ${pkgs.coreutils}/bin/mkdir -p $out/
        ${pkgs.coreutils}/bin/cp ${pkgs.skopeo.src}/default-policy.json $out/policy.json
        ${pkgs.coreutils}/bin/cp ${registriesConf} $out/registries.conf
    '';

in derivation {
    name = "podman-setup";
    system = pkgs.system;
    builder = podmanSetupScript;
}
