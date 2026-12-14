# Install: Kubernetes

gonzbd is a **single-instance** application: one process holds a lock on its
state directory and keeps a SQLite database. It does not scale out and does
not need to. The manifests in
[`deploy/kubernetes/`](https://github.com/piwi3910/gonzbd/tree/main/deploy/kubernetes)
deploy one replica with a `Recreate` strategy and two ReadWriteOnce volumes.

> **Image.**
> The manifests reference `ghcr.io/piwi3910/gonzbd`, the name the release
> workflow pushes to when a version tag is created. No tag has been pushed
> yet, so there is no published image at the time of writing: build and
> push the image to your own registry (`docker build`, then `docker push`)
> and change `image:` in `deployment.yaml`. Pin a version rather than
> `latest` once images exist.

## What is in the directory

| File                  | Content                                                                              |
| --------------------- | ------------------------------------------------------------------------------------ |
| `namespace.yaml`      | The `gonzbd` namespace.                                                              |
| `configmap.yaml`      | Environment settings (`GONZBD_*`): log format, metrics, public URL, trusted proxies. |
| `pvc.yaml`            | Two PersistentVolumeClaims: `gonzbd-config` (2 Gi) and `gonzbd-downloads` (500 Gi).  |
| `deployment.yaml`     | One replica, `Recreate`, non-root, read-only root filesystem, probes, resources.     |
| `service.yaml`        | ClusterIP Service on port 8080.                                                      |
| `ingress.yaml`        | Example nginx Ingress with TLS for `gonzbd.example.com`.                             |
| `secret.example.yaml` | Optional Secret to provision the API keys. Not part of the kustomization.            |
| `kustomization.yaml`  | Ties the above together.                                                             |

## Deploy

Edit the host name, storage sizes and classes, `GONZBD_PUBLIC_URL`,
`GONZBD_TRUSTED_PROXIES` (the CIDR of your ingress controller pods) and the
image, then:

```sh
kubectl apply -k deploy/kubernetes
kubectl -n gonzbd rollout status deploy/gonzbd
kubectl -n gonzbd port-forward svc/gonzbd 8080:8080   # then open http://localhost:8080
```

The manifests were checked with `kubectl kustomize deploy/kubernetes`,
`kubeconform -strict` and `kubectl apply --dry-run=client`.

## Design notes

- **Security context.** The pod runs as `runAsNonRoot` with user and group
  65532 (the image user), `fsGroup: 65532` so the volumes are writable, the
  default seccomp profile, `allowPrivilegeEscalation: false`, all capabilities
  dropped and `readOnlyRootFilesystem: true`. Everything gonzbd writes is under
  `/config` and `/downloads`, so no `emptyDir` is needed.
- **Probes.** `/healthz/live` answers while the process runs and drives the
  startup and liveness probes; `/healthz/ready` answers 200 once startup
  reconciliation is done and drives readiness. Neither needs credentials.
- **Storage.** Both claims are `ReadWriteOnce`. Use block-style, node-local or
  CSI block storage for `/config`: SQLite does not belong on NFS. Keep
  incomplete and complete downloads on the one `/downloads` volume so
  publishing is an atomic rename. The apps that import the output (Sonarr,
  Radarr) must see the same files. With a ReadWriteOnce claim that means
  scheduling them on the same node with the same claim, or switching
  `gonzbd-downloads` to a ReadWriteMany class and using remote path mappings
  in the apps where the mount paths differ
  ([Sonarr and Radarr](sonarr-radarr.md)).
- **One replica, Recreate.** Rolling updates would start a second pod against
  the same volumes. `Recreate` stops the old pod first. The grace period of 45
  seconds exceeds `GONZBD_SHUTDOWN_TIMEOUT` (30 s), so final checkpoints are
  written.
- **Resources.** Requests of 250m CPU and 256 Mi, a 1 Gi memory limit and no
  CPU limit. Raise the memory limit together with `GONZBD_MEMORY_BUDGET` if
  you raise the download buffer budget ([Configuration](configuration.md)).
- **Secrets.** gonzbd needs no secret to start. The API keys are generated at
  first start and kept in the database. To provision them from outside, copy
  `secret.example.yaml`, set the values, apply it and uncomment the
  `secretRef` in the Deployment's `envFrom`. Provider passwords are entered in
  the UI and stored in the database; back it up
  ([Backup and restore](backup.md)).
- **Ingress.** Terminate TLS at the ingress, set `GONZBD_TRUSTED_PROXIES` and
  `GONZBD_PUBLIC_URL`, and raise the request body limit for NZB uploads (the
  example sets `proxy-body-size: 50m` for ingress-nginx). Apps inside the
  cluster should use the Service (`http://gonzbd.gonzbd.svc:8080`) instead of
  the Ingress.
- **Metrics.** `GONZBD_METRICS=true` serves Prometheus text at `/metrics`
  behind the main API key ([Metrics](metrics.md)); a ServiceMonitor must send
  the key as a bearer token or `apikey` parameter as described there.
