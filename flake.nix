{
  description = "WorshipTools scraper";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }: let
    system = "x86_64-linux";
    pkgs = nixpkgs.legacyPackages.${system};
    python = pkgs.python3.withPackages (ps: [
      ps.playwright
      ps.pycryptodome
    ]);
  in {
    devShells.${system}.default = pkgs.mkShell {
      buildInputs = [
        python
        pkgs.playwright-driver.browsers
      ];
      shellHook = ''
        export PLAYWRIGHT_BROWSERS_PATH=${pkgs.playwright-driver.browsers}
        export PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS=true
      '';
    };
  };
}
