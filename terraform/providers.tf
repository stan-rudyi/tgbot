terraform {
  required_version = ">= 1.7.0"

  required_providers {
    flux = {
      source  = "fluxcd/flux"
      version = "~> 1.7"
    }
  }
}

provider "flux" {
  kubernetes = {
    config_path    = pathexpand("~/.kube/config")
    config_context = "colima"
  }

  git = {
    url    = "ssh://git@github.com/stan-rudyi/cloud-native-devops.git"
    branch = "main"

    ssh = {
      username    = "git"
      private_key = file(pathexpand(var.ssh_private_key_path))
    }
  }
}
