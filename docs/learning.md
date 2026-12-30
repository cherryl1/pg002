# 从一笔账单读懂 Go 后端

[项目首页](../README.md) · [开发路线](roadmap.md) · [数据库设计](database.md) · [接口示例](api.md#首次记账示例)

用同一个例子串起下面的练习。用户 7 选择自己的账本 21，在 2024 年 2 月 29 日记了一笔 12.50 元的午餐支出。编号只用于推演，实际请求应从接口读取 ID。

## 1. 请求中的用户 ID 从哪里来

先看 [main.go](../main.go) 如何组装依赖，再从 [POST /bills 的路由](../router/router.go)追踪请求。

| 位置 | 追踪的值 | 要回答的问题 |
| --- | --- | --- |
| [middleware.Auth](../middleware/auth.go) | Cookie 中的 `session` | 如何找到用户，查不到时为什么停止处理？ |
| [BillHandler.Create](../handler/bill.go) | `currentUser(c)` 和 `BillRequest` | 为什么请求只需传账本和分类等业务字段？ |
| [BillService.prepareBill](../service/bill.go) | `userID`、`book_id`、`category_id` | 账本归属、分类归属和收支类型分别在哪里检查？ |
| [BillRepo.Create](../repository/bill.go) | `model.Bill` | 数据写入后，为什么返回值有新账单的 ID？ |

**自测**　如果用户 7 提交了 `user_id=8` 和用户 8 的账本编号，能写进去吗？

<details>
<summary>查看推演</summary>

`BillRequest` 没有用户 ID 字段。处理器从已认证的上下文取得用户 7，服务层按用户 7 和目标账本编号核对归属。目标账本不可访问时返回 404，不会执行插入。单独校验账本编号是否存在不足以实现隔离。

</details>

## 2. 退出和改密为什么影响不同设备

读 [UserService](../service/user.go) 和 [UserRepo](../repository/user.go)，跟踪 `Login`、`Authenticate`、`Logout` 和 `UpdatePasswordAndRevokeSessions`。

| 操作 | 电脑会话 | 手机会话 | 依据 |
| --- | --- | --- | --- |
| 同一账号在两端分别登录 | 有效 | 有效 | 每次登录独立生成令牌 |
| 电脑退出 | 失效 | 有效 | 按当前令牌摘要删除一条记录 |
| 电脑重新登录后成功改密 | 失效 | 失效 | 按用户 ID 删除全部会话 |

**自测**　密码更新成功后，如果删除会话的 SQL 失败，会留下新密码吗？

<details>
<summary>查看推演</summary>

两个写入步骤在同一个事务里使用 `tx`。删除出错时，事务回调返回错误，密码更新也会回滚。[TestAuth](../router/auth_test.go) 注入删除失败，检查密码哈希仍是旧值、手机会话仍可访问。它还模拟默认账本插入失败，验证注册事务一起回滚。

</details>

## 3. 为什么删除账本要先锁用户行

假设用户 7 只有两个空账本 A 和 B。两个请求各删除一个账本。如果只锁各自的目标账本，两次计数都有可能看到 2。

[BookRepo.Delete](../repository/book.go) 先用 `FOR UPDATE` 锁定同一条用户记录，再检查目标账本。

| 时刻 | 请求一 | 请求二 |
| --- | --- | --- |
| 1 | 取得用户 7 的行锁 | 等待同一行锁 |
| 2 | 计数为 2，确认 A 为空，删除并提交 | 等待 |
| 3 | 返回 204 | 取得锁，计数为 1，拒绝删除 B，返回 409 |

先后顺序可以互换。[TestBookIsolation](../router/book_test.go) 用两个 goroutine 和 channel 同时发起请求，断言一个 204、一个 409，最后只剩一个账本。

**自测**　换成 `sync.Mutex` 后，两个请求一定会互斥吗？

<details>
<summary>查看推演</summary>

只有使用同一把锁的 goroutine 才会互斥。当前 `main.go` 在启动时创建服务对象，多个请求可以共享它。每次请求内部各建一把锁无法互斥，多个服务进程也不会共享进程内的锁。数据库行锁让连接到同一数据库、遵循相同加锁顺序的请求按用户协调。

</details>

## 4. 分页时先算偏移量还是先计数

[BillRepo.ListByBookID](../repository/bill.go) 用 `(page - 1) * page_size` 算偏移量。总数用于判断是否还需要查询这一页，并告诉前端有多少匹配记录。

假设筛选后有 35 条账单，每页 10 条。

| 页码 | OFFSET | 预期返回条数 | 列表仓储方法执行的查询 |
| --- | --- | --- | --- |
| 4 | 30 | 5 | 统计总数，再查询当页 |
| 5 | 40 | 0 | 仅统计总数，仍返回 `total=35` |

再看三个边界情况。

- **零条记录**。`total=0` 可能表示合法空结果，也可能表示账本不存在或不可访问。服务层额外检查归属，分别返回空列表或 404。
- **金额相同**。按金额降序时再按 ID 降序，保证数据集不变时顺序确定。翻页期间发生写入时，偏移分页仍可能重复或漏读。
- **零值筛选**。金额上限使用 `*int64`，可区分未传上限和明确传 `max_amount=0`。账单金额必须为正，因此后者不会匹配任何账单。

[TestBillPageQueries](../repository/bill_test.go) 使用 GORM DryRun 检查生成的 SQL。[TestBillAmountSortAcrossPages](../router/bill_test.go) 则在 MySQL 中验证同金额账单跨页的真实顺序。

## 5. 月末和空日期如何处理

月度统计使用 `date >= '2024-02-01' AND date < '2024-03-01'`。只需要计算下月首日，就能包含闰日并排除 3 月 1 日。

- [仓储层](../repository/bill.go)按收入、支出条件聚合。`COALESCE` 把空集合的求和结果转为 0。
- [服务层](../service/bill.go)按日历顺序生成时间点，从 map 中取对应聚合值。没有记录的日期使用零值。
- 若整月只有示例中的午餐，月度结余为 `-1250` 分。按日趋势应有 29 项，前 28 项收支均为 0，最后一天支出 1250 分。

## 复现实验

在项目根目录运行下列测试，无需 MySQL。

```powershell
go test -count=1 -v -run 'TestUnauthenticated$' ./router
go test -count=1 -v -run 'TestBillListQuery|TestBillPageQueries|TestListBills' ./handler ./repository ./service
go test -count=1 -v -run 'TestTrendStatistics|TestMonthlyStatistics|TestCategoryStatistics' ./handler ./service
```

事务回滚、并发删除和跨页排序请用[独立 MySQL 测试环境](../README.md#独立-mysql-集成测试)复现。检查输出中的 `TestAuth`、`TestBookIsolation` 和 `TestBillAmountSortAcrossPages` 是否实际执行。

下一次练习可以从[批量操作](roadmap.md#v11-数据看板与批量管理)开始。先写出测试预期，再决定事务边界。若三个 ID 中有一个重复、一个属于他人，应该如何校验？怎样验证失败时没有任何账单被改动？
