# task155-archverify · 档案脱敏发布核验服务

纯后端 Go 服务：提交待公开文本 + 脱敏规则集，定位 PII/规则例外/人工标记，产出
**可发布 / 待复核 / 禁止发布** 三类核验结论；发布时绑定原文哈希 + 规则版本 + 替换清单，
生成不可变发布版本（只可撤销或建新版，不可覆盖）。

## 技术栈

- Go 1.26.3（`GOTOOLCHAIN=local`，CGO_ENABLED=0）
- SQLite（纯 Go 驱动 `modernc.org/sqlite`，离线可构建）
- 组件版本锁见 `component-versions.json`

## 目录结构

```
cmd/archverify/main.go   # 入口，支持 --addr / --db / --smoke-test
internal/
  model/                 # 实体与错误
  util/                  # ID / 哈希
  store/                 # SQLite 持久化（建表迁移 + 各实体 CRUD）
  rule/                  # PII 目录 / 匹配 / 规则集
  detect/                # 检测与脱敏定位
  verify/                # 结论引擎
  publish/               # 不可变版本 / 令牌 / 撤销 / 比较
  review/                # 局部复核
  audit/                 # 审计轨迹
  service/               # 编排
  api/                   # HTTP API
```

## 运行

```bash
go run ./cmd/archverify --db archverify.db --addr :8080
go run ./cmd/archverify --smoke-test        # 自检
```

## 核心 API（前缀 /api）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET  | /health | 健康检查 |
| GET  | /selfcheck | 自检 + 统计 |
| POST | /documents | 提交并核验 |
| GET  | /documents | 文档列表 |
| GET  | /documents/{id} | 单文档完整报告 |
| GET  | /documents/{id}/hits | 命中坐标 |
| GET  | /documents/{id}/reviews | 复核记录 |
| GET  | /documents/{id}/audit | 审计轨迹 |
| POST | /documents/{id}/marks | 追加人工标记并重验 |
| POST | /documents/{id}/reviews | 单个命中复核 |
| POST | /documents/{id}/reverify | 重新核验 |
| POST | /documents/{id}/publish | 发布不可变版本 |
| GET  | /documents/{id}/versions | 发布版本列表 |
| POST | /documents/{id}/versions/compare | 版本比较 |
| POST | /documents/{id}/versions/{vid}/revoke | 撤销版本 |
| POST | /batch | 批量核验（带断点恢复） |
| GET  | /batch/{id} | 批量任务进度 |
| GET  | /rulesets | 规则集列表 |
| GET  | /rulesets/{id} | 规则集详情 |
| GET  | /stats | 全局统计 |

## 构建与验证

```bash
GOTOOLCHAIN=local GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn CGO_ENABLED=0 \
  go test -mod=mod ./...
go build ./cmd/archverify
bash build_benzhi_docker.sh archverify:test linux/amd64
docker run --rm archverify:test /app/archverify --smoke-test
```
