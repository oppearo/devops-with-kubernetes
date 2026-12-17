# Ping pong app

- `GET /pingpong` increments the counter and returns a line such as `Ping / Pongs: 1`.
- `GET /pings` returns the current number without incrementing it. Log output calls
  this endpoint through the `ping-pong-svc` Service inside the cluster.

The counter lives in memory and starts at zero whenever the process starts.

## Run locally

From the `ping-pong` directory, start the app on port 3002.

```bash
PORT=3002 go run .
```

In another terminal, check the counter before and after a ping.

```bash
curl http://localhost:3002/pings
curl http://localhost:3002/pingpong
curl http://localhost:3002/pings
```

See [Log output](../log-output/README.md#build-and-push-both-images)
to publish both images to Docker Hub and deploy them in k3d.
