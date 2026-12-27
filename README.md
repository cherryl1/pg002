# pg002 个人记账练习项目

后端使用 Go、Gin、GORM 和 MySQL 8.4，已实现用户认证、账本管理、分类查询和账单增删改查。Docker 开发环境包含 MySQL 和 Go API，前端单独运行。

## 使用 Docker 启动开发环境

启动 Docker Desktop，在项目根目录打开终端。首次在新电脑上使用时，将 `.env.example` 复制为 `.env`，给 `PG002_DB_PASSWORD` 和 `PG002_ROOT_PASSWORD` 分别填写不同的随机密码。建议使用随机十六进制字符串。已有 `.env` 时请保留原文件，切勿提交密码。

```powershell
docker compose up -d --build --wait
docker compose ps
Invoke-RestMethod http://127.0.0.1:8080/healthz
```

看到两个服务均为 `healthy`，并且接口返回 `status` 为 `ok`，说明后端已启动。首次启动会自动建表并添加预设分类。修改 Go 代码后重新运行上面的启动命令。遇到启动问题可用 `docker compose logs --tail 80 api db` 查看日志。

| 访问位置 | 地址 | 用法 |
|---|---|---|
| 容器内的 Go 服务 | `db:3306` | Compose 自动注入 `MYSQL_DSN` |
| 本机数据库客户端 | `127.0.0.1:3307` | 数据库和用户名均为 `pg002`，密码见 `.env` 中的 `PG002_DB_PASSWORD` |
| 本机浏览器或前端 | `http://127.0.0.1:8080` | 健康检查路径为 `/healthz`，业务接口前缀为 `/api/v1` |

执行 `docker compose down` 可停止并移除容器，开发库保留在本机的 `pg002-dev_mysql-data` 命名卷。不要加 `-v`，那会删除开发数据。不同电脑的数据独立，旧服务器数据不会自动导入。MySQL 首次初始化后，单改 `.env` 不会修改库内密码。

## 只运行数据库，在本机调试 Go

如已启动容器版 API，先执行 `docker compose stop api` 释放 8080 端口。本机 `go run .` 读取当前终端的环境变量。以下 PowerShell 命令适用于上述未加引号的十六进制密码。

```powershell
docker compose up -d --wait db
$dbPassword = (Get-Content .env | Where-Object { $_ -match '^PG002_DB_PASSWORD=' }) -replace '^PG002_DB_PASSWORD=', ''
if (-not $dbPassword) { throw '请检查 .env 中的 PG002_DB_PASSWORD' }
$env:MYSQL_DSN = "pg002:${dbPassword}@tcp(127.0.0.1:3307)/pg002?charset=utf8mb4&parseTime=true&loc=Local"
go run .
```

## 运行独立的集成测试

```powershell
docker compose -f compose.test.yaml up --exit-code-from tests
docker compose -f compose.test.yaml down
```

测试项目 `pg002-test` 使用独立的 `PG002_TEST_DSN` 和临时库 `pg002test`。测试库随容器停止而清空。请勿将测试连接指向开发库。

## 练习 2　邮箱注册

先读 main.go，查看 config 和 database 如何初始化，以及用户模块如何组装。再沿着请求经过的各层补全 TODO。

| 文件 | 练习 |
| --- | --- |
| router/router.go | 注册 POST /api/v1/register |
| handler/user_dto.go、dto/error.go | 设计输入、输出和公共错误格式 |
| handler/user.go | 绑定请求、校验参数、返回响应 |
| service/user.go | 处理注册规则和事务 |
| repository/user.go | 用 GORM 访问用户表 |

可以先验证一次正常注册，再测试重复邮箱、无效输入和默认账本创建失败时的回滚。

## 练习 3　完成一次记账

每次只做一个操作，按 repository、service、handler、router 的顺序打通并测试。middleware/ 留给登录校验。

- [ ] 登录、退出、修改密码。退出后旧会话不能继续访问账本。
- [ ] 创建、切换、重命名和删除空账本。用两个用户验证相互不能读写。
- [ ] 准备预设分类，完成账单增删改查，检查收支类型与分类是否一致。
- [ ] 在 web/ 自行创建页面，先做到能在浏览器记一笔、刷新后查到、修改后金额正确。

## 练习 4　PC 端工作区

先完成账单页和概览页。账本、分类可以先用弹窗管理。

- [ ] 账单表格支持日期、分类、金额、收支和关键词组合筛选，切换排序后分页稳定。
- [ ] 导出 CSV，检查导出内容覆盖所有符合筛选条件的页。
- [ ] 批量改分类或删除，选中其他用户的账单时整批拒绝。
- [ ] 月度概览展示收入、支出、结余和笔数，再画趋势图与分类占比图。
- [ ] 增加自定义分类，确认不会影响其他用户的分类列表。

完成以上内容后再考虑管理后台、访客体验、性能测试和部署。微信、资产负债、资金账户和二级分类暂不纳入范围。
