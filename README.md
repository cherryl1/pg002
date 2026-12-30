# 轻账（QingZhang）

轻账是一个面向个人的多账本收支管理项目。用户可以按日期、金额和分类筛选账单，查看月度结余、支出构成和收支趋势。

**默认使用在线模式。** Vue 页面通过 Go API 读写 MySQL。登录页的「体验本地演示」使用浏览器中原有的本地数据，两种模式的账号和账单相互独立。

后端使用 Go、Gin、GORM 和 MySQL 8.4，前端使用 Vue 3、TypeScript、Vite 和 ECharts。

## 文档导航

| 想做什么 | 从这里开始 |
| --- | --- |
| 启动服务，写入第一笔账单 | [快速启动](#快速启动) · [PowerShell 记账示例](docs/api.md#首次记账示例) |
| 查请求参数和返回值 | [API 文档](docs/api.md) · [路由定义](router/router.go) |
| 查看数据关系和索引 | [数据库设计与查询示例](docs/database.md) |
| 运行页面，接入真实数据 | [前端演示与联调](web/README.md) |
| 选择下一项开发任务 | [开发路线与验收清单](docs/roadmap.md) |
| 复盘会话、事务、分页和统计 | [学习记录与可运行的测试](docs/learning.md) |

## 功能进度

| 模块 | Go API 已实现 | 页面行为 |
| --- | --- | --- |
| 账号 | 注册、登录、查询当前用户、修改昵称、退出、修改密码 | 刷新后恢复会话，改密后返回登录页 |
| 账本 | 注册时创建默认账本，支持新建、查询、重命名、删除空账本 | 按用户在当前标签页记住所选账本 |
| 分类 | 初始化和查询预设分类，新增、查询、重命名和删除自定义分类 | 预设只读，重名及非空删除时显示提示 |
| 账单 | 单笔增删改、组合筛选、分页、日期与金额排序 | 可搜索备注或分类名。批量操作和 CSV 导出仅在演示模式可用 |
| 看板 | 月度收支与结余、支出分类汇总、按日或按月统计趋势 | 按所选账本和月份显示图表、环比和最近五笔 |

## 快速启动

以下 PowerShell 命令从项目根目录执行。后端和前端可以独立运行。

### 启动 API 和 MySQL

启动 Docker Desktop，使用支持 `--wait` 的 Docker Compose。在新环境中先准备配置文件。

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
```

首次配置时，在 `.env` 中为 `PG002_DB_PASSWORD` 和 `PG002_ROOT_PASSWORD` 分别填写不同的随机密码。建议使用不带引号的随机十六进制字符串，方便兼容下方本机调试命令。保留已有配置，不要提交 `.env`。

```powershell
docker compose up -d --build --wait
docker compose ps
Invoke-RestMethod http://127.0.0.1:8080/healthz
```

两个服务应显示 `healthy`，健康检查返回 `{"status":"ok"}`。启动时 API 会自动迁移表结构并补充预设分类。要验证数据库读写，可按[首次记账示例](docs/api.md#首次记账示例)注册、登录并查询一笔新账单。

| 访问方 | 地址 | 说明 |
| --- | --- | --- |
| 本机 API 客户端 | `http://127.0.0.1:8080/api/v1` | 业务接口，8080 端口不提供 Vue 页面 |
| 本机数据库客户端 | `127.0.0.1:3307` | 库名和用户名均为 `pg002`，密码取自 `PG002_DB_PASSWORD` |
| Compose 内的 API | `db:3306` | Compose 自动注入 `MYSQL_DSN` |

- 修改 Go 代码后重新执行 `docker compose up -d --build --wait`。启动失败时用 `docker compose logs --tail 80 api db` 排查。
- `docker compose down` 停止并移除容器，开发数据保留在本机的 `pg002-dev_mysql-data` 卷。**加上 `-v` 会删除该卷和其中的数据。**
- 不同电脑的开发库相互独立。MySQL 初始化后，仅修改 `.env` 不会更改库内密码。

### 启动前端

安装 Node.js 22.12+ 或 24 和 pnpm，在项目根目录运行以下命令。

```powershell
Set-Location web
pnpm install --frozen-lockfile
pnpm dev --host 127.0.0.1
```

打开终端显示的地址（通常为 `http://127.0.0.1:5173/`）。Vite 默认代理到本机 8080 端口。切换后端端口、使用演示模式或排查旧接口 404 时，见[前端说明](web/README.md)。

### 在本机调试 Go

本机需具备 [go.mod](go.mod) 指定的 Go 1.26.5 或兼容的更新工具链。先按上文配置 `.env`。如已启动容器版 API，执行 `docker compose stop api` 释放 8080 端口。

```powershell
docker compose up -d --wait db
$dbPassword = (Get-Content .env | Where-Object { $_ -match '^PG002_DB_PASSWORD=' }) -replace '^PG002_DB_PASSWORD=', ''
if (-not $dbPassword) { throw '请检查 .env 中的 PG002_DB_PASSWORD' }
$env:MYSQL_DSN = "pg002:${dbPassword}@tcp(127.0.0.1:3307)/pg002?charset=utf8mb4&parseTime=true&loc=Local"
go run .
```

本机进程读取当前终端的环境变量，默认监听 `127.0.0.1:8080`，可通过 `PG002_ADDR` 调整。

## 后端设计

[main.go](main.go) 读取[配置](config/config.go)、[初始化数据库](database/database.go)并组装依赖。以新增账单为例，请求依次经过以下步骤。

1. [路由](router/router.go)匹配 `POST /api/v1/bills`，[认证中间件](middleware/auth.go)根据会话确定当前用户。
2. [Handler](handler/bill.go) 解析请求体，把当前用户 ID 和账单输入交给服务层。
3. [Service](service/bill.go) 校验金额、日期、账本归属与分类，构造允许写入的字段。
4. [Repository](repository/bill.go) 通过 GORM 写入 MySQL，处理器返回 201 和带有 ID 的账单。

| 设计问题 | 实现方式 |
| --- | --- |
| 登录和会话撤销 | bcrypt 保存密码哈希。HttpOnly Cookie 携带会话令牌，数据库只存令牌的 SHA-256 摘要。退出仅撤销当前会话，修改密码时在同一事务中撤销全部会话 |
| 注册失败回滚 | 创建用户与默认账本共用一个事务，任一步失败都回滚 |
| 并发删除账本 | 在事务中先锁定当前用户行，再锁定目标账本，检查剩余数量和账单。即使同时删除两个空账本，也必须保留至少一个 |
| 账单归属与分页 | 按当前用户和账本限定查询范围，计数和列表复用筛选条件。日期或金额相同时再按 ID 排序 |
| 统计 | MySQL 按日期范围聚合，服务层计算结余并为趋势中没有账单的日期补零 |

[数据模型](model) 包含 `users`、`sessions`、`books`、`categories` 和 `bills` 五张表。账单通过账本归属用户，预设分类的 `user_id` 为 `NULL`。金额使用整数分。账单表为账本与日期、账本与金额分别建立联合索引。

## 测试

### 本机检查

```powershell
go test -count=1 -v ./...
go vet ./...
```

未设置 `PG002_TEST_DSN` 时，依赖 MySQL 的路由集成测试会显示 `SKIP`，其余测试仍可运行。仅凭包级别的 `ok` 无法判断数据库场景是否执行。

### 独立 MySQL 集成测试

```powershell
docker compose -f compose.test.yaml up --exit-code-from tests
docker compose -f compose.test.yaml down
```

[测试配置](compose.test.yaml) 使用独立项目 `pg002-test` 和临时数据库 `pg002test`，自动注入 `PG002_TEST_DSN`。测试覆盖登录会话、账本并发删除、跨用户数据隔离和统计聚合等场景。查看第一条命令的测试输出和退出码，测试库随数据库容器停止而清空。**不要将测试连接指向开发库。**

## 下一步

下一阶段为在线账号补齐批量操作与跨页 CSV 导出。具体任务和验收条件见[开发路线](docs/roadmap.md)。
