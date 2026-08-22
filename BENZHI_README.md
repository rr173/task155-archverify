# BENZHI_README

本目录为评测构建产物目录（与仓库其余标注项目布局一致）。

## 构建

评测使用 `build_benzhi_docker.sh` 对双架构分别构建：

```bash
bash build_benzhi_docker.sh <镜像名> linux/amd64
bash build_benzhi_docker.sh <镜像名> linux/arm64
```

镜像基于 `benzhi.Dockerfile`（与 `Dockerfile` 同源），使用
`docker.m.daocloud.io/library/golang:1.26.3-bookworm` 构建、
`docker.m.daocloud.io/library/alpine:3.20` 运行时，`CGO_ENABLED=0`，
依赖经 `goproxy.cn` 拉取并可离线构建。

## 自检契约

容器默认 `ENTRYPOINT ["/app/archverify"]`，评测通过追加参数触发自检：

```bash
docker run --rm <镜像名> /app/archverify --smoke-test
```

退出码 0 表示健康（数据库可迁移、统计可读）。

## 版本锁定

- Go：1.26.3（见 `go.mod` 与 `component-versions.json`）
- SQLite：3.46.1（pure-Go `modernc.org/sqlite`）
