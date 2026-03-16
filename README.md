# 钱包服务 (Wallet Service)

一个简单的钱包服务，提供 REST API 和 gRPC 接口。

## 功能特性

- 创建钱包（生成唯一 ID）
- 查询钱包余额
- 钱包间转账
- 线程安全的内存存储
- REST API 接口
- gRPC API 接口（额外功能）
- Docker 支持（额外功能）
- 负载测试脚本（额外功能）

## 快速开始

### 本地运行

```bash
# 启动服务
go run ./cmd/server
```

服务启动后：
- REST API: http://localhost:8080
- gRPC API: localhost:9090

### 使用 Docker 运行

```bash
# 构建并运行
docker-compose up --build

# 或者直接运行容器
docker run -p 8080:8080 -p 9090:9090 wallet
```

## API 接口文档

### REST API

#### 健康检查

```bash
GET /health
```

响应：
```json
{"status": "ok"}
```

#### 创建钱包

```bash
POST /api/v1/wallets
```

响应：
```json
{
    "wallet_id": "uuid-string",
    "balance": 0
}
```

#### 查询钱包

```bash
GET /api/v1/wallets/{wallet_id}
```

响应：
```json
{
    "wallet_id": "uuid-string",
    "balance": 100.00
}
```

#### 转账

```bash
POST /api/v1/wallets/transfer
Content-Type: application/json

{
    "from_wallet_id": "钱包A-ID",
    "to_wallet_id": "钱包B-ID",
    "amount": 50.00
}
```

成功响应：
```json
{
    "success": true,
    "message": "转账成功"
}
```

错误响应：
- 404: 钱包不存在
- 400: 余额不足或金额无效

### gRPC API

gRPC 服务定义在 `internal/grpc/wallet.proto`，运行在 9090 端口。

使用 grpcurl 测试：

```bash
# 创建钱包
grpcurl -plaintext localhost:9090 wallet.WalletService.CreateWallet

# 查询钱包
grpcurl -plaintext localhost:9090 wallet.WalletService.GetWallet -d '{"wallet_id": "your-wallet-id"}'

# 转账
grpcurl -plaintext localhost:9090 wallet.WalletService.Transfer -d '{"from_wallet_id": "wallet-1", "to_wallet_id": "wallet-2", "amount": 50}'
```

## 测试方法

### 手动测试

```bash
# 创建钱包 1
curl -X POST http://localhost:8080/api/v1/wallets

# 创建钱包 2
curl -X POST http://localhost:8080/api/v1/wallets

# 查询钱包
curl http://localhost:8080/api/v1/wallets/{wallet_id}

# 转账（需要先通过 gRPC 或修改代码添加余额）
curl -X POST http://localhost:8080/api/v1/wallets/transfer \
  -H "Content-Type: application/json" \
  -d '{
    "from_wallet_id": "wallet-1-id",
    "to_wallet_id": "wallet-2-id",
    "amount": 10
  }'
```

### 负载测试

```bash
# 运行负载测试
go run ./test/load_test.go
```

## 项目结构

```
wallet/
├── cmd/
│   └── server/
│       └── main.go           # 入口文件
├── internal/
│   ├── grpc/
│   │   ├── wallet.proto      # gRPC 定义
│   │   ├── wallet.pb.go     # 生成代码
│   │   └── wallet_grpc.pb.go
│   ├── service/
│   │   └── wallet.go        # 业务逻辑
│   └── storage/
│       └── storage.go        # 内存存储
├── test/
│   └── load_test.go         # 负载测试脚本
├── docker-compose.yaml
├── Dockerfile
├── go.mod
└── README.md
```

## 设计说明

1. **内存存储**：为简单起见，所有数据存储在内存中，使用 Go 内置的 map 和互斥锁保证线程安全。

2. **双协议支持**：同时提供 REST 和 gRPC API，REST 用于简单性和浏览器兼容，gRPC 用于性能和类型安全。

3. **线程安全**：存储层使用 `sync.RWMutex` 确保并发访问安全。

4. **UUID**：每个钱包使用 UUID 作为唯一标识。

## 运行多个实例

由于使用内存存储，多个实例之间不会共享数据。要实现水平扩展，需要：
- 添加外部数据库（Redis、PostgreSQL 等）
- 使用分布式缓存
- 实现服务发现

这是额外功能，需要额外实现。
