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
  settingsFormat = pkgs.formats.toml { };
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
          MODLET_DATABASE_URL
          MODLET_ENCRYPTION_KEY
      '';
    };

    settings = mkOption {
      type = settingsFormat.type;
      default = { };
      example = {
        database.url = "postgresql://modlet@localhost/modlet";
      };
      description = ''
        Settings written to the modlet.toml the service reads, for the keys the other options
        don't cover; those options take precedence. Secrets belong in secretsFile instead,
        since this file goes to the Nix store.
      '';
    };

    promptInjectionGuard = mkOption {
      type = types.nullOr types.bool;
      default = null;
      description = ''
        Whether the payload of a report reaches the model fenced off as data, so instructions
        written into the reported content are not followed. Profiles and registrations may
        still choose otherwise; this applies to reports where neither does.
        Null, the default, leaves it to PATCH /system/settings, and modlet keeps it on until
        then; true or false locks it.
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
        MODLET_CONFIG_FILE = settingsFormat.generate "modlet.toml" cfg.settings;
        MODLET_PORT = toString cfg.port;
        MODLET_PROMPT_INJECTION_GUARD = mkIf (cfg.promptInjectionGuard != null) (boolToString cfg.promptInjectionGuard);
        MODLET_JOB_GRACE_PERIOD = "${toString cfg.jobGracePeriod}s";
        MODLET_SWEEP_INTERVAL = "${toString cfg.sweepInterval}s";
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
