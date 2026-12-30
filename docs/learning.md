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

## 6. 能用的分类为什么不能删

用户 7 可以把午餐记到预设分类，也可以新建自己的「工作餐」。[服务层](../service/category.go)负责名称和类型校验，[仓储层](../repository/category.go)把归属条件写进查询和更新语句。

| 操作 | 判断范围 | 结果 |
| --- | --- | --- |
| 列表和记账 | 当前用户的分类或 `user_id IS NULL` 的预设分类 | 预设对所有用户可见 |
| 创建和改名 | 在可见分类中查找同名、同类型的记录，改名时排除自身 ID | 冲突返回 409。不同用户可分别创建「工作餐」 |
| 改名和删除 | 写入条件同时限定 `user_id` 和分类 `id` | 预设、其他用户的分类和不存在的分类统一返回 404 |

重名预查能给出明确提示。两个并发请求可能同时通过预查，最终由 [owner_category 唯一索引](database.md#关键索引)阻止同一用户写入重复分类。

**自测**　删除「工作餐」时，为什么第一次查询用 `First`，第二次用 `Limit(1).Find`？

<details>
<summary>查看推演</summary>

事务先用 `First` 找到并锁定用户自己的分类。查不到会返回 `gorm.ErrRecordNotFound`，应立即停止。接着按 `category_id` 查找任意一笔引用它的账单。`Find` 没有匹配结果时返回空切片和空错误，正好允许继续删除。找到一笔就足以返回 409，即使它在另一个账本。两次查询都可能因数据库故障返回错误，必须分别检查。

</details>

## 7. 搜索条件为什么要加括号

用户 7 在账本 21 搜索「工作餐」。[账单列表查询](../repository/bill.go)只在关键词去除首尾空白后仍有内容时关联分类表，核心条件如下。

```sql
WHERE books.user_id = ? AND books.id = ?
  AND (bills.remark LIKE ? ESCAPE '!' OR categories.name LIKE ? ESCAPE '!')
```

**自测**　如果去掉括号，用户 8 恰好也有「工作餐」分类，会发生什么？

<details>
<summary>查看推演</summary>

SQL 中 `AND` 的优先级高于 `OR`。去掉括号后，只要分类名匹配，整条条件就可能成立，绕过前面的用户和账本限制。括号让两个匹配分支都受归属条件约束。筛选完成后，`Count` 和当页查询共用这些条件，避免总数和明细不一致。

</details>

参数绑定将输入作为值传入，但 `LIKE` 仍将 `%` 视为任意长度的字符串，将 `_` 视为一个字符。指定 `ESCAPE '!'` 后，原文 `50%_!` 转成 `50!%!_!!`，再在两端加 `%` 实现包含匹配。可对照 [HTTP 请求示例](api.md#搜索特殊字符)区分 URL 编码和 SQL 转义。

## 复现实验

在项目根目录运行下列测试，无需 MySQL。

```powershell
go test -count=1 -v -run 'TestUnauthenticated$' ./router
go test -count=1 -v -run 'TestNormalizeNickname|TestCategoryWrites|TestCategoryNameQuery' ./service ./handler ./repository
go test -count=1 -v -run 'TestBillListQuery|TestBillPageQueries|TestListBills' ./handler ./repository ./service
go test -count=1 -v -run 'TestTrendStatistics|TestMonthlyStatistics|TestCategoryStatistics' ./handler ./service
```

事务回滚、并发删除和跨页排序请用[独立 MySQL 测试环境](../README.md#独立-mysql-集成测试)复现。检查 `TestAuth`、`TestBookIsolation`、`TestBillAmountSortAcrossPages`、`TestUpdateNicknameIsolation` 和 `TestCategoryWriteIsolation` 是否实际执行。关键词的 SQL 结构由 `TestBillPageQueries` 检查，特殊字符的实际匹配结果可按[浏览器验收步骤](../web/README.md#联调验收)核对。

下一次练习可以从[批量操作](roadmap.md#v11-数据看板与批量管理)开始。先写出测试预期，再决定事务边界。若三个 ID 中有一个重复、一个属于他人，应该如何校验？怎样验证失败时没有任何账单被改动？
