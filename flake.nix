{
  description = "Boatfactory: fix coding tasks in disposable Boat sandboxes";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/0a961f2ba865a8881a7689536f72d7a37a9b0c9b";

  outputs = { self, nixpkgs }:
    let
      release = builtins.fromJSON (builtins.readFile ./packaging/nix-release.json);
      forAll = nixpkgs.lib.genAttrs (builtins.attrNames release.assets);
    in {
      packages = forAll (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          asset = release.assets.${system};
          boatfactory = pkgs.stdenvNoCC.mkDerivation {
            pname = "boatfactory";
            version = release.version;
            src = pkgs.fetchurl {
              name = "boatfactory-${release.version}-${system}";
              url = pkgs.lib.concatStrings [ "https://github.com/zozo123/boat-factory/releases/download/v" release.version "/" asset.file ];
              sha256 = asset.sha256;
            };
            dontUnpack = true;
            dontConfigure = true;
            dontBuild = true;
            dontFixup = true;
            nativeBuildInputs = pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [ pkgs.patchelf ];
            installPhase = ''
              install -Dm755 $src $out/bin/boatfactory
              ${pkgs.lib.optionalString pkgs.stdenv.hostPlatform.isLinux (pkgs.lib.concatStrings [ "patchelf --set-interpreter " pkgs.stdenv.cc.bintools.dynamicLinker " --set-rpath " pkgs.glibc "/lib " "$out/bin/boatfactory" ])}
            '';
            meta = {
              description = "Fix coding tasks in disposable Boat sandboxes";
              homepage = "https://github.com/zozo123/boat-factory";
              mainProgram = "boatfactory";
              license = pkgs.lib.licenses.mit;
              platforms = builtins.attrNames release.assets;
            };
          };
        in { default = boatfactory; inherit boatfactory; });
    };
}
