# HTTP API

服务默认监听 `:8080`，请求和响应均使用 JSON，时间字段采用 RFC 3339 格式。

## 灯塔与组件

- `POST /lighthouses`：登记灯塔，请求包含 `name`、`level` 和 `maintenance_interval_days`。
- `POST /lighthouses/{id}/components`：登记透镜组件，请求包含 `name`、`status` 和 `last_maintained_at`。

## 保养计划

- `POST /plans`：创建保养计划，请求包含 `lighthouse_id`、`priority` 和 `due_date`。
- `GET /plans/{id}`：查询单个计划。
- `GET /plans?lighthouse_id={id}`：按灯塔查询计划；省略参数时返回全部计划。
- `POST /plans/{id}/occupy`：占用停灯窗口，请求包含 `start` 和 `end`，结束时间必须晚于开始时间。
- `POST /plans/{id}/start`：开始已排程计划。
- `POST /plans/{id}/items/{type}/complete`：完成当前作业，`type` 依次为 `check`、`clean`、`calibrate`。
- `POST /plans/{id}/inspection`：提交完工检查，请求结果只能为 `pass` 或 `reject`。
- `POST /plans/replace`：用草稿状态的高优先级故障计划替换尚未开始的普通计划。

## 汇总查询

- `GET /plans/impacting`：查询当前影响值守的计划。
- `GET /overdue-summary`：按航标等级汇总逾期数量、总超期秒数和最大超期秒数。

业务冲突返回 `409`，请求格式错误返回 `400`，资源不存在返回 `404`。
