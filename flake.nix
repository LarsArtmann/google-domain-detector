{
  description = "google-domain-detector — which domains run Google Workspace or Google Cloud, from public DNS alone";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };

    go-nix-helpers = {
      url = "github:LarsArtmann/go-nix-helpers";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      flake-parts,
      ...
    }:
    let
      lib = inputs.nixpkgs.lib;
      packageSrc = lib.fileset.toSource {
        root = ./.;
        fileset = lib.fileset.gitTracked ./.;
      };
    in
    flake-parts.lib.mkFlake { inherit inputs; } {
      imports = [ inputs.go-nix-helpers.flakeModules.go-standard ];

      perSystem =
        { config, pkgs, ... }:
        {
          # Generated files are the RAW templ-generator output: the
          # templ-freshness check diffs generate output against what is
          # committed, so the Go formatters must never touch *_templ.go.
          # views.templ itself stays in templ fmt's hands.
          treefmt.programs.gofumpt.excludes = [ "**/*_templ.go" ];
          treefmt.programs.goimports.excludes = [ "**/*_templ.go" ];

          # `nix run .#ui` serves the web UI to the LAN: `serve` binds all
          # interfaces on :8118 by default (the host trusts its LAN NIC
          # wholesale, so no firewall rule is needed; :8080 was avoided
          # because this host already runs signoz there). Args after `--`
          # reach `serve` unchanged, e.g.
          #   nix run .#ui -- --auth lars:s3cret --census-store scans.db
          apps.ui = {
            type = "app";
            program = lib.getExe (
              pkgs.writeShellApplication {
                name = "google-domain-detector-ui";
                text = ''
                  exec ${lib.getExe config.packages.default} serve "$@"
                '';
              }
            );
            meta.description = "Serve the web UI on all interfaces, port 8118 (LAN-reachable; args after -- reach serve)";
          };
        };

      go-standard = {
        pname = "google-domain-detector";
        description = "Detect Google Workspace and Google Cloud usage for a list of domains, from public DNS alone";
        goPkgAttr = "go_1_27";
        systems = [
          "x86_64-linux"
          "aarch64-linux"
        ];
        src = packageSrc;
        subPackages = [ "cmd/google-domain-detector" ];
        vendorHash = "sha256-ui4Gl1i0D+zujLT7ESDcWeJJSSnGP/mhDpP3/Ho1caU=";
        enableTempl = true;
        # Committed *_templ.go (default policy) + regenerate-and-diff gate.
        # Generated with the go.mod-pinned CLI (a-h/templ v0.3.1118), pinned
        # HERE too: the flake's locked nixpkgs carries templ v0.3.1020, whose
        # generator output differs from the committed files — the pin makes
        # the freshness oracle byte-reproducible. Bump go.mod's templ pin,
        # this override, and re-run `scripts/web-assets.sh` TOGETHER, or the
        # check fails until regeneration is committed.
        enableTemplFreshnessCheck = true;
        templCliPackage =
          pkgs:
          pkgs.templ.overrideAttrs (_: {
            version = "0.3.1118";
            src = pkgs.fetchFromGitHub {
              owner = "a-h";
              repo = "templ";
              rev = "ef1c37563fe7795843f17f79cb1cf82820edfa1b";
              hash = "sha256-4ARBfwLD37FSCC3pgYWomsXRThl8NkHLte8awD0/Ddo=";
            };
            vendorHash = "sha256-SI3Y7eqw+sLvBmRi7r4Oc30ovIKvFRGxdXF8fyKog9g=";
          });
      };
    };
}
