# Docker Bake configuration for building the Datadog APM injector
#
# Usage:
#   docker buildx bake                                         # Build with defaults (host platform)
#   docker buildx bake --set *.platform=linux/arm64            # Build for ARM64
#   docker buildx bake --set injector.args.INJECT_VERSION=1.2.3  # Set version
#
# Build from a git branch:
#   docker buildx bake "https://github.com/DataDog/auto_inject.git#pawel/add-bake-build-the-injector-so"
#   docker buildx bake "https://github.com/DataDog/auto_inject.git#main"
#
#   For private repositories, use SSH or set credentials:
#   docker buildx bake "git@github.com:DataDog/auto_inject.git#pawel/add-bake-build-the-injector-so"

variable "INJECT_VERSION" {
  default = "dev"
}

variable "INSTALL_PATH" {
  default = "/opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}"
}

variable "OUTPUT_DIR" {
  default = "./target"
}

variable "PLATFORM" {
  default = BAKE_LOCAL_PLATFORM
}

group "default" {
  targets = ["injector"]
}


target "build-container" {
  dockerfile = ".gitlab/Dockerfile"
  context    = "."
  platforms  = [PLATFORM]
}


target "injector" {
  dockerfile = ".docker/bake.Dockerfile"
  context    = "."
  platforms  = [PLATFORM]
  target     = "artifacts"
  contexts = {
    build-container = "target:build-container"
  }
  args = {
    INJECT_VERSION = INJECT_VERSION
    INSTALL_PATH   = INSTALL_PATH
  }
  output = ["type=local,dest=${OUTPUT_DIR}"]
}

# Multi-platform build target
target "injector-multiplatform" {
  inherits  = ["injector"]
  platforms = ["linux/amd64", "linux/arm64"]
}
