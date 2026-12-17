# Todo app

The browser opens `/`. On each page request, todo-app fetches a JSON array
of strings from `http://todo-backend-svc:3457/todos` and renders the list in Go.
The image cache stays on `todo-app-pv-claim`.

The form posts the URL-encoded field `todo` directly to `/todos` through the
Ingress. [todo-backend](../todo-backend) trims whitespace, accepts 1–140
characters, and redirects the browser to `/` with HTTP 303. Refreshing
the page fetches the list again. The backend runs as a single replica and
starts with an empty list on each restart.

## Build and publish the images to Docker Hub

Run these commands from the repository root.

```bash
docker build -t oppearo/todo-backend-go ./todo-backend
docker build -t oppearo/todo-app-go ./todo-app

docker push oppearo/todo-backend-go
docker push oppearo/todo-app-go
```

For a reproducible deployment, copy each push's digest into its Deployment
before applying the manifests. Use `oppearo/todo-backend-go@sha256:<digest>`
and `oppearo/todo-app-go@sha256:<digest>` with their respective digests.
This avoids reusing a cached `latest` image with `imagePullPolicy: IfNotPresent`.

## Run in k3d

The default Ingress listens on port 80. The examples below assume that k3d
maps it to host port 8081. For a new cluster, run the following command.

```bash
k3d cluster create k3s-default -p '8081:80@loadbalancer'
```

Todo and Log output both use `/` on the same host. Keep one Ingress active at
a time. Removing an Ingress leaves the pods, Services and stored data in place.

### Deploy Todo

For local builds, import both images into the `k3s-default` cluster.
Skip this step when pulling published images from Docker Hub.

```bash
k3d image import -c k3s-default oppearo/todo-backend-go oppearo/todo-app-go
```

The cluster needs the `local-path` storage class.

```bash
kubectl apply -f pvc-manifests/persistentvolumeclaim-todo.yaml
kubectl apply -f todo-backend/manifests/
kubectl rollout status deployment/todo-backend-dep
kubectl delete -f log-output/manifests/ingress.yaml --ignore-not-found
kubectl apply -f todo-app/manifests/
kubectl rollout status deployment/todo-app-dep
```

After rebuilding and importing a local image under the same name,
restart its Deployment to pick up the change. For example,
run `kubectl rollout restart deployment/todo-app-dep` for the frontend.

Open [the todo app](http://localhost:8081/)
and submit a todo, or test the same flow from the terminal.

```bash
curl -L --data-urlencode 'todo=Learn Kubernetes' http://localhost:8081/todos
curl http://localhost:8081/todos
```

The first command follows the redirect and prints the rendered page.
The second prints the JSON list.