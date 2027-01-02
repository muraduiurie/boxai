#!/usr/bin/env bash
# Prints a kubeconfig for the legio-deployer service account (created by
# deploy/ci-access.yaml), limited to the legio namespace. The output is a
# credential: pipe it straight into the GitHub secret, do not save it.
#
#   scripts/ci-kubeconfig.sh | gh secret set KUBE_CONFIG
#
# Uses the current kubectl context unless KUBE_CONTEXT is set.
set -euo pipefail

ctx="${KUBE_CONTEXT:-$(kubectl config current-context)}"
ns=legio
secret=legio-deployer-token

cluster="$(kubectl config view --raw -o jsonpath="{.contexts[?(@.name==\"$ctx\")].context.cluster}")"
server="$(kubectl config view --raw -o jsonpath="{.clusters[?(@.name==\"$cluster\")].cluster.server}")"
ca="$(kubectl --context "$ctx" -n "$ns" get secret "$secret" -o jsonpath='{.data.ca\.crt}')"
token="$(kubectl --context "$ctx" -n "$ns" get secret "$secret" -o jsonpath='{.data.token}' | base64 --decode)"

if [ -z "$server" ] || [ -z "$ca" ] || [ -z "$token" ]; then
  echo "could not read the cluster address or the $secret secret in namespace $ns" >&2
  exit 1
fi

cat <<KUBECONFIG
apiVersion: v1
kind: Config
clusters:
  - name: legio
    cluster:
      server: $server
      certificate-authority-data: $ca
contexts:
  - name: legio
    context:
      cluster: legio
      namespace: $ns
      user: legio-deployer
current-context: legio
users:
  - name: legio-deployer
    user:
      token: $token
KUBECONFIG
