# 金融账户账务系统

这是一个 Go + React 的单仓库金融账户账务系统骨架，覆盖账户、余额、交易流水、复式记账分录、JWT/RBAC、风控规则、审计日志和管理台。

## 技术栈

- 后端：Go 1.22、Gin、GORM、JWT、MySQL、Redis
- 前端：Vite、React、TypeScript、lucide-react
- 部署：Docker Compose，包含 MySQL 8、Redis 7、后端、前端

## 快速启动

```bash
docker-compose up --build
```

启动后访问：

- 管理台：http://localhost:5173
- 后端健康检查：http://localhost:8080/healthz
- API 摘要：http://localhost:8080/swagger

默认管理员：

- 邮箱：`admin@example.com`
- 密码：`Admin@123456`

## Railway 外部数据库配置

如果后端部署到 Railway 或本地连接你已经创建的 Railway 服务，可以参考 `.env.railway.example`：

```bash
PORT=<Railway 自动注入，无需手动配置>
MYSQL_HOST=reseau.proxy.rlwy.net
MYSQL_PORT=44325
MYSQL_USER=<Railway MySQL 用户名>
MYSQL_PASSWORD=<Railway MySQL 密码>
MYSQL_DATABASE=<Railway MySQL 数据库名>
REDIS_ADDR=thomas.proxy.rlwy.net:26533
REDIS_USERNAME=default
REDIS_PASSWORD=<Railway Redis 密码，没有则留空>
```

Railway 的用户名、密码、数据库名通常在对应 MySQL/Redis 服务的 Variables 或 Connect 页面里复制。后端启动时会自动建表并初始化管理员。

如果本地已经完成过建表，可以在 `.env` 里设置：

```bash
AUTO_MIGRATE=false
```

这样后端启动会跳过远程 MySQL 的结构校验，速度会快很多。首次部署或换新库时保持 `AUTO_MIGRATE=true`。

写入演示数据：

```bash
cd backend
go run ./cmd/seed-demo
```

演示数据包含客户、账户、余额、交易流水、复式分录、风控规则、审计日志和对账任务。该命令可重复执行，不会反复插入同一批演示交易。

如果本机到 Railway MySQL TCP Proxy 不稳定，也可以在 Railway 的 MySQL shell 里执行：

```sql
SOURCE /path/to/backend/migrations/demo_data.sql;
```

或者打开 [backend/migrations/demo_data.sql](/Users/tulei/code/ai/financial-system/backend/migrations/demo_data.sql)，把内容粘贴到 MySQL shell 执行。

手动连接 MySQL 时需要把数据库名放到最后，或进入后执行 `USE railway;`：

```bash
mysql -h reseau.proxy.rlwy.net -P 44325 -u root -p railway --default-character-set=utf8mb4
```

## 核心业务

- 金额统一使用最小货币单位的 `int64`，币种使用 ISO 4217 三位码。
- 资金类操作入口集中在 `AccountingService`，余额更新、交易流水和复式分录在同一个 MySQL 事务内完成。
- 入金、出金、转账接口要求 `Idempotency-Key` 请求头，Redis 用于短期幂等锁。
- 风控 v1 支持单笔限额和账户黑名单，拦截记录会写入审计日志。
- 管理台支持客户开户、账户开户、入金、出金、转账、冻结、解冻、流水查询、分录查询、风控规则和审计日志。

## API 示例

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"Admin@123456"}'
```

资金类接口示例：

```bash
curl -X POST http://localhost:8080/api/v1/funds/deposit \
  -H 'Authorization: Bearer <token>' \
  -H 'Idempotency-Key: demo-001' \
  -H 'Content-Type: application/json' \
  -d '{"account_id":1,"amount":10000,"currency":"CNY","reason":"初始化入金"}'
```

## 代码结构

```text
backend/
  cmd/server              后端入口
  internal/api            路由、控制器、中间件
  internal/domain         领域模型
  internal/repository     数据库、事务、种子数据
  internal/service        认证、账务、风控、审计、后台服务
  internal/pkg            通用错误、响应、安全、幂等
frontend/
  src/api                 API 客户端和类型
  src/main.tsx            管理台页面
  src/styles              样式
```

## 后续建议

- 将 `AutoMigrate` 替换为版本化迁移工具，例如 golang-migrate。
- 引入真实外部支付渠道适配层，出入金改为状态机 + 回调确认。
- 为账务服务增加基于测试容器的 MySQL/Redis 集成测试。

## Vercel 前端部署

Vercel 配置位于仓库根目录的 `vercel.json`，用于构建 `frontend` 静态管理台。Go 后端是长驻 HTTP 服务，不适合直接作为当前结构部署到 Vercel；建议部署到 Railway，然后在 Vercel 项目环境变量中设置：

```bash
VITE_API_BASE=https://你的后端公网域名
```
