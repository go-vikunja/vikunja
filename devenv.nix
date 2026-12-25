{ pkgs, lib, config, inputs, ... }:

let
  pkgs-unstable = import inputs.nixpkgs-unstable { system = pkgs.stdenv.system; };
in {
  # staticcheck 2026.1 tests panic when rebuilt with go 1.27; drop when nixpkgs ships a fixed release
  overlays = [
    (final: prev: { go-tools = prev.go-tools.overrideAttrs (_: { doCheck = false; }); })
  ];

  scripts.patch-sass-embedded.exec = ''
  find node_modules/.pnpm/sass-embedded-linux-*/node_modules/sass-embedded-linux-*/dart-sass/src -name dart -print0 | xargs -I {} -0 patchelf --set-interpreter "$(<$NIX_CC/nix-support/dynamic-linker)" {}
  '';

  tasks."factory:setup".exec = ''
    set -euo pipefail
    cd "$DEVENV_ROOT"

    for module in . build veans; do
      go -C "$module" mod download
    done
    mage build

    mkdir -p .devenv/state/vikunja
    if [ ! -e config.yml ]; then
      cat > config.yml <<EOF
    service:
      rootpath: "."
      publicurl: "http://localhost:4173"
    database:
      path: ".devenv/state/vikunja/vikunja.db"
    files:
      basepath: ".devenv/state/vikunja/files"
    mailer:
      enabled: true
      host: "127.0.0.1"
      port: 1025
    EOF
    fi

    pnpm --dir desktop install --frozen-lockfile --prefer-offline
    PUPPETEER_SKIP_DOWNLOAD=1 pnpm --dir frontend install --frozen-lockfile --prefer-offline
  '';

	packages = with pkgs-unstable; [
    # General tools
    git-cliff 
    actionlint
    crowdin-cli
    nfpm
    # API tools
    golangci-lint mage
    # Desktop
    electron
    # Font processing tools
    wget
    python3
    python3Packages.pip
    python3Packages.fonttools
    python3Packages.brotli
    nodejs_26
  ];
  
  languages = {
    javascript = {
      enable = true;
      package = pkgs-unstable.nodejs-slim_26;
      pnpm = {
        enable = true;
        package = pkgs-unstable.pnpm;
      };
    };
    
    go = {
      enable = true;
      package = pkgs-unstable.go_1_27;
      enableHardeningWorkaround = true;
    };
  };
  
  services.mailpit = {
    enable = true;
    package = pkgs-unstable.mailpit;
  };

  processes.api.exec = ''
    cd "$DEVENV_ROOT" && mage build && exec ./vikunja
  '';

  processes.frontend.exec = ''
    # Vite rejects unknown Host headers, e.g. from preview proxies
    if [ -n "''${ZWEIG_PREVIEW_DOMAIN:-}" ]; then
      export __VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS=".$ZWEIG_PREVIEW_DOMAIN"
    fi
    export DEV_PROXY=http://127.0.0.1:3456
    cd "$DEVENV_ROOT/frontend" && exec pnpm dev
  '';

  env = {
    PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD = "1";
    PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS = "1";
#    PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH = "${pkgs-unstable.chromium}/bin/chromium";
    VIKUNJA_SERVICE_TESTINGTOKEN = "test";
  };
	
	devcontainer = {
		enable = true;
		settings = {
			forwardPorts = [ 4173 3456 ];
			portsAttributes = {
				"4173" = {
					label = "Vikunja Frontend dev server";
				};
				"3456" = {
					label = "Vikunja API";
				};
			};
			customizations.vscode.extensions = [
        "Syler.sass-indented"
        "codezombiech.gitignore"
        "dbaeumer.vscode-eslint"
        "editorconfig.editorconfig"
        "golang.Go"
        "lokalise.i18n-ally"
        "mikestead.dotenv"
        "mkhl.direnv"
        "vitest.explorer"
        "vue.volar"
			];
		};
	};
}
