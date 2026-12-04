{
  buildGo127Module,
  src,
  ...
}:
buildGo127Module {
  pname = "modlet";
  version = "0.0.0-alfa";
  inherit src;
  vendorHash = null;
  subPackages = [ "cmd/modlet" ];
  meta.mainProgram = "modlet";
}
