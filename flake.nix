{
  description = "WorshipTools planning scripts";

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
printf '\e[1;36m║\e[0m    \e[0;32mpython create_roster_json.py\e[0m \e[0;33m<csv>\e[0m \e[0;33m[--dry-run]\e[0m        \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m      → CSV rooster omzetten naar JSON                    \e[1;36m║\e[0m\n'
printf '\e[1;36m║\e[0m    \e[0;32mpython assign_service.py\e[0m \e[0;33m<json>\e[0m                       \e[1;36m║\e[0m\n'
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
WT_ZSHRC
              export ZDOTDIR="$_WT_DIR"
              ;;
            */bash)
              export PS1="\[\e[38;5;208m\](nix-dev)\[\e[0m\] ''${PS1:-\\$ }"
              ;;
          esac

          exec "$_LOGIN_SHELL"
        fi
      '';
    };
  };
}
