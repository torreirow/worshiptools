{
  description = "WorshipTools planning scripts";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }: let
    system = "x86_64-linux";
    pkgs = nixpkgs.legacyPackages.${system};
    python = pkgs.python3.withPackages (ps: [
      ps.playwright
      ps.pycryptodome
      ps.openpyxl
      ps.certifi
    ]);
  in {
    # `nix run .#wst` starts the TUI directly, bypassing the dev-shell shellHook.
    packages.${system} = rec {
      wst = pkgs.buildGoModule {
        pname = "wst";
        version = "0.1.0";
        src = ./.;
        vendorHash = "sha256-q0IqmXuWcJrcqnxT8BD+5ELBPRFemGChgLHk13NiX0g=";
        subPackages = [ "cmd/wst" ];
        nativeBuildInputs = [ pkgs.makeWrapper ];
        # chromedp needs a chromium at runtime for the browser login.
        postInstall = ''
          wrapProgram $out/bin/wst --set-default WST_CHROMIUM ${pkgs.chromium}/bin/chromium
        '';
      };
      default = wst;
    };
    apps.${system} = rec {
      wst = {
        type = "app";
        program = "${self.packages.${system}.wst}/bin/wst";
      };
      default = wst;
    };

    devShells.${system}.default = pkgs.mkShell {
      buildInputs = [
        python
        pkgs.playwright-driver.browsers
        pkgs.go
        pkgs.chromium
      ];
      shellHook = ''
        # CA-bundel: op NixOS bestaat /etc/ssl/cert.pem niet, waardoor
        # Python/urllib geen vertrouwde certs vindt.
        export SSL_CERT_FILE=${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt

        export PLAYWRIGHT_BROWSERS_PATH=${pkgs.playwright-driver.browsers}
        export PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS=true

        # Chromium for the Go browser-login (wst): chromedp reads $WST_CHROMIUM.
        export WST_CHROMIUM=${pkgs.chromium}/bin/chromium

        # Interactive setup: welcome banner + drop into user's real login shell
        if [ -t 0 ] && [ -t 1 ] && [ -z "$WT_DEV_SHELL" ]; then
          export WT_DEV_SHELL=1

          _WT_DIR=$(mktemp -d)

          # wt-help as a standalone script so it works from any shell
          cat > "$_WT_DIR/wt-help" << 'WT_HELP_SCRIPT'
#!/bin/sh
# Inner width: 58 visible chars between ║ and ║
printf '\n'
printf '\e[1;36m╔══════════════════════════════════════════════════════════╗\e[0m\n'
printf '\e[1;36m║\e[0m     \e[1;33mWorshipTools\e[0m Dev Environment  ·  \e[0;35mEGH\e[0m                 \e[1;36m║\e[0m\n'
printf '\e[1;36m╠══════════════════════════════════════════════════════════╣\e[0m\n'
printf '\e[1;36m║\e[0m  \e[1;37mToken\e[0m                                                   \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython get_token.py\e[0m             Token vernieuwen      \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m  \e[1;37mOverzicht\e[0m                                               \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython list_members.py\e[0m          Leden tonen           \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython list_members.py\e[0m \e[0;33m--roles\e[0m  Rollen per lid        \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython list_roles.py\e[0m            Rollen met leden      \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython list_teams.py\e[0m            Teams & rollen        \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython scrape_services.py\e[0m       Aankomende diensten   \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m  \e[1;37mBeheer\e[0m                                                  \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython copy_service.py\e[0m \e[0;33m<id> <datum>\e[0m                   \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → Dienst kopiëren naar nieuwe datum                 \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython roster_from_xlsx.py\e[0m \e[0;33m<xlsx> [--sheet N]\e[0m         \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → XLSX rooster omzetten naar JSON                   \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython roster_from_xlsx.py\e[0m \e[0;33m--list-sheets <xlsx>\e[0m       \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → Tabbladen en standaardkeuze tonen                 \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython roster_from_csv.py\e[0m \e[0;33m<csv> [--dry-run]\e[0m           \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → CSV rooster omzetten naar JSON                    \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython assign_service.py\e[0m \e[0;33m<json> [--dry-run]\e[0m           \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → Rooster toewijzen + naam/notes bijwerken          \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m  \e[1;37mAfwezigheid\e[0m                                             \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython list_unavailability.py\e[0m \e[0;33m--profiles\e[0m              \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → Afwezigheid per persoon tonen                     \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython list_unavailability.py\e[0m \e[0;33m--services [--all]\e[0m      \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → Afwezigheid per komende dienst                    \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython set_unavailability.py\e[0m \e[0;33m<json> [--replace]\e[0m       \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → Blockout-datums instellen                         \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m  \e[0;32mwt-keepalive\e[0m                      Token daemon starten  \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m  \e[0;32mwt-help\e[0m                           Dit scherm tonen      \e[1;36m║\e[0m\n'
printf '\e[1;36m╚══════════════════════════════════════════════════════════╝\e[0m\n'
printf '\n'
WT_HELP_SCRIPT
          chmod +x "$_WT_DIR/wt-help"
          export PATH="$_WT_DIR:$PATH"

          # Show welcome banner now (in bash context, before exec)
          "$_WT_DIR/wt-help"

          # Find the user's real login shell (nix may override $SHELL with bash)
          _LOGIN_SHELL=$(getent passwd "$USER" 2>/dev/null | cut -d: -f7)
          _LOGIN_SHELL="''${_LOGIN_SHELL:-''${SHELL:-zsh}}"

          case "$_LOGIN_SHELL" in
            */zsh)
              # ZDOTDIR trick: source user's own .zshrc first, then restore
              cat > "$_WT_DIR/.zshrc" << 'WT_ZSHRC'
[[ -f "$HOME/.zshrc" ]] && source "$HOME/.zshrc"
unset ZDOTDIR
PROMPT="%F{208}(nix-dev)%f $PROMPT"
wt-keepalive() {
  if [[ -n "$WT_TOKEN_PID" ]] && kill -0 "$WT_TOKEN_PID" 2>/dev/null; then
    echo "Token daemon draait al (PID $WT_TOKEN_PID)"
    return
  fi
  python keep_token.py &
  export WT_TOKEN_PID=$!
  _wt_stop_daemon() {
    kill "$WT_TOKEN_PID" 2>/dev/null
    notify-send -u normal "WorshipTools" "Token daemon gestopt"
  }
  autoload -Uz add-zsh-hook
  add-zsh-hook zshexit _wt_stop_daemon
  trap '_wt_stop_daemon' HUP TERM INT
  echo "Token daemon gestart (PID $WT_TOKEN_PID)"
}
WT_ZSHRC
              export ZDOTDIR="$_WT_DIR"
              ;;
            */bash)
              cat > "$_WT_DIR/.bashrc" << 'WT_BASHRC'
[[ -f "$HOME/.bashrc" ]] && source "$HOME/.bashrc"
PS1="\[\e[38;5;208m\](nix-dev)\[\e[0m\] ''${PS1:-\\$ }"
wt-keepalive() {
  if [[ -n "$WT_TOKEN_PID" ]] && kill -0 "$WT_TOKEN_PID" 2>/dev/null; then
    echo "Token daemon draait al (PID $WT_TOKEN_PID)"
    return
  fi
  python keep_token.py &
  export WT_TOKEN_PID=$!
  trap 'kill "$WT_TOKEN_PID" 2>/dev/null; notify-send -u normal "WorshipTools" "Token daemon gestopt"; echo "Token daemon gestopt."' EXIT HUP TERM INT
  echo "Token daemon gestart (PID $WT_TOKEN_PID)"
}
WT_BASHRC
              _WT_EXEC_ARGS=(--rcfile "$_WT_DIR/.bashrc")
              ;;
          esac

          exec "$_LOGIN_SHELL" "''${_WT_EXEC_ARGS[@]}"
        fi
      '';
    };
  };
}
