# 项目文档

此目录聚合项目文档与设计说明。

## 项目结构

**入口**
- `main.go` - Hertz 服务启动
- `router.go` - 路由注册

**处理层** (`handler/`)
- `handler/alert.go` - 告警相关接口
- `handler/position.go` - 仓位查询
- `handler/monitor.go` - 监控接口

**服务层** (`service/`)
- `service/alert.go` - 新币上架提醒
- `service/special_klines.go` - 特殊K线检测
- `service/position.go` - 仓位跟踪
- `service/order.go` - 下单管理

**外部集成** (`external/`)
- `external/binance.go` - Binance API
- `external/bybit.go` - Bybit API
- `external/akshare.go` - TradingData API 封装（含 futures/sina）
- `external/push.go` - 飞书通知

**数据层** (`dal/os/`)
- `dal/os/os.go` - Aliyun OSS 访问

**模型** (`model/`)
- 请求/响应结构体与通用结构体

**配置**
- `file/config.json` - 推送配置
- `file/alert.json` - 新币提醒状态（OSS）
- `file/special_klines.json` - 特殊K线配置模板

## 核心流程

**新币提醒**
1. `handler/NewCryptoAlert` 触发 `service/CheckNewFutures`。
2. `service/CheckNewFutures` 从 OSS 读取 `alert.json`，比对 Bybit/Binance 数据。
3. 发送飞书通知后写回 OSS 状态。

**特殊K线提醒**
1. `handler/SpecialKLinesAlert` 触发 `service/SpecialKLinesAlert`。
2. `service/SpecialKLinesAlert` 从 OSS 读取 `special_klines.json` 规则。
3. 每条规则从数据源拉取 K 线，计算 60 日均值后判断是否触发。

## 运行

```bash
go run main.go
```

功能详细说明见：
- `docs/special_klines_alert/README.md`

## 规范

- 所有输出文本（含日志、说明、文档、注释）统一使用中文。
- 当输入或输出参数超过 3 个时，优先复用已有结构体或创建新结构体。
- 循环内文本过长时需抽象为独立方法。
- 主方法认知复杂度大于 15 时需按语意拆分子函数。
