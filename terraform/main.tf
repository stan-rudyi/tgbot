resource "flux_bootstrap_git" "this" {
  path               = "clusters/colima"
  version            = "v2.10.2"
  embedded_manifests = true

  components = [
    "source-controller",
    "kustomize-controller",
    "helm-controller",
    "notification-controller"
  ]
}
