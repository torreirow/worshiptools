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

        # Interactive setup: wrap user's shell with wt-help + welcome banner
        if [ -t 0 ] && [ -t 1 ] && [ -z "$WT_DEV_SHELL" ]; then
          export WT_DEV_SHELL=1

          # Write a temp zshrc that layers on top of the user's own config
          _WT_DIR=$(mktemp -d)
          cat > "$_WT_DIR/.zshrc" << 'WT_ZSHRC'
# Load the user's own zsh config (oh-my-zsh, prompt, aliases, etc.)
[[ -f "$HOME/.zshrc" ]] && source "$HOME/.zshrc"

# Restore ZDOTDIR so the rest of the session behaves normally
unset ZDOTDIR

wt-help() {
  printf '\n'
  printf '\e[1;36m╔══════════════════════════════════════════════════════════╗\e[0m\n'
  printf '\e[1;36m║\e[0m     \e[1;33mWorshipTools\e[0m Dev Environment  ·  \e[0;35mEGH\e[0m              \e[1;36m║\e[0m\n'
  printf '\e[1;36m╠══════════════════════════════════════════════════════════╣\e[0m\n'
  printf '\e[1;36m║\e[0m  \e[1;37mToken\e[0m                                                     \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython get_token.py\e[0m              Token vernieuwen     \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m  \e[1;37mOverzicht\e[0m                                                 \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython list_members.py\e[0m           Leden tonen          \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython list_teams.py\e[0m             Teams & rollen       \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython scrape_services.py\e[0m        Aankomende diensten  \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m  \e[1;37mBeheer\e[0m                                                    \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython copy_service.py\e[0m \e[0;33m<id> <datum>\e[0m                 \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m      → Dienst kopiëren naar nieuwe datum                \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython create_roster_json.py\e[0m \e[0;33m<csv>\e[0m \e[0;33m[--dry-run]\e[0m      \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m      → CSV rooster omzetten naar JSON                   \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m    \e[0;32mpython assign_service.py\e[0m \e[0;33m<json>\e[0m                       \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m      → Rooster toewijzen + naam/notes bijwerken         \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m                                                          \e[1;36m║\e[0m\n'
  printf '\e[1;36m║\e[0m  \e[0;32mwt-help\e[0m                          Dit scherm tonen     \e[1;36m║\e[0m\n'
  printf '\e[1;36m╚══════════════════════════════════════════════════════════╝\e[0m\n'
  printf '\n'
}

wt-help
WT_ZSHRC

          export ZDOTDIR="$_WT_DIR"
          exec "$SHELL"
        fi
      '';
    };
  };
}
