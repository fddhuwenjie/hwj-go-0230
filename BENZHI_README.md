# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0135`
- 项目名称：测序文库构建与质控流转
- 项目说明：测序文库构建与质控流转单进程 Go HTTP JSON 服务

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

评测镜像使用仓库内固定的 `benzhi.Dockerfile`，并通过 `build_benzhi_docker.sh` 构建：

```bash
./build_benzhi_docker.sh hwj-gowork-0135:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0135:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0135:benzhi-amd64 bash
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

# 测序文库构建与质控流转服务

## 项目简介

本项目实现一个可在单机和容器环境独立运行的测序文库构建与质控流转服务。系统管理核酸样本、文库管、接头批次、扩增仪运行、质检结果等核心领域对象，并支持提取批次、板孔位置、归一化方案、混合池配方、失败重做任务、上机交接记录等业务实体。所有数据持久化到本地 SQLite 文件，进程重启后可完全恢复业务状态。

## 功能特性

- 核心流程：核酸样本稀释 → 接头连接 → 扩增仪运行 → 文库纯化 → 浓度质检 → 混合池制备 → 测序上机登记
- 三条流程：日常作业、异常处置、复核归档，共享数据且相互制约
- 领域状态机、跨实体复合规则、乐观锁版本控制、幂等提交、批量操作部分失败
- 可持久化后台任务重试、结构化审计追踪、分页过滤排序
- 派生查询：质检浓度不足但已进入混合池的文库记录及来源样本；接头批次重复用于同池的次数及扩增仪运行批次
- 同库 JSON API 服务，支持前端页面（根路径直接展示）
- 优雅关闭、结构化日志、context 传播

## 环境要求

- Go 工具链 go1.26.5（通过 `GOTOOLCHAIN=local` 固定）
- go.mod 中语言版本固定为 go 1.21
- 无外部网络服务、无外置数据库、无消息队列

## 构建与运行

### 本地运行

```bash
# 设置环境变量
PORT=8080
DB_PATH=./seqflow.db

# 编译并运行
go build -o bin/server ./cmd/server
./bin/server
```

服务启动后，访问 http://localhost:8080 查看前端页面，/healthz 提供健康检查。

### 测试

```bash
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
```

### Docker 构建（linux/amd64、linux/arm64）

仓库已包含 `Dockerfile`、`.dockerignore` 和 `build_docker.sh`，可直接构建多架构镜像。

```bash
# 构建 amd64
./build_docker.sh amd64

# 构建 arm64
./build_docker.sh arm64
```

容器内使用 Go toolchain go1.26.5，并设置 `GOTOOLCHAIN=local`。

## 配置

服务从环境变量读取配置：

- `PORT`：HTTP 监听端口，默认 8080
- `DB_PATH`：SQLite 数据库文件路径，默认 ./seqflow.db

## 业务规则

1. 同一混合池文库必须使用不同接头
2. 扩增仪运行必须校验温度曲线
3. 质检浓度低于阈值禁止混合
4. 核酸样本必须记录降解程度
5. 状态机非法转换返回领域错误
6. 版本冲突（乐观锁）返回 409
7. 幂等键基于业务动作和目标对象作用域
8. 批量操作支持部分失败，逐项返回结果
9. 原子批次接口全部成功或全部回滚
10. 后台任务重试有上限退避，永久错误立即终止

## API 概览

所有 API 位于 `/api/v1` 下，统一 JSON 响应，错误格式：

```json
{
  "code": "ERROR_CODE",
  "message": "错误描述",
  "details": {}
}
```

详见 `docs/API.md`。

## 数据库

使用 SQLite 文件持久化，默认路径为 `./seqflow.db`。初始化时自动创建表、索引和约束。关闭进程后，使用同一数据库文件重新启动即可恢复所有数据。

## 目录结构

```
.
├── cmd/server/          # 服务入口
├── internal/
│   ├── config/          # 配置
│   ├── domain/          # 领域模型、状态机、业务规则
│   ├── service/         # 服务编排、事务管理、后台任务
│   ├── repository/      # 仓储接口与 SQLite 实现
│   ├── http/            # HTTP 处理器、中间件、路由
│   ├── background/      # 后台任务 worker
│   ├── audit/           # 审计日志
│   ├── logging/         # 结构化日志
│   └── timeutil/        # 时间工具
├── docs/                # 文档
├── web/                 # 前端静态资源（HTML/CSS/JS）
├── go.mod
└── README.md
```
