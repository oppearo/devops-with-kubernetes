# Ping pong app

## Create container

Test locally with the following steps:

```bash
docker build --tag oppearo/ping-pong-go .
docker volume create pingpong-data
docker run 
curl http://localhost:5000/pingpong
```

Push to Docker Hub:

```bash
docker push oppearo/ping-pong-go
```

## Example outputs

In (localhost:8081/pingpong)[http://localhost:8081/pingpong]

```text
Ping / Pongs: 1
```

The amount of pings is read from "/shared/pingpong.txt" when starting the application.

And output from curl and kubectl logs for the pod:

```bash
❯ curl localhost:8081/pingpong
Ping / Pongs: 7%

❯ kubectl logs ping-pong-dep-59bd949dfd-tsv29
Server is running on port 3002
Ping / Pongs: 1
Ping / Pongs: 2
Ping / Pongs: 3
Ping / Pongs: 4
Ping / Pongs: 5
Ping / Pongs: 6
Ping / Pongs: 7
```
