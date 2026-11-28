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
        # Generated with the go.mod-pinned CLI (a-h/templ v0.3.1118), which
        # matches nixpkgs' templ — the freshness oracle reproduces it byte
        # for byte. Bump go.mod's templ pin and re-run `templ generate`
        # together, or this check fails until regeneration is committed.
        enableTemplFreshnessCheck = true;
      };
    };
}
