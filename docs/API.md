# API 接口说明

基础路径：`/api/v1`

所有请求和响应均为 JSON 格式。

## 通用约定

- 列表查询支持 `limit`（默认 20，最大 100）和 `offset`（默认 0）
- 过滤条件通过查询参数传递，例如 `status=DRAFT`
- 稳定排序：列表按 `created_at DESC, id ASC` 排序，特定查询有额外排序字段
- 幂等键放在请求头 `Idempotency-Key`，用于创建或状态变更操作

## 健康检查

`GET /healthz`：服务健康状态，返回 200 和 `{"status":"ok"}`

## 核酸样本

- `POST /api/v1/samples`：创建样本
- `GET /api/v1/samples/{id}`：获取样本详情
- `GET /api/v1/samples`：列表查询
- `POST /api/v1/samples/{id}/dilute`：核酸样本稀释
- `POST /api/v1/samples/{id}/cancel`：取消样本

## 文库管

- `POST /api/v1/libraries`：创建文库管
- `GET /api/v1/libraries/{id}`：获取详情
- `GET /api/v1/libraries`：列表查询
- `POST /api/v1/libraries/{id}/adapter-ligation`：接头连接
- `POST /api/v1/libraries/{id}/run-amplification`：扩增仪运行
- `POST /api/v1/libraries/{id}/purify`：文库纯化
- `POST /api/v1/libraries/{id}/qc`：浓度质检
- `POST /api/v1/libraries/{id}/cancel`：取消文库

## 接头批次

- `POST /api/v1/adapters`：创建接头批次
- `GET /api/v1/adapters/{id}`：获取详情
- `GET /api/v1/adapters`：列表查询
- `POST /api/v1/adapters/{id}/cancel`：取消批次

## 扩增仪运行

- `POST /api/v1/runs`：创建扩增仪运行
- `GET /api/v1/runs/{id}`：获取详情
- `GET /api/v1/runs`：列表查询
- `POST /api/v1/runs/{id}/validate`：校验温度曲线
- `POST /api/v1/runs/{id}/cancel`：取消运行

## 质检结果

- `POST /api/v1/qc`：创建质检结果
- `GET /api/v1/qc/{id}`：获取详情
- `GET /api/v1/qc`：列表查询
- `POST /api/v1/qc/{id}/review`：复核质检

## 混合池

- `POST /api/v1/pools`：创建混合池
- `GET /api/v1/pools/{id}`：获取详情
- `GET /api/v1/pools`：列表查询
- `POST /api/v1/pools/{id}/add-library`：添加文库
- `POST /api/v1/pools/{id}/prepare`：混合池制备
- `POST /api/v1/pools/{id}/register-sequencing`：测序上机登记
- `POST /api/v1/pools/{id}/cancel`：取消池

## 派生查询

- `GET /api/v1/queries/low-qc-in-pools`：查找质检浓度不足但已进入混合池的文库及来源样本
- `GET /api/v1/queries/adapter-reuse`：查询各接头批次重复用于同池的次数及扩增仪运行批次

## 审计与后台任务

- `GET /api/v1/audit`：审计日志查询
- `GET /api/v1/background-tasks`：后台任务列表
- `POST /api/v1/background-tasks/{id}/retry`：手动重试后台任务

## 错误响应示例

```json
{
  "code": "STATE_TRANSITION_INVALID",
  "message": "当前状态不允许执行该操作",
  "details": {
    "current_status": "DRAFT",
    "expected_statuses": ["PENDING"]
  }
}
```
