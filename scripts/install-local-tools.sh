#!/usr/bin/env bash
set -euo pipefail

BIN_DIR="${BIN_DIR:-$HOME/.local/bin}"
mkdir -p "$BIN_DIR"

KUBECTL_VERSION="v1.37.3"
KIND_VERSION="v0.33.0"
HELM_VERSION="v4.3.2"
FLUX_VERSION="v2.10.1"
KUSTOMIZE_VERSION="v5.8.3"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "Unsupported arch: $ARCH" >&2; exit 1 ;;
esac

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

install_kubectl() {
  echo "==> Installing kubectl ${KUBECTL_VERSION}"
  curl -fsSL "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/${OS}/${ARCH}/kubectl" -o "$TMP_DIR/kubectl"
  chmod +x "$TMP_DIR/kubectl"
  mv "$TMP_DIR/kubectl" "$BIN_DIR/kubectl"
}

install_kind() {
  echo "==> Installing kind ${KIND_VERSION}"
  curl -fsSL "https://kind.sigs.k8s.io/dl/${KIND_VERSION}/kind-${OS}-${ARCH}" -o "$TMP_DIR/kind"
  chmod +x "$TMP_DIR/kind"
  mv "$TMP_DIR/kind" "$BIN_DIR/kind"
}

install_helm() {
  echo "==> Installing helm ${HELM_VERSION}"
  curl -fsSL "https://get.helm.sh/helm-${HELM_VERSION}-${OS}-${ARCH}.tar.gz" -o "$TMP_DIR/helm.tar.gz"
  tar -xzf "$TMP_DIR/helm.tar.gz" -C "$TMP_DIR"
  mv "$TMP_DIR/${OS}-${ARCH}/helm" "$BIN_DIR/helm"
  chmod +x "$BIN_DIR/helm"
}

install_flux() {
  local ver="${FLUX_VERSION#v}"
  echo "==> Installing flux ${FLUX_VERSION}"
  curl -fsSL "https://github.com/fluxcd/flux2/releases/download/${FLUX_VERSION}/flux_${ver}_${OS}_${ARCH}.tar.gz" -o "$TMP_DIR/flux.tar.gz"
  tar -xzf "$TMP_DIR/flux.tar.gz" -C "$TMP_DIR"
  mv "$TMP_DIR/flux" "$BIN_DIR/flux"
  chmod +x "$BIN_DIR/flux"
}

install_kustomize() {
  echo "==> Installing kustomize ${KUSTOMIZE_VERSION}"
  curl -fsSL "https://github.com/kubernetes-sigs/kustomize/releases/download/kustomize%2F${KUSTOMIZE_VERSION}/kustomize_${KUSTOMIZE_VERSION}_${OS}_${ARCH}.tar.gz" -o "$TMP_DIR/kustomize.tar.gz"
  tar -xzf "$TMP_DIR/kustomize.tar.gz" -C "$TMP_DIR"
  mv "$TMP_DIR/kustomize" "$BIN_DIR/kustomize"
  chmod +x "$BIN_DIR/kustomize"
}

install_kubectl
install_kind
install_helm
install_flux
install_kustomize

echo ""
echo "Installed tools in ${BIN_DIR}:"
"$BIN_DIR/kubectl" version --client=true
"$BIN_DIR/kind" version
"$BIN_DIR/helm" version --short
"$BIN_DIR/flux" --version
"$BIN_DIR/kustomize" version
