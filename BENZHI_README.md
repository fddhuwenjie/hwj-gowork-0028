# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0028`
- 项目名称：灯塔透镜保养排程服务
- 项目说明：管理灯塔透镜保养计划、停灯窗口、顺序作业、返工历史和逾期风险的 Go 服务

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0028:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0028:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0028:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 灯塔透镜保养排程服务

本服务用于管理灯塔、透镜组件、保养计划、停灯窗口与完工检查，支持登记组件状态、制定保养计划、占用停灯窗口、按顺序完成检查/清洁/校准作业，并查询逾期或影响值守的计划。

## 功能特性

- 标准库 HTTP JSON 接口（无需外部框架）
- 线程安全内存存储，重启后数据不持久化
- 可注入时钟，便于测试与模拟逾期场景
- 同一灯塔的停灯窗口不可重叠
- 高优先级故障计划可原子替换尚未开始的普通计划，替换失败自动回滚
- 作业必须按检查、清洁、校准顺序完成
- 完工检查不合格时计划回到校准阶段并保留历史记录
- 逾期摘要按航标等级和超期时长聚合

## 快速开始

```bash
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `ADDR` 修改。

## API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/lighthouses` | 登记灯塔 |
| POST | `/lighthouses/{id}/components` | 登记透镜组件状态 |
| POST | `/plans` | 制定保养计划 |
| POST | `/plans/{id}/occupy` | 占用停灯窗口 |
| POST | `/plans/{id}/start` | 开始作业 |
| POST | `/plans/{id}/items/{type}/complete` | 完成当前步骤（check/clean/calibrate） |
| POST | `/plans/{id}/inspection` | 完工检查 |
| POST | `/plans/replace` | 高优先级替换普通计划 |
| GET | `/plans/{id}` | 查询单个计划 |
| GET | `/plans?lighthouse_id=xxx` | 按灯塔查询计划 |
| GET | `/plans/impacting` | 查询影响值守的计划 |
| GET | `/overdue-summary` | 逾期汇总 |

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## Docker 验证

项目提供 `Dockerfile` 和内容一致的 `benzhi.Dockerfile`。使用以下脚本可以按目标平台构建固定环境镜像，容器内不需要网络即可运行测试：

```bash
./build_docker.sh lighthouse-service:amd64 linux/amd64
./build_docker.sh lighthouse-service:arm64 linux/arm64
docker run --rm --network none lighthouse-service:amd64 go test ./...
```

交付环境使用 `build_benzhi_docker.sh`，Go 版本、`go.mod` 版本和 `GOTOOLCHAIN=local` 以 `BENZHI_README.md` 为准。

## 目录结构

```
.
├── cmd/server/           # 程序入口
├── internal/clock/       # 可注入时钟
├── internal/domain/      # 领域模型与业务规则
├── internal/store/       # 线程安全内存存储
├── internal/service/     # 应用服务层
├── internal/httpapi/     # HTTP JSON 接口
└── ...
```

## 说明

- 所有业务规则均集中在领域层与存储层，保证状态一致性。
- 替换操作在内存存储中具有原子性，不会出现部分修改。
- 逾期时长按秒计算，便于 JSON 传输。
