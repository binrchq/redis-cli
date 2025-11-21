# Redis CLI 使用示例

## 文件说明

- `basic_usage.go` - 基本使用
- `custom_config.go` - 自定义配置

## 运行

```bash
go run basic_usage.go
go run custom_config.go
```

## 配置参数

- `Host` - Redis 服务器地址
- `Port` - 端口（默认 6379）
- `Password` - 密码
- `DB` - 数据库编号（0-15）
- `DialTimeout` - 拨号超时
- `ReadTimeout` - 读超时
- `WriteTimeout` - 写超时
- `PoolSize` - 连接池大小
- `MinIdleConns` - 最小空闲连接
- `MaxRetries` - 最大重试次数
- `Username` - Redis 6.0+ 用户名
- `TLSEnabled` - 启用 TLS

## 支持的命令

### 字符串命令
- `GET key`
- `SET key value`
- `INCR key`
- `DECR key`

### 哈希命令
- `HGET key field`
- `HSET key field value`
- `HGETALL key`

### 列表命令
- `LPUSH key value`
- `RPUSH key value`
- `LRANGE key start stop`

### 集合命令
- `SADD key member`
- `SMEMBERS key`

### 有序集合命令
- `ZADD key score member`
- `ZRANGE key start stop`

### 键命令
- `KEYS pattern`
- `DEL key`
- `EXISTS key`
- `TTL key`

### 事务命令
- `MULTI`
- `EXEC`
- `DISCARD`

### 特殊命令
- `help` - 帮助
- `exit` / `quit` - 退出
- `timing` - 切换计时
- `SELECT db` - 切换数据库


