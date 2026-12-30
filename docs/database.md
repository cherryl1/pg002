# 数据库设计

[项目首页](../README.md) · [接口约定](api.md) · [开发路线](roadmap.md)

一笔账单通过 `book_id` 归属于某个账本，通过 `category_id` 指向分类。要判断谁能看到这笔账，先查账本的所有者。预设分类可以由多个用户共用，无法据此确定账单归属。

## 用 Navicat 连接开发库

按[快速启动](../README.md#快速启动)启动开发库后，在 Navicat 新建 MySQL 连接。根据 [Compose 配置](../compose.yaml)，Windows 上的连接参数如下。

| 字段 | 填写内容 |
| --- | --- |
| 连接名 | 可自定义，例如 `pg002-dev` |
| 主机和端口 | `127.0.0.1` 和 `3307`。`db:3306` 供 Compose 网络内的 API 使用 |
| 用户名 | `pg002` |
| 密码 | 项目根目录 `.env` 中 `PG002_DB_PASSWORD=` 右侧的值。`PG002_ROOT_PASSWORD` 属于另一个账号 |
| 数据库 | 连接成功后打开 `pg002` |

点击「测试连接」。如果失败，先根据错误码确定检查哪一步。

| 错误 | 含义 | 检查方法 |
| --- | --- | --- |
| `2002 … (10061)` | 目标端口拒绝连接 | 确认端口为 3307，运行 `docker compose ps db` 检查开发库。未启动时执行 `docker compose up -d --wait db`，再用 `Test-NetConnection 127.0.0.1 -Port 3307` 测试 |
| `1045 Access denied for user 'pg002'@'172.20.0.1'` | 已连到 MySQL，账号认证失败 | 重新输入应用账号的密码。`using password: YES` 只表示客户端提交了密码。`@` 后是服务器看到的客户端地址，可能变化，Navicat 主机仍填 `127.0.0.1` |

已有数据卷时，仅修改 `.env` 不会同步修改库内密码。若仍报 1045，核对建库时设置的密码及该账号允许连接的来源。**不要用 `docker compose down -v` 排查登录问题，这会删除开发数据。**

连接后可运行以下语句核对当前数据库、匹配的 MySQL 账号和表名。若是全新库，先启动一次 Go API 完成建表。

```sql
USE pg002;
SELECT DATABASE(), CURRENT_USER(), USER();
SHOW TABLES;
```

## 表关系

下图描述正常业务数据的关系。基数表示应用层的约定，实际列约束以目标库的建表语句为准。

```mermaid
erDiagram
    users ||--o{ sessions : "登录会话"
    users ||--|{ books : "至少一个账本"
    users |o--o{ categories : "预设分类无所有者"
    books ||--o{ bills : "收录"
    categories ||--o{ bills : "归类"
```

## 字段与约束

| 表与模型 | 字段 | 含义和限制 |
| --- | --- | --- |
| [users](../model/user.go) | `id`、`email`、`nickname` | ID 为主键，邮箱非空且唯一。昵称列长度为 50，注册和改名时去除首尾空白后最多保留 20 个字符 |
| users | `password_hash`、`admin`、`disabled` | 密码以 bcrypt 哈希保存。登录和会话认证会检查禁用状态。当前未开放管理员操作接口 |
| [sessions](../model/session.go) | `token_hash`、`user_id`、`expires_at` | 令牌的 SHA-256 十六进制摘要为主键。每次登录生成新会话，同一用户可以同时有多条记录 |
| [books](../model/book.go) | `id`、`user_id`、`name`、`remark` | ID 为主键。同一用户下账本名唯一，服务层去除首尾空白后校验 1～100 个字符 |
| [categories](../model/category.go) | `id`、`user_id`、`name`、`type` | ID 为主键。`user_id IS NULL` 表示预设分类。模型声明 `CHECK (type IN (1, 2))` |
| [bills](../model/bill.go) | `id`、`book_id`、`category_id`、`type` | ID 为主键。服务层检查账本归属、分类可见性和收支类型是否一致 |
| bills | `amount`、`date`、`remark` | 金额为 `int64` 整数分，模型声明 `CHECK (amount > 0)`。日期存为 MySQL `DATE`，接口使用 `YYYY-MM-DD` |

`type=1` 表示收入，`type=2` 表示支出。两类金额均为正数。结余等于收入减支出，可以为负。[统计结果结构体](../model/statistics.go)只接收查询结果，不单独建表。

## 关键索引

| 表 | 索引列，按顺序排列 | 用途 |
| --- | --- | --- |
| users | `email` 唯一 | 按邮箱登录，防止并发注册产生重复账号 |
| sessions | `token_hash` 主键，`user_id` 和 `expires_at` 各有单列索引 | 查找当前会话、按用户撤销会话、按过期时间筛选 |
| books | `owner_book (user_id, name)` 唯一 | 限定用户内的账本名称 |
| categories | `owner_category (user_id, name, type)` 唯一 | 限定同一用户、同一收支类型下的自定义分类名称 |
| bills | `book_date (book_id, date)` | 按账本筛选日期范围、月度汇总 |
| bills | `book_amount (book_id, amount)` | 按账本筛选金额范围、按金额排序 |
| bills | `category_id` 单列索引 | 按分类定位账单 |

**预设分类的特殊情况**　MySQL 唯一索引允许出现多个 `NULL`。因此 `owner_category` 不能单独保证预设分类不重复。[初始化逻辑](../database/seed.go)按名称、类型和 `user_id IS NULL` 查找或创建 11 个预设分类。[分类集成测试](../router/category_test.go)覆盖连续两次初始化，未验证多个实例同时初始化的情况。

## 哪些规则由事务保证

| 操作 | 事务内的关键步骤 | 失败时的预期 |
| --- | --- | --- |
| [注册](../repository/user.go) | 插入用户，读取回填 ID，再创建默认账本 | 账本创建失败时用户也回滚 |
| [登录](../repository/user.go) | 锁定用户行，重新核对已验证的密码哈希和禁用状态，再插入会话 | 若校验期间发生改密或禁用，拒绝创建会话 |
| [修改密码](../repository/user.go) | 按用户 ID 和原密码哈希更新，再删除该用户的全部会话 | 删除会话失败时恢复原密码 |
| [删除账本](../repository/book.go) | 先锁用户行，再锁属于该用户的目标账本，检查剩余数量及是否有账单，最后删除 | 最后一个账本或非空账本返回 409 |
| [删除分类](../repository/category.go) | 锁定当前用户的目标分类，用 `LIMIT 1` 检查是否被账单引用，再按所有者和分类 ID 删除 | 预设或不可访问的分类返回 404，已有账单引用时返回 409 |

## 查询示例与核对方法

应用启动时，[main.go](../main.go) 调用 [AutoMigrate](../database/database.go) 迁移五个模型，然后初始化分类。已有数据库可能与当前模型存在差异。可在本机开发库运行以下只读语句核对，不要将测试连接指向开发库。

```sql
SHOW CREATE TABLE bills;
SHOW CREATE TABLE categories;
SHOW INDEX FROM bills;
```

以下示例查看一个账本在 2024 年 2 月的最近十笔支出。将 `7`、`21` 和日期换成开发库中有数据的用户、账本和月份。月度统计使用下月首日作为不包含的上界，列表 API 的 `end_date` 则包含当天。

```sql
EXPLAIN
SELECT b.id, b.date, b.amount, b.remark
FROM bills AS b
JOIN books AS bk ON bk.id = b.book_id
WHERE bk.user_id = 7 AND bk.id = 21
  AND b.type = 2
  AND b.date >= '2024-02-01' AND b.date < '2024-03-01'
ORDER BY b.date DESC, b.id DESC
LIMIT 10;
```

关注 `b` 所在行的 `key`、`rows` 和 `Extra`。`rows` 是估算值。把排序字段改为 `b.amount` 后再次比较，记录选中的索引和是否额外排序。这里只给出验证方法，没有预设实际执行计划或耗时。
