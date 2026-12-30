# 轻账（QingZhang）

轻账是一个面向个人的多账本收支管理项目。用户可以按日期、金额和分类筛选账单，按备注或分类名搜索，并在看板查看月度结余、支出构成和收支趋势。

**默认使用在线模式。** Vue 页面通过 Go API 读写 MySQL。登录页的「体验本地演示」使用浏览器中原有的本地数据，两种模式的账号和账单相互独立。

后端使用 Go、Gin、GORM 和 MySQL 8.4，前端使用 Vue 3、TypeScript、Vite 和 ECharts。

## 文档导航

| 想做什么 | 从这里开始 |
| --- | --- |
| 启动服务，写入第一笔账单 | [快速启动](#快速启动) · [PowerShell 记账示例](docs/api.md#首次记账示例) |
| 查请求参数和返回值 | [API 文档](docs/api.md) · [路由定义](router/router.go) |
| 连接 MySQL，查看表和索引 | [Navicat 连接与排错](docs/database.md#用-navicat-连接开发库) · [数据库设计](docs/database.md) |
| 运行页面，接入真实数据 | [前端演示与联调](web/README.md) |
| 选择下一项开发任务 | [开发路线与验收清单](docs/roadmap.md) |
| 复盘会话、事务、分页、统计和关键词搜索 | [学习记录与可运行的测试](docs/learning.md) |

## 功能进度

| 模块 | Go API 已实现 | 页面行为 |
| --- | --- | --- |
| 账号 | 注册、登录、查询当前用户、修改昵称、退出、修改密码 | 刷新后恢复会话，改密后返回登录页 |
| 账本 | 注册时创建默认账本，支持新建、查询、重命名、删除空账本 | 按用户在当前标签页记住所选账本 |
| 分类 | 初始化和查询预设分类，新增、查询、重命名和删除自定义分类 | 预设只读，重名及非空删除时显示提示 |
| 账单 | 单笔增删改、组合筛选、分页、日期与金额排序 | 可搜索备注或分类名。批量操作和 CSV 导出仅在演示模式可用 |
| 看板 | 月度收支与结余、支出分类汇总、按日或按月统计趋势 | 按所选账本和月份显示图表、环比和最近五笔 |

## 快速启动

在 Windows 上启动 Docker Desktop，以下 PowerShell 命令都从项目根目录执行。选择一种方式启动，**浏览器统一打开 [http://127.0.0.1:5173/](http://127.0.0.1:5173/)**。

| 运行方式 | Vue 页面 | Go API | MySQL |
| --- | --- | --- | --- |
| [本机调试 Go](#本机调试-go) | 本机 5173 | 本机 8081 | 本机通过 `127.0.0.1:3307` 连接 |
| [用 Docker 运行后端](#用-docker-运行后端) | 本机 5173 | 容器映射到本机 8080 | API 通过 `db:3306` 连接，Navicat 仍用 3307 |

### 首次准备

使用支持 `--wait` 的 Docker Compose。保留已有的 `.env`，只有首次配置时才从模板复制。

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
```

在新建的 `.env` 中为 `PG002_DB_PASSWORD` 和 `PG002_ROOT_PASSWORD` 分别填写不同的随机密码。本机脚本按 `变量名=值` 读取，建议使用不带引号的随机十六进制字符串。不要提交 `.env`。

前端使用 Node.js 22.12+ 或 24 和 pnpm。首次运行或依赖变化后安装依赖。

```powershell
pnpm --dir web install --frozen-lockfile
```

### 本机调试 Go

需要 [go.mod](go.mod) 指定的 Go 1.26.5 或兼容的更新工具链。**终端一**启动 MySQL 和当前源码中的 Go 服务。

```powershell
docker compose up -d --wait db
$dbPassword = (Get-Content .env | Where-Object { $_ -match '^PG002_DB_PASSWORD=' }) -replace '^PG002_DB_PASSWORD=', ''
if (-not $dbPassword) { throw '请检查 .env 中的 PG002_DB_PASSWORD' }
$env:MYSQL_DSN = "pg002:${dbPassword}@tcp(127.0.0.1:3307)/pg002?charset=utf8mb4&parseTime=true&loc=Local"
$env:PG002_ADDR = "127.0.0.1:8081"
go run .
```

[Go 配置](config/config.go)从进程环境读取 `MYSQL_DSN`，不会自动加载 `.env`。未设置 `PG002_ADDR` 时默认监听 8080。这里显式指定 8081，避免与容器版 API 冲突。另开终端后需重新设置环境变量。

**终端二**检查 API 并启动前端。健康检查应返回 `status` 为 `ok`。

```powershell
Invoke-RestMethod http://127.0.0.1:8081/healthz
$env:PG002_API_TARGET = "http://127.0.0.1:8081"
.\web\start.cmd
```

使用期间保持两个终端打开，按 `Ctrl+C` 停止对应进程。修改 Go 代码后，在终端一重新运行 `go run .`。

也可在数据库已启动、5173 和 8081 空闲时，用 [start-dev.ps1](start-dev.ps1) 代替上面两个终端。运行 `.\start-dev.ps1` 会编译并启动 Go、检查健康状态，再启动 Vite。若系统限制运行脚本，使用上面的双终端方式即可。

### 用 Docker 运行后端

Compose 为 API 注入 `MYSQL_DSN`。在项目根目录启动后端和前端。

```powershell
docker compose up -d --build --wait
docker compose ps
Invoke-RestMethod http://127.0.0.1:8080/healthz
$env:PG002_API_TARGET = "http://127.0.0.1:8080"
.\web\start.cmd
```

两个容器应显示 `healthy`。修改 Go 代码后重新执行 `docker compose up -d --build --wait`。启动失败时运行 `docker compose logs --tail 80 api db`。

### 验证与停止

- API 启动时自动迁移表结构并补充预设分类。按[首次记账示例](docs/api.md#首次记账示例)验证读写，或按[浏览器验收步骤](web/README.md#联调验收)验证整个流程。
- 页面打不开、提示找不到 `node` 或接口返回 404 时，见[前端排错](web/README.md#排查连接问题)。数据库连接失败时，见[Navicat 排错](docs/database.md#用-navicat-连接开发库)。
- 先停止本机进程，再按需运行 `docker compose down`。开发数据保存在本机的 `pg002-dev_mysql-data` 卷中。**加上 `-v` 会删除该卷和其中的数据。**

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

[测试配置](compose.test.yaml) 使用独立项目 `pg002-test` 和临时数据库 `pg002test`，自动注入 `PG002_TEST_DSN`。测试覆盖登录会话、账本并发删除、跨用户数据隔离和统计聚合等场景。查看第一条命令的测试输出和退出码，测试结束后看到 `pg002-test-db-1` 停止属于正常现象，临时数据随之清空。开发库由 `docker compose up -d --wait db` 单独启动。**不要将测试连接指向开发库。**

## 下一步

下一阶段为在线账号补齐批量操作与跨页 CSV 导出。具体任务和验收条件见[开发路线](docs/roadmap.md)。
