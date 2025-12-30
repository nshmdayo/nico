{ pkgs, ... }: {
  channel = "stable-24.05";
  packages = [
    pkgs.go
    pkgs.terraform
    pkgs.nodejs_20
    pkgs.nodePackages.tailwindcss
  ];
  env = {};
  idx = {
    extensions = [];
    previews = {
      enable = true;
      previews = {};
    };
    workspace = {
      onCreate = {};
      onStart = {
        go-install = "go mod tidy";
      };
    };
  };
}
