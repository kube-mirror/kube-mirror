# kube-mirror

kube-mirror copies Secrets and ConfigMaps to other namespaces and keeps the copies in sync
with the original.

A Pod can only read Secrets and ConfigMaps from its own namespace. With kube-mirror you keep
one original, and kube-mirror maintains the copies wherever they are needed.

> **Status:** early development; expect breaking changes before v1.0.

## Installation

```sh
kubectl apply -f https://github.com/kube-mirror/kube-mirror/releases/latest/download/install.yaml
```

This installs kube-mirror into the `kube-mirror-system` namespace. To install a specific
version, replace `latest/download` with `download/v0.0.1`.

To uninstall:

```sh
kubectl delete -f https://github.com/kube-mirror/kube-mirror/releases/latest/download/install.yaml
```

Copies that kube-mirror created stay in place after uninstalling.

## Usage

<p align="center">
  <img src="docs/mirror.svg" width="720" alt="kube-mirror copies a Secret from namespace infra to namespace app and keeps the copy in sync">
</p>

Allow a namespace to receive copies:

```sh
kubectl label namespace app kube-mirror.io/accept=true
```

Mark the Secret or ConfigMap you want to share, and list where it should go:

```sh
kubectl label    secret db-creds -n infra kube-mirror.io/enabled=true
kubectl annotate secret db-creds -n infra kube-mirror.io/target-namespaces="app"
```

A copy of `db-creds` now exists in `app`. When the original changes, the copy changes too.

## Labels and annotations

| Set on | Key | Value |
|---|---|---|
| Original | `kube-mirror.io/enabled` (label) | `"true"` |
| Original | `kube-mirror.io/target-namespaces` (annotation) | Comma-separated namespaces, e.g. `"app, staging"` |
| Original | `kube-mirror.io/deletion-policy` (annotation) | `Delete` (default) or `Retain` |
| Namespace | `kube-mirror.io/accept` (label) | `"true"` |

## Behavior

### Copies stay in sync

kube-mirror watches the original and its copies continuously:

- When the original changes, every copy is updated right away. The only exception is a
  Secret's type, which Kubernetes does not allow to change.
- When someone edits or deletes a copy, kube-mirror restores it from the original.
- When a new namespace is added to `target-namespaces`, or a namespace gains the `accept`
  label, it receives its copy right away.

There is no polling interval; changes are picked up as they happen.

### Other rules

- A copy is removed when the original is deleted or unlabeled, when its namespace is removed
  from `target-namespaces`, or when its namespace loses the `accept` label.
  With `deletion-policy: Retain`, the copy is kept instead.
- kube-mirror never changes or deletes an object it did not create.
- The Secret type and binary data are copied as they are.
- Secrets of type `kubernetes.io/service-account-token` are never mirrored: they are the
  identity of a ServiceAccount and must stay in its namespace.

## Troubleshooting

kube-mirror records events on the original object:

```sh
kubectl describe secret db-creds -n infra
```

A `TargetNotAllowed` warning means the target namespace has no `kube-mirror.io/accept=true`
label. `TargetExists` means the namespace already has an object with the same name that
kube-mirror did not create. `SourceNotSupported` means the original is of a type that
kube-mirror does not copy.

To list all copies:

```sh
kubectl get secrets,configmaps -A -l app.kubernetes.io/managed-by=kube-mirror
```

## Development

Locally, against your current kubeconfig context:

```sh
go run ./cmd --zap-devel
```

If ports 8080 or 8081 are in use, add `--metrics-bind-address=0 --health-probe-bind-address=0`.

In a cluster:

```sh
docker build -t <your-image> .
cd config/manager && kustomize edit set image controller=<your-image> && cd -
kubectl apply -k config/default
```


## License

[Apache License 2.0](LICENSE)
