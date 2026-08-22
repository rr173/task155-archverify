#!/usr/bin/env bash
set -euo pipefail
# 评测构建脚本：双架构分别构建
# usage: bash build_benzhi_docker.sh <镜像名> <平台>
IMAGE="${1:?usage: build_benzhi_docker.sh <镜像名> <平台>}"
PLATFORM="${2:?usage: build_benzhi_docker.sh <镜像名> <平台>}"
docker buildx build --platform "$PLATFORM" -f benzhi.Dockerfile -t "$IMAGE" .
