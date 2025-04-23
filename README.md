# Go Github runners

![format](https://github.com/bombfork/gg-runners/actions/workflows/format.yml/badge.svg)
![lint](https://github.com/bombfork/gg-runners/actions/workflows/lint.yml/badge.svg)
![test](https://github.com/bombfork/gg-runners/actions/workflows/test.yml/badge.svg)
![build](https://github.com/bombfork/gg-runners/actions/workflows/build.yml/badge.svg)

## Run in docker
```shell
mise docker-build-app
docker run \
  -v "./config.yaml:/config.yaml" \
  -v "./gh_privkey.pem:/gh_privkey.pem" \
  -v "./server.crt:/server.crt" \
  -v "./server.key:/server.key" \
  -v "/var/run/docker.sock:/var/run/docker.sock" \
  -p "4444:4444" \
  gg-runners:latest
```
