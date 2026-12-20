{
  description = "ele-a-be app template — Go + Svelte + Nix OCI";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      version = "0.1.0";
    in
    {
      packages = forAll (
        pkgs:
        let
          frontend = pkgs.buildNpmPackage {
            pname = "app-template-web";
            inherit version;
            src = ./web;
            npmDepsHash = "sha256-QogRALGOqvp602IlPSqn/mDT/qi0HJxn9UjLC31Mm64=";
            nativeBuildInputs = [ pkgs.nodejs ];
            installPhase = ''
              runHook preInstall
              mkdir -p $out
              cp -r dist $out/dist
              runHook postInstall
            '';
          };
          app = pkgs.buildGoModule {
            pname = "app-template";
            inherit version;
            src = ./.;
            vendorHash = null;
            ldflags = [
              "-s"
              "-w"
              "-X main.version=${version}"
            ];
            preBuild = ''
              rm -rf web/dist
              cp -r ${frontend}/dist web/dist
            '';
            meta.mainProgram = "app-template";
          };
          container = pkgs.dockerTools.buildImage {
            name = "app-template";
            tag = "local";
            copyToRoot = pkgs.buildEnv {
              name = "app-image-root";
              paths = [
                app
                pkgs.cacert
              ];
              pathsToLink = [
                "/bin"
                "/etc/ssl"
              ];
            };
            config = {
              Cmd = [ "${app}/bin/app-template" ];
              Env = [ "PORT=8080" ];
              ExposedPorts = {
                "8080/tcp" = { };
              };
              WorkingDir = "/";
            };
          };
        in
        {
          default = app;
          inherit app frontend container;
        }
      );

      checks = forAll (pkgs: {
        default = self.packages.${pkgs.stdenv.hostPlatform.system}.app;
      });

      devShells = forAll (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.gopls
            pkgs.nodejs
          ];
        };
      });
    };
}
