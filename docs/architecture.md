# trading_monitor 架构

> 项目的结构北极星。**只放不会随功能变化的东西**。具体业务、当前迭代项、阈值参数都不进这里。
> 原则:想清楚形状 → 等需求来时沿这个形状改 → 不主动大改。

## 1. 项目的形状

一个**按节奏跑的告警引擎**。所有功能都是同一种形状:

被外部触发 → 取数据 → 判断 → 发通知 → 记水位 / 缓存

部署上两个进程:

- **trading_helper**(Go / Hertz / `:8888`):跑业务流水线。
- **trading_data**(Python / FastAPI / `:8000`):屏蔽外部行情源细节,给 helper 用。

调度本身不在代码里 — 由外部定时器按频率打 HTTP 接口。

## 2. 五层切分

**L1 接入层 — "怎么被触发"**
HTTP 路由 / 参数解析 / 响应封装。
代码:`trading_helper/router.go`、`handler/`、`response/`、`errno/`;Python `trading_data/src/server.py`。

**L2 业务流程层 — "一类告警走哪几步"**
每个用例一个文件,负责**编排**:拉数据 → 调规则判断 → 发通知 → 写状态。本身不写业务规则,规则下沉到 L3。
代码:`service/*.go`(alert / special_klines / analysis / position)。

**L3 领域计算层 — "规则、算法、模板"**
纯计算,不碰 IO。判定、均值、市场策略、消息构造、(将来的)聚合。
代码:`strategy/`、service 内的 `evaluate*` / `format*` 函数、`compute.go`、`pack.go`;Python 端 `china100/` 的加权计算。

**L4 数据接入层 — "从哪里取"**
封装每个外部 API,对上暴露**业务结构**(`KLine` / `Announcement` / `Position`),不暴露协议结构。
代码:`external/{binance,bybit,binance_alpha,http}.go`、`external/akshare.go`(实为 trading_data 网关客户端,名字误导);Python 端 `china100/` 的采集。

**L5 出站/持久化层 — "送出去 / 记下来"**
通知:`external/push.go`(单飞书,正式 / 测试两个 webhook,**按 ENV 切**)。
持久化:`dal/os/`(OSS,可切本地)、`output/file/analysis/`(分析的本地缓存)。

## 3. 层与层之间的判定规则

**L2 vs L3 — 两条试纸**

- 改判定参数动哪个文件?→ 应该是 L3。
- 改流程顺序动哪个文件?→ 应该是 L2。
- L3 必须能**脱离任何 IO 单测**。要单测就得 mock OSS / HTTP / 时钟 → 不在 L3。

**L3 vs L4**

- 协议细节(URL、参数名、响应字段)→ L4。业务抽象 → L3。
- L4 不决定"取多少条"、"取什么窗" — L2 根据 L3 的需要传给它。

**依赖方向**

L2 直接调 L4。L3 给 L4 定接口契约(`KLineSource` 这种),L4 实现它。L3 不依赖 L4。

## 4. 配置 vs 代码 的边界

**能放配置就别进代码;但产品语义不该被配置悄悄改掉。**

- 进配置的:**开关 / 选择**。symbol、回看天数、enabled、走哪条数据源。
- 进代码的:**业务约定 / 算法**。"超均值 2 倍算异常" 这种是产品定义,不是给运维调的旋钮 — 它一旦能被配置,产品语义就会被人静悄悄改成 3 倍,事后没人记得为什么。

判断方法:这个值改了,产品行为是不是变了?变了就是代码里钉死;只是开/关或换 ID,放配置。

## 5. 测试策略

- **本地 = 测逻辑**。判定路径、消息构造、配置加载都能本地跑通,不依赖飞书 / OSS。
- **线上 = 测接入**。真实数据源、真实通知链路、真实 cron 节奏。
- **通知通道按 ENV 切**:本地 / 预发指向测试 webhook 或 mock;生产指向主群 webhook。**业务流程层不感知自己在哪个环境。**
- 任何业务改动的合理验证路径:本地跑通 → 线上测试群跑两轮 → 切主群。

## 6. 加新功能的决策清单

新需求来了,按顺序问自己:

1. 触发方式变了吗? → 动 L1。
2. 流程顺序变了吗? → 动 L2。
3. 判定规则 / 算法 / 消息变了吗? → 动 L3。能改配置解决就别动代码。
4. 新数据源 / 外部 API? → 动 L4。同类业务对象走同一个接口。
5. 新通知通道 / 存储后端? → 动 L5。

**举例**(纯说明分层用,不代表当前计划):加港股 K 线异动 →
- L1 不动(复用现有端点)。
- L2 不动(复用现成流程)。
- L3 加港股市场策略(交易日 / 涨跌幅口径)。
- L4 加港股 source(Python 加端点,Go 加 client)。
- L5 不动。
- 配置加一条 `source=stocks_hk_sina` 的 rule。

## 7. 与代码现状的对照(结构 backlog)

只列**结构问题**,不列业务待办。**等下次动这块代码时顺手清理,不主动重构。**

1. `service/special_klines.go` 把 L2、L3、L4(`KLineSource` 4 个实现)堆在同一个文件 — 加新数据源就得动用例文件。下次动:实现搬到 `external/`,接口留 service。
2. `external/akshare.go` 实为 trading_data 客户端,名字误导,改名 `external/trading_data.go`。
3. `dal/os/` 既存配置(规则、推送开关)又存运行时状态(水位、缓存),生命周期不同。下次动:拆 `dal/config/` 与 `dal/state/`。
4. analysis 缓存落本地文件、其他状态落 OSS。当前单实例 OK,要横向扩需要在 L5 显式标注。
5. `external.PushMessageByEnv(text, toTest)` 把"该不该推"和"推哪条 webhook"耦在一起。下次动:拆成 `Notify(payload)`,webhook 选择由 ENV 决定、与业务无关。
