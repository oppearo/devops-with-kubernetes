# Log output app

On each `GET /` or `GET /status`, the content server reads the timestamp and UUID
from `/shared/status.txt` and requests the count from `http://ping-pong-svc:2346/pings`.
Only the generator and content server in the Log output pod share the `emptyDir`
volume. Neither application needs a persistent volume claim.

## Build and push both images

```bash
docker build -t oppearo/ping-pong-go ./ping-pong
docker build -t oppearo/log-output ./log-output
docker push oppearo/ping-pong-go
docker push oppearo/log-output
```

## Run both apps in k3d

The cluster pulls both images from Docker Hub. The commands below assume public
repositories and a cluster named `k3s-default`. The Ingress in
`log-output/manifests` covers both apps.

```bash
kubectl apply -f ping-pong/manifests/service.yaml -f ping-pong/manifests/deployment.yaml
kubectl rollout status deployment/ping-pong-dep
kubectl apply -f log-output/manifests/
kubectl rollout status deployment/log-output-dep
```

Restarting Ping pong resets the counter.

```bash
kubectl rollout restart deployment/ping-pong-dep
kubectl rollout restart deployment/log-output-dep
```

## Check the response

With the Ingress mapped to port 8081, increment the counter once and read it twice.

```bash
curl http://localhost:8081/pingpong
curl http://localhost:8081/
curl http://localhost:8081/status
```

Both Log output requests show the same count. After the first ping on a fresh instance,
the response looks like this.

```text
2026-10-19T15:48:04Z: 98bac9c6-01e8-47c4-b4c8-d10fd2125b09
Ping / Pongs: 1
```

The Deployment sets `PING_PONG_URL` to the Kubernetes Service URL. For local Go
runs it defaults to `http://localhost:3002/pings`. If Ping pong fails to return a
valid count within three seconds, Log output returns HTTP 502.
