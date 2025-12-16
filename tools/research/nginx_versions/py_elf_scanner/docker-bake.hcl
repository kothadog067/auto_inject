group "default" {
  targets = ["macos-arm64"]
}

group "all" {
  targets = ["linux-amd64", "linux-arm64", "macos-amd64", "macos-arm64"]
}

group "linux" {
  targets = ["linux-amd64", "linux-arm64"]
}

group "macos" {
  targets = ["macos-amd64", "macos-arm64"]
}

target "base" {
  dockerfile = "Dockerfile.pyapp"
  output     = ["type=local,dest=./dist"]
}

target "linux-amd64" {
  inherits = ["base"]
  target   = "linux-amd64"
}

target "linux-arm64" {
  inherits = ["base"]
  target   = "linux-arm64"
}

target "macos-amd64" {
  inherits = ["base"]
  target   = "macos-amd64"
}

target "macos-arm64" {
  inherits = ["base"]
  target   = "macos-arm64"
}
