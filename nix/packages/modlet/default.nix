{
  buildGo127Module,
  src,
  ...
}:
buildGo127Module rec {
  pname = "modlet";
  version = "0.1.0";
  inherit src;
  vendorHash = null;
  subPackages = [ "cmd/modlet" ];
  ldflags = [ "-X main.version=${version}" ];
  meta.mainProgram = "modlet";
}
