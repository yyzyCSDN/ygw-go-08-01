# Container verification

The image uses the official Go 1.23 image and retains the full toolchain. Module
dependencies are downloaded during the build. Build and test a native image with:

```sh
docker build -f benzhi.Dockerfile -t ygw-go-08-01:benzhi .
docker run --rm ygw-go-08-01:benzhi go test ./...
```

`build_benzhi_docker.sh` defaults to amd64. Set
`TARGET_PLATFORM=linux/arm64` for arm64. This standard-library-only module also
supports running with `GOPROXY=off`.
