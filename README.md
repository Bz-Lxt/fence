# fence

栅栏世代计数。Advance 进入下一世代，Issue 发当前世代令牌，Check 拒绝过期或未来令牌。

```go
r := fence.New()
tok := r.Issue()
r.Advance()
_ = r.Check(tok)
```

演示命令：

```bash
go run ./cmd/fence
```
