# 轻账 API

[返回项目首页](../README.md) · [路由定义](../router/router.go) · [数据库设计](database.md) · [前端联调](../web/README.md)

下表省略业务接口前缀 `/api/v1`。按[快速启动](../README.md#快速启动)选择请求地址。

| 请求方式 | 业务接口前缀 |
| --- | --- |
| 本机调试 Go | `http://127.0.0.1:8081/api/v1` |
| Docker 运行 API | `http://127.0.0.1:8080/api/v1` |
| Vue 开发页面 | 相对路径 `/api/v1`，由 Vite 转发到所选后端 |

健康检查直接访问 Go 端口的 `GET /healthz`。未携带有效会话时，`GET /api/v1/me` 返回 401，页面据此显示登录入口。

除注册和登录外，业务请求都需要携带登录响应设置的 `session` Cookie，有效期为 24 小时。该 Cookie 设置了 `HttpOnly`，路径为 `/api/v1`。浏览器通过 `GET /me` 恢复登录状态。登录和后续请求使用同一个主机名，避免混用 `localhost` 和 `127.0.0.1`。

请求体使用 JSON。金额单位为分，`type=1` 表示收入，`type=2` 表示支出。日期格式为 `YYYY-MM-DD`。

## 首次记账示例

启动后端后，另开一个 PowerShell 终端，连续运行下方命令。使用 Docker 版 API 时，将第一行的端口改为 `8080`。每次执行会在开发库创建一个随机测试账号和一笔 12.50 元的支出。示例从接口读取账本与分类 ID，不依赖数据库初始编号。

```powershell
$base = 'http://127.0.0.1:8081/api/v1'
$json = 'application/json'
$credentials = @{
    email = "demo-$([guid]::NewGuid().ToString('N'))@example.com"
    password = [guid]::NewGuid().ToString('N')
}
$registration = $credentials + @{ nickname = 'Demo' }
Invoke-RestMethod -Method Post -Uri "$base/register" -ContentType $json -Body ($registration | ConvertTo-Json)
Invoke-RestMethod -Method Post -Uri "$base/login" -ContentType $json -Body ($credentials | ConvertTo-Json) -SessionVariable session

$books = Invoke-RestMethod -Uri "$base/books" -WebSession $session
$categories = Invoke-RestMethod -Uri "$base/categories" -WebSession $session
$bookId = $books[0].id
$expense = $categories | Where-Object { $_.type -eq 2 } | Select-Object -First 1
$bill = @{
    book_id = $bookId
    category_id = $expense.id
    type = 2
    amount = 1250
    date = '2024-02-29'
    remark = 'Lunch'
}
Invoke-RestMethod -Method Post -Uri "$base/bills" -WebSession $session -ContentType $json -Body ($bill | ConvertTo-Json)
Invoke-RestMethod -Uri "$base/books/$bookId/bills?keyword=Lunch" -WebSession $session
Invoke-RestMethod -Uri "$base/books/$bookId/statistics/monthly?month=2024-02" -WebSession $session
Invoke-RestMethod -Method Post -Uri "$base/logout" -WebSession $session
```

新账号的列表应返回 `total=1`，月度统计应返回 `income=0`、`expense=1250`、`balance=-1250`、`bill_count=1`。退出后再用同一会话访问 `GET /me` 应返回 401。

## 账号

| 方法 | 路径 | 请求体字段 | 成功响应 |
| --- | --- | --- | --- |
| POST | `/register` | `email`、`nickname`、`password` | 201，返回用户并创建默认账本，需另行登录 |
| POST | `/login` | `email`、`password` | 200，返回用户并设置 Cookie |
| GET | `/me` | 无 | 200，返回当前用户 |
| PATCH | `/me` | `nickname` | 204，仅更新当前用户昵称，保留登录状态 |
| POST | `/logout` | 无 | 204，退出当前设备 |
| PUT | `/password` | `old_password`、`new_password` | 204，撤销全部会话，需重新登录 |

用户响应包含 `id`、`email`、`nickname`。注册和修改昵称时去除首尾空白，保留 1～20 个 Unicode 码点。注册密码和新密码至少 8 个字符且不超过 72 字节。

修改昵称时向 `PATCH /api/v1/me` 提交 `{"nickname":"小樱"}`，无需传入用户 ID。重复提交同一有效昵称仍返回 204。成功后可调用 `GET /api/v1/me` 读取保存后的昵称。

## 账本与分类

| 方法 | 路径 | 请求体字段 | 成功响应 |
| --- | --- | --- | --- |
| GET | `/books` | 无 | 200，当前用户的账本数组 |
| POST | `/books` | `name`，可选 `remark` | 201，新账本 |
| PATCH | `/books/:id` | `name` | 204，重命名 |
| DELETE | `/books/:id` | 无 | 204，删除空账本，至少保留一个 |
| GET | `/categories` | 无 | 200，预设分类和当前用户的分类数组 |
| POST | `/categories` | `name`、`type` | 201，返回新建的自定义分类 |
| PATCH | `/categories/:id` | `name` | 204，仅修改分类名称，收支类型不变 |
| DELETE | `/categories/:id` | 无 | 204，删除未被账单使用的自定义分类 |

切换账本时由客户端选择账本 ID，后续请求使用该 ID。账本对象包含 `id`、`name`、`remark`。同一用户下账本名称不能重复，去除首尾空白后长度为 1～100 个字符。

分类对象包含 `id`、`name`、`type`、`user_id`。预设分类的 `user_id` 为 `null`，自定义分类的值为当前用户 ID。创建账单时按收支类型选择返回的分类 ID，不能假定 ID 从 1 连续递增。

例如，向 `POST /api/v1/categories` 提交 `{"name":"游戏","type":2}`，使用响应中的 ID 调用 `PATCH /api/v1/categories/:id` 并提交 `{"name":"娱乐"}`。所有者由登录会话确定。

- 名称去除首尾空白后须有 1～100 个 Unicode 码点。创建时类型为 1 或 2。无效参数返回 400。
- 同一收支类型内，名称与预设分类或当前用户其他分类重复时返回 409。不同用户的自定义分类可以同名。重复提交原名返回 204。
- 修改或删除预设分类、他人分类或不存在的分类均返回 404。自己的分类只要被任一账本的账单引用，删除就会返回 409。

## 账单

| 方法 | 路径 | 成功响应 |
| --- | --- | --- |
| GET | `/books/:id/bills` | 200，返回 `items`、`total`、`page`、`page_size` |
| POST | `/bills` | 201，返回新账单 |
| PUT | `/bills/:id` | 204，完整更新账单 |
| DELETE | `/bills/:id` | 204，删除单笔账单 |

创建与更新均需提交 `book_id`、`category_id`、`type`、`amount` 和 `date`。金额必须大于 0，分类必须与收支类型匹配。`remark` 可选，更新时省略会清空备注。

### 列表查询参数

| 参数 | 规则 |
| --- | --- |
| `page`、`page_size` | 页码从 1 开始，默认每页 10 条，范围 1～100 |
| `type`、`category_id` | 省略或传 0 表示该项不限 |
| `start_date`、`end_date` | 起止日期均包含在内，可单独指定一端 |
| `min_amount`、`max_amount` | 非负整数分，包含上下界 |
| `keyword` | 去除首尾空白后匹配备注或分类名称，`%`、`_` 和 `!` 按普通字符处理。空白关键词不启用搜索 |
| `sort`、`order` | 按 `date` 或 `amount` 排序，方向为 `asc` 或 `desc`。默认日期降序，相同值按 ID 同方向排序 |

### 查询示例

查询账本 21 在 2024 年 2 月金额不低于 10 元的支出，按金额从大到小取第一页。示例 ID 需替换为实际值。

```http
GET /api/v1/books/21/bills?type=2&start_date=2024-02-01&end_date=2024-02-29&min_amount=1000&sort=amount&order=desc&page=1&page_size=10
```

若上述条件只匹配一笔午餐支出，响应示例如下。

```json
{
  "items": [
    {
      "id": 42,
      "book_id": 21,
      "category_id": 3,
      "type": 2,
      "amount": 1250,
      "date": "2024-02-29",
      "remark": "Lunch"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10
}
```

对同一筛选条件请求第 2 页时，`items` 为 `[]`，`total` 仍为 1。账本存在但没有匹配记录时返回 200 和 `total=0`。账本不存在或无权访问时返回 404。

### 搜索特殊字符

搜索原文 `50%_!` 时，页面直接输入原文。手写 URL 时将 `%` 编码为 `%25`，以下请求与页面输入等价。

```http
GET /api/v1/books/21/bills?keyword=50%25_%21
```

服务端在当前用户的指定账本内搜索备注和分类名，`total` 统计所有匹配记录。客户端无须添加 SQL 通配符或转义符。

## 统计

`:id` 为账本 ID，三个接口均需传入 `month=YYYY-MM`。

| 方法 | 路径 | 成功响应 |
| --- | --- | --- |
| GET | `/books/:id/statistics/monthly` | 200，收入、支出、结余和笔数 |
| GET | `/books/:id/statistics/categories` | 200，按支出总额降序返回 `category_id`、`name`、`total`、`bill_count` |
| GET | `/books/:id/statistics/trend` | 200，按日期升序返回收支趋势数组 |

假设该月只有上例中的一笔支出，且分类 3 名为“餐饮美食”。三个接口按整月或指定趋势范围统计，均不继承明细页的筛选条件。

| 请求 | 响应示例 |
| --- | --- |
| `GET /books/21/statistics/monthly?month=2024-02` | `{"income":0,"expense":1250,"balance":-1250,"bill_count":1}` |
| `GET /books/21/statistics/categories?month=2024-02` | `[{"category_id":3,"name":"餐饮美食","total":1250,"bill_count":1}]` |

没有支出时分类汇总返回空数组。支出占比由客户端用分类 `total` 除以当月 `expense` 计算，支出为零时直接显示空状态。

### 收支趋势

登录后使用 `GET /api/v1/books/:id/statistics/trend?month=2024-02&range=6`。统计包含截止月份，省略 `range` 时默认查询近 6 个月。

| range | 分组方式 | 以 2024-02 为例 |
| --- | --- | --- |
| 0 | 按日 | 2024-02-01 至 2024-02-29，共 29 项 |
| 6 | 按月 | 2023-09 至 2024-02，共 6 项 |
| 12 | 按月 | 2023-03 至 2024-02，共 12 项 |

每项形如 `{"date":"2024-02","income":5000,"expense":425}`。没有账单的日期也会返回，收入和支出均为 0。参数无效返回 400，未登录返回 401，账本不存在或不属于当前用户返回 404。

在项目根目录运行 `go test -count=1 -run TrendStatistics ./service ./handler` 可单独验证时间范围、补零和 HTTP 参数。使用[独立 MySQL 集成测试](../README.md#独立-mysql-集成测试)验证聚合和账本隔离。

## 响应处理

- 204 没有响应体，客户端应跳过 JSON 解析。
- 400 表示参数或业务校验失败，401 表示登录失败或会话无效，404 表示目标资源不存在或不可访问，409 表示重名或删除条件冲突，500 表示服务端错误。
- 当前认证中间件使用 `error` 字段，业务处理器使用 `message` 字段。客户端展示错误时需兼容两种格式。
