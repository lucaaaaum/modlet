self:
{
  config,
  lib,
  pkgs,
  ...
}:

with lib;

let
  cfg = config.services.modlet;
  modlet = pkgs.callPackage (self + "/nix/packages/modlet/default.nix") { src = self; };
  description = "modlet, the small moderation agent";
in
{
  options.services.modlet = {
    enable = mkEnableOption description;

    secretsFile = mkOption {
      type = types.nullOr types.str;
      default = null;
      description = ''
        Path to a file containing environment variables with sensitive configuration.
        The file is loaded by systemd at service startup and never passes through the Nix store.

        Expected variables:
          DATABASE_URL
          ENCRYPTION_KEY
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

    port = mkOption {
      type = types.port;
      default = 8080;
      description = "Port the API listens on.";
    };

    jobGracePeriod = mkOption {
      type = types.ints.positive;
      default = 60;
      description = ''
        Seconds that running moderations get to finish when the service stops, before they are
        cancelled and left for a retry. systemd waits 30 seconds more before killing the service.
      '';
    };

    sweepInterval = mkOption {
      type = types.ints.positive;
      default = 60;
      description = ''
        Seconds between the sweeps that mark as failed the reports whose moderation was given up on.
      '';
    };
  };

  config = mkIf cfg.enable {
    # The first token can only be issued by the modlet binary itself.
    environment.systemPackages = [ modlet ];

    systemd.services.modlet = {
      inherit description;

      wantedBy = [ "multi-user.target" ];
      after = [ "network.target" ];

      environment = {
        PORT = toString cfg.port;
        PROMPT_INJECTION_GUARD = boolToString cfg.promptInjectionGuard;
        JOB_GRACE_PERIOD = "${toString cfg.jobGracePeriod}s";
        SWEEP_INTERVAL = "${toString cfg.sweepInterval}s";
      };

      serviceConfig = {
        ExecStart = getExe modlet;
        Restart = "always";
        RestartSec = 5;
        TimeoutStopSec = cfg.jobGracePeriod + 30;
        DynamicUser = true;
        EnvironmentFile = mkIf (cfg.secretsFile != null) cfg.secretsFile;
      };
    };
  };
}
