# Trading Helper 工程规范

## 每个 session 必读

开始修改本仓库前，先阅读 `../docs/architecture.md`。该文档是项目稳定架构契约；本目录内的 Go 代码必须遵守其中的 L1-L5 分层、配置边界和 Docker 双服务形态。

## 设计原则（务必遵守）

### 1. 策略模式优先
**场景**: 当需要根据不同类型（市场/数据源）执行不同逻辑时  
**禁止**: 在多个函数中使用 if-else/switch 重复判断同一条件  
**正确做法**: 
- 定义统一接口（如 `MarketStrategy`）
- 每种类型实现独立策略类
- 通过工厂函数获取策略
- 主函数只调用策略接口，不关心具体实现

**示例**: 
```go
// ✅ 正确
strategy := strategy.GetMarketStrategy(rule.Source)
latestChange := strategy.CalculateLatestChange(previous, latest)

// ❌ 错误
if rule.Source == "trading_data_futures_sina" {
    latestChange = calculateDomesticChange(prev, curr)
} else if rule.Source == "binance_futures" {
    latestChange = calculateCryptoChange(prev, curr)
}
```

### 2. 数据封装原则
**禁止**: 把相关数据拆分成多个参数传递  
**正确做法**: 封装在结构体中

**示例**:
```go
// ✅ 正确 - 封装在结构体
stats := KLineStats{
    LatestTradeDate: latestTradeDate,  // 包含在结构体内
    LatestChange:    latestChange,
    // ...
}

// ❌ 错误 - 额外返回参数
stats, latestTradeDate, err := buildKLineStats(...)  // 额外返回
```

### 3. 测试代码规范
**禁止**: 测试代码中重复实现业务逻辑  
**正确做法**: 直接调用 service/strategy 层的接口

**示例**:
```go
// ✅ 正确 - 调用现有接口
strategy := strategy.GetMarketStrategy("trading_data_futures_sina")
change := strategy.CalculateLatestChange(prev, latest)

// ❌ 错误 - 自己实现计算逻辑
change := (latest.Close - prev.Settle) / prev.Settle * 100
```

### 4. 代码组织原则
- **单一职责**: 每个函数只做一件事
- **内聚性**: 相关逻辑封装在同一类/文件中
- **开闭原则**: 对扩展开放，对修改关闭

## 项目结构规范

```
trading_helper/
├── strategy/           # 策略模式实现
│   └── market.go       # 市场策略接口和实现
├── service/            # 业务逻辑层
│   └── special_klines.go
├── model/              # 数据模型
├── handler/            # HTTP 处理层
└── docs/               # 文档
```

## 关键实现细节

### 涨跌幅计算
| 市场 | 最新涨跌幅 | 历史均值 |
|-----|-----------|---------|
| 国内期货 | `(今收盘-昨结算)/昨结算` 保留正负号 | 绝对值的平均 |
| 加密货币 | `(今收盘-昨收盘)/昨收盘` 保留正负号 | 绝对值的平均 |

**注意**: 
- 最新值保留正负号（显示涨跌方向）
- 均值使用绝对值（表示波动幅度）
- 触发判断使用绝对值

### 时间触发规则
| 市场 | 条件 |
|-----|------|
| 国内期货 | 当天日期=最新交易日 且 16:00-20:00 |
| 加密货币 | 每天 7:50-8:00 |

## 调试备忘

### 本地测试注意
- 当前时间会影响触发结果（周末/非交易时间可能不触发）
- 测试时可考虑注入模拟时间或检查时间窗口逻辑

### 配置变更记录
- 所有配置变更记录在 `docs/special_klines_alert/README.md`
- 新功能同步更新本文档的设计原则部分
