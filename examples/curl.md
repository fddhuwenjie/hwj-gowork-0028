# curl 示例

先登记灯塔并创建计划：

```bash
curl -sS -X POST http://127.0.0.1:8080/lighthouses -H 'Content-Type: application/json' -d '{"name":"东岬灯塔","level":1,"maintenance_interval_days":30}'
curl -sS -X POST http://127.0.0.1:8080/plans -H 'Content-Type: application/json' -d '{"lighthouse_id":"lh-1","priority":"normal","due_date":"2026-08-20T08:00:00Z"}'
```

占用窗口并依次完成作业：

```bash
curl -sS -X POST http://127.0.0.1:8080/plans/plan-2/occupy -H 'Content-Type: application/json' -d '{"start":"2026-08-18T01:00:00Z","end":"2026-08-18T03:00:00Z"}'
curl -sS -X POST http://127.0.0.1:8080/plans/plan-2/start
curl -sS -X POST http://127.0.0.1:8080/plans/plan-2/items/check/complete
curl -sS -X POST http://127.0.0.1:8080/plans/plan-2/items/clean/complete
curl -sS -X POST http://127.0.0.1:8080/plans/plan-2/items/calibrate/complete
curl -sS -X POST http://127.0.0.1:8080/plans/plan-2/inspection -H 'Content-Type: application/json' -d '{"result":"pass","note":"复核通过"}'
```

查询计划和逾期摘要：

```bash
curl -sS 'http://127.0.0.1:8080/plans?lighthouse_id=lh-1'
curl -sS http://127.0.0.1:8080/overdue-summary
```
