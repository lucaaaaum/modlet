self:
{
  config,
  lib,
  pkgs,
  ...
}:

with lib;

let
  cfg = config.services.modlet.api;
  api = pkgs.callPackage (self + "/nix/packages/api/default.nix") { src = self; };
  description = "modlet, the small moderation agent";
in
{
  options.services.modlet.api = {
    enable = mkEnableOption description;

    secretsFile = mkOption {
      type = types.nullOr types.str;
      default = null;
      description = ''
        Path to a file containing environment variables with sensitive configuration.
        The file is loaded by systemd at service startup and never passes through the Nix store.

        Expected variables:
          DATABASE_URL
      '';
    };

    promptInjectionGuard = mkOption {
      type = types.bool;
      default = true;
      description = ''
        Whether the payload of a report reaches the model fenced off as data, so instructions
        written into the reported content are not followed. Profiles and registrations may
        still choose otherwise; this applies to reports where neither does.
      '';
    };
  };

  config = mkIf cfg.enable {
    systemd.services.modlet-api = {
      inherit description;

      wantedBy = [ "multi-user.target" ];
      after = [ "network.target" ];

      environment.PROMPT_INJECTION_GUARD = boolToString cfg.promptInjectionGuard;

      serviceConfig = {
        ExecStart = getExe api;
        Restart = "always";
        RestartSec = 5;
        # The API gives running moderations 60 seconds to finish when it stops.
        TimeoutStopSec = 90;
        DynamicUser = true;
        EnvironmentFile = mkIf (cfg.secretsFile != null) cfg.secretsFile;
      };
    };
  };
}
