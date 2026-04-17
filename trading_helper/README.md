# 量化交易助手

一个基于 Go 的量化交易辅助服务，提供交易对监控、上新提醒、特殊K线检测与飞书通知等能力。

## 运行

```bash
go run main.go
```

## 文档

项目文档汇总在 `docs/`：
- `docs/README.md`
- `docs/special_klines_alert/README.md`

## 项目风格规范

- 所有输出文本（含日志、说明、文档、注释）统一使用中文。
- 当输入或输出参数超过 3 个时，优先复用已有结构体或创建新结构体。
- 循环内文本过长时需抽象为独立方法。
- 主方法认知复杂度大于 15 时需按语意拆分子函数。

## External 约定

- 新外部域名按“域名级 HTTP 封装 + 业务接口函数”组织，便于后续复用。
- `TradingData` 域名（通过环境变量 `TRADING_DATA_HOST` 配置）与 `futures/sina` 接口统一封装在 `external/akshare.go`（统一超时、重试、状态码校验）。
