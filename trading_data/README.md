# AkShare HTTP Server

把 AkShare Python SDK 包装成 HTTP API，供其他服务调用。

## 核心设计思路

1. **统一数据源**：优先使用新浪数据源（sina），保持与期货白糖接口 `futures_zh_daily_sina` 一致
2. **接口通用化**：不创建固定接口（如 `/index/cyb`），只保留通用接口（如 `/index/sina?symbol=sz399006`），通过 symbol 参数指定标的
3. **返回格式统一**：所有接口返回 `{"status": "ok", "data": [...]}` 格式
4. **数据序列化**：使用 `_convert_to_jsonable()` 统一处理 pandas/numpy 类型的序列化

## 1. 安装依赖

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

## 2. 启动服务

```bash
uvicorn src.server:app --host 0.0.0.0 --port 8000 --reload
```

默认启用"本地地址不走代理"：
- 自动设置 `NO_PROXY/no_proxy=127.0.0.1,localhost,::1`（会合并已有值）
- 保留外网代理配置（避免 AkShare 出网失败）

如需关闭该机制，可在启动前设置：

```bash
LOCAL_NO_PROXY=0 uvicorn src.server:app --host 0.0.0.0 --port 8000 --reload
```

如需"全局不走代理"（包括外网），可额外设置：

```bash
LOCAL_DISABLE_ALL_PROXY=1 uvicorn src.server:app --host 0.0.0.0 --port 8000 --reload
```

## 3. 本地调试

### 启动服务

```bash
source .venv/bin/activate
uvicorn src.server:app --host 0.0.0.0 --port 8000 --reload
```

### 测试接口（另开终端）

```bash
# 健康检查
curl http://127.0.0.1:8000/health

# 期货-白糖
curl --get 'http://127.0.0.1:8000/futures/sina' --data-urlencode 'symbol=SR0'

# 指数-创业板指
curl --get 'http://127.0.0.1:8000/stocks/sina' --data-urlencode 'symbol=sz399006'

# 指数-纳斯达克100
curl --get 'http://127.0.0.1:8000/stocks_us/sina' --data-urlencode 'symbol=.NDX'

# 指数-上证指数
curl --get 'http://127.0.0.1:8000/stocks/sina' --data-urlencode 'symbol=sh000001'

# 指数-标普500
curl --get 'http://127.0.0.1:8000/stocks_us/sina' --data-urlencode 'symbol=.INX'
```

## 4. 可用接口

### 基础接口
- `GET /health`：健康检查

### 期货接口
- `GET /futures/sina?symbol=SR0`：新浪数据源，支持传入 `symbol`（如白糖 `SR0`）

### 指数接口（新浪数据源）
- `GET /stocks/sina?symbol=sz399006`：A股指数通用接口
  - 创业板指：`sz399006`
  - 上证指数：`sh000001`
  - 深证成指：`sz399001`
  - 沪深300：`sh000300`
- `GET /stocks_us/sina?symbol=.NDX`：美股指数通用接口
  - 纳斯达克100：`.NDX`
  - 纳斯达克综合：`.IXIC`
  - 标普500：`.INX`
  - 道琼斯：`.DJI`

### 中国100指数接口（CHINA100）

中国100指数跟踪在美股、港股、A股上市的中国非金融公司，按流通市值加权排序，选取前100只。

**特点：**
- 流通市值统一使用 **美元** 计算
- 剔除金融类公司（银行、保险、券商等，如富途控股）
- 美股中概股采用白名单机制，仅纳入 **100亿美元以上** 公司
- 实时汇率转换（CNY/USD, HKD/USD）
- 每日快照机制（自动缓存当天数据）

**美股中概股白名单（100亿+美元）：**

| 排名 | 代码 | 公司 | 市值 | 行业 |
|------|------|------|------|------|
| 1 | TSM | 台积电 | ~1.8T | 半导体 |
| 2 | BABA | 阿里巴巴 | ~317B | 互联网零售 |
| 3 | PDD | 拼多多 | ~146B | 互联网零售 |
| 4 | NTES | 网易 | ~76B | 媒体 |
| 5 | BIDU | 百度 | ~43B | 互联网 |
| 6 | JD | 京东 | ~41B | 互联网零售 |
| 7 | TCOM | 携程 | ~35B | 旅行服务 |
| 8 | TME | 腾讯音乐 | ~23B | 互联网 |
| 9 | BEKE | 贝壳 | ~19B | 房地产服务 |
| 10 | YUMC | 百胜中国 | ~19B | 餐饮 |
| 11 | LI | 理想汽车 | ~18B | 汽车制造 |
| 12 | XPEV | 小鹏汽车 | ~18B | 汽车制造 |
| 13 | ZTO | 中通快递 | ~18B | 物流 |
| 14 | HTHT | 华住集团 | ~16B | 酒店 |
| 15 | NIO | 蔚来 | ~13B | 汽车制造 |
| 16 | BILI | 哔哩哔哩 | ~11B | 娱乐 |

**被排除的金融类公司：**
- 富途控股 (FUTU) - 券商/金融科技

**接口列表：**

| 接口 | 方法 | 说明 | 参数 |
|------|------|------|------|
| `/china100/constituents` | GET | 获取成分股列表 | `top_n`: 返回前N只(默认全部); `force_refresh`: 强制刷新 |
| `/china100/distribution` | GET | 获取市场/行业分布 | - |
| `/china100/excluded` | GET | 获取被排除的股票（金融类等） | - |
| `/china100/recalculate` | POST | 手动触发重新计算 | - |

**示例：**

```bash
# 获取全部成分股
curl http://127.0.0.1:8000/china100/constituents

# 获取前20大成分股
curl 'http://127.0.0.1:8000/china100/constituents?top_n=20'

# 强制刷新数据（重新采集）
curl 'http://127.0.0.1:8000/china100/constituents?force_refresh=true'

# 获取市场分布和行业分布
curl http://127.0.0.1:8000/china100/distribution

# 获取被排除的股票（金融类等）
curl http://127.0.0.1:8000/china100/excluded

# 手动触发重新计算（每日运行一次）
curl -X POST http://127.0.0.1:8000/china100/recalculate
```

**返回示例：**

```json
{
  "status": "ok",
  "data": {
    "calc_date": "2026-03-10",
    "total_market_cap_usd": "2.62T",
    "constituent_count": 16,
    "excluded_financial": [
      {
        "symbol": "FUTU",
        "name": "富途控股",
        "market": "us",
        "float_market_cap_usd": "19.9B",
        "industry": "金融市场",
        "reason": "金融类公司"
      }
    ],
    "constituents": [
      {
        "rank": 1,
        "symbol": "TSM",
        "name": "台积电",
        "market": "us",
        "industry": "半导体",
        "price_usd": 348.7,
        "float_market_cap_usd": "1.81T",
        "weight": 69.06
      },
      ...
    ]
  }
}
```

**市值显示格式：**
- `1.81T` = 1.81万亿美元
- `316.7B` = 3167亿美元  
- `50M` = 5000万美元
