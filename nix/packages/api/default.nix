{
  buildGo127Module,
  src,
  ...
}:
buildGo127Module {
  pname = "modlet-api";
  version = "0.0.0-alfa";
  inherit src;
  vendorHash = null;
  subPackages = [ "cmd/api" ];
  meta.mainProgram = "api";
}
