# INV-001 SSE 开始后不重试上游

状态为 `proposed`。

## 规则

代理向客户端写出首段 SSE 数据后，如果上游响应中断，代理终止本次流。客户端收到部分数据后会遇到读取错误。代理不会重试上游请求。

## 守卫与证据

| 检查 | 验证入口 | 覆盖范围 |
| --- | --- | --- |
| 流内中断 | [`TestNoRetryAfterStreamingBytes`](../../internal/proxy/limiter_test.go)，由 `make test` 执行 | 模拟上游发出部分数据后中断，断言只调用一次上游并计入一次失败。 |
| 流式交付 | [`TestSSEFlushesBeforeUpstreamCompletes`](../../internal/proxy/handler_test.go)，由 `make test` 执行 | 断言客户端在上游结束前收到首段数据。 |

锁定前需确认 CI 门禁与观察期。 [推进条件](README.md)
