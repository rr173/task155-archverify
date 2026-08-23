# Fix: confirm 复核命中必须阻止发布

## 根因

`internal/verify/classifier.go` 的 `Classify` 把三种复核决策一视同仁：
`confirm`/`dismiss`/`escalate` 都被当作"已消解、不再阻塞"。
但依据 `reviewer.go:8` 与 `model.go:56` 的语义：

- `confirm` = 确认敏感 → 应**禁止发布**
- `dismiss` = 误报 → 应**消解**（允许发布）
- `escalate` = 升级禁止 → 应**禁止发布**

因此人工复核 `confirm` 一个敏感命中后，`Classify` 反而把它从待复核集合里移除，
结论从 `review` 变成 `publish`，发布门禁放行 → 文档被发布（bug）。
`escalate` 同样被静默消解，已升级为禁止的文档也能发布。

发布门禁本身（`service.go:194` `if concl.Conclusion != ConclusionPublish { return ErrForbidden }`）
逻辑正确，只是被错误的 `Classify` 输出误导；修好 `Classify` 后门禁自然生效。

## 修复方案

### 1. `internal/verify/classifier.go`（核心修复：结论分类）

重写复核决策聚合，遵循"最新决策胜出"语义：

- 逐条遍历 `reviews`（`ListReviews` 已按 `created_at ASC` 返回），后写覆盖前写，
  得到每个命中的**最终决策**。
- 命中分类：
  - `exception` 来源 → 计入 `forbidden`（不变）。
  - `manual` 来源 + 无复核 → 计入 `pending`（待复核，不变）。
  - `manual` 来源 + 最终决策 `confirm`/`escalate` → 计入 `forbidden`（**确认风险/升级禁止 → 阻止发布**）。
  - `manual` 来源 + 最终决策 `dismiss` → 不计入任何集合（**误报 → 消解，允许发布**）。
- 结论优先级不变：`forbidden>0 → forbid`；`pending>0 → review`；否则 `publish`。
- `Reason` 文案微调为"存在禁止外泄项"以覆盖 exception 与 confirm/escalate 两类来源。

这样 `confirm`/`escalate` 命中必须经一次后续 `dismiss`（明确改判为误报）才能解除，
满足"直到风险被明确处理"。

### 2. `internal/review/reviewer.go`（支撑修复：决策时间戳）

`Decide` 当前不设 `CreatedAt`（零值），导致同命中的多条复核 `created_at` 相同，
`ORDER BY created_at ASC` 顺序不确定，"最新决策胜出"不可靠。
补 `CreatedAt: time.Now()`，使存储排序确定，"最后决策胜出"成立。

### 3. `internal/service/service.go`（一致性收口：命中已复核标记）

`ReviewHit` 当前仅在 `confirm`/`escalate` 时 `MarkHitReviewed(hitID, true)`，
漏掉 `dismiss`——源于同一个错误前提（confirm/escalate 才算"已复核"）。
改为三种决策都标记 `Reviewed=true`（命中确已被复核，无论结论）。
`Reviewed` 字段当前不参与任何决策路径（`Classify`/`CountHits`/统计均不读它），
此改动为语义一致性收口，不改变门禁行为。

发布门禁 `service.go:194` 不改逻辑——它已正确拒绝非 publish 结论，
修复 `Classify` 后即自动阻止 confirm 命中发布。

## 测试

### `internal/verify/classifier_test.go`（新增）
- `TestClassifyConfirmBlocks`：manual 命中 + `confirm` → `forbid`（直接复现 bug，修复前为 publish）。
- `TestClassifyEscalateBlocks`：manual 命中 + `escalate` → `forbid`。
- `TestClassifyConfirmThenDismissPublishes`：先 `confirm` 后 `dismiss`（最新决策胜出）→ `publish`（风险经明确改判处理）。
- `TestClassifyDismissThenConfirmForbids`：先 `dismiss` 后 `confirm` → `forbid`。
- 既有 `TestClassifyReviewThenResolve`（dismiss→publish）继续通过。

### `internal/service/service_test.go`（新增）
- `TestConfirmManualHitBlocksPublish`：提交带人工标记的文档 → 复核 confirm →
  `Publish` 返回错误（forbid），验证端到端门禁生效。

### `internal/review/reviewer_test.go`
- 既有 `TestDecide` 不受影响；可选补充断言 `CreatedAt` 非零。

## 验证

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 go test -mod=mod ./...
go build ./cmd/archverify
```
