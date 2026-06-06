# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Required Session Reading

Read `../docs/architecture.md` at the start of every session before editing code or docs. It is the stable architecture contract for this repository; keep Go changes aligned with its L1-L5 layer boundaries, configuration rules, and Docker two-service shape.

## Project Overview

This is a quantitative trading helper application written in Go that provides:
- Cryptocurrency trading pair monitoring and alerting
- Integration with Binance and Bybit exchanges
- Position tracking and order management
- Automated announcement monitoring for new crypto listings
- Push notifications via Feishu (previously WeChatPusher)

## Build and Development Commands

### Building the Application
```bash
# Build for current platform
./build.sh

# Build Linux binary for Docker
GOOS=linux GOARCH=amd64 go build -o output/trading_helper_linux

# Build Docker image
./build-image.sh
```

### Running Tests
```bash
# Run all tests
go test ./...

# Run specific test package
go test ./service
go test ./external
go test ./util
```

### Local Development
```bash
# Run the application locally
go run main.go

# The server will start on default Hertz port with endpoints:
# GET /ping - health check
# POST /position/get - get current positions
# POST /pair/open - open trading pair
# POST /alert/new_crypto - trigger crypto announcement check
```

## Architecture

### Core Components

**Handlers** (`handler/`): HTTP request handlers that validate input and delegate to services
- `alert.go` - Crypto announcement monitoring
- `position.go` - Position management
- `monitor.go` - Trading monitoring

**Services** (`service/`): Business logic layer
- `alert.go` - Manages Bybit announcement checking and notifications
- `position.go` - Position tracking and management
- `compute.go` - Trading calculations and decision logic
- `order.go` - Order execution and management

**External APIs** (`external/`):
- `binance.go` - Binance exchange integration
- `bybit.go` - Bybit exchange integration  
- `push.go` - Feishu notification system
- `http.go` - HTTP utilities

**Data Layer** (`dal/os/`): Object storage abstraction for configuration persistence

### Key Patterns

- **Configuration**: JSON files in `file/` directory with push tokens and settings
- **Error Handling**: Custom error types in `errno/` with standardized responses
- **Models**: Request/response structures in `model/` directory
- **Testing**: Standard Go testing with test files alongside source code

### External Dependencies

- **Hertz**: CloudWeGo HTTP framework for API endpoints
- **Aliyun OSS**: Object storage for configuration persistence
- **Decimal**: Precise decimal arithmetic for financial calculations

### Configuration Files

- `file/config.json` - Push notification tokens
- `file/alert.json` - Alert tracking state (stored in OSS)
- `strategy.json` - Trading strategy configuration

### Push Notification System

The application uses Feishu webhooks for notifications (migrated from WeChatPusher due to WeChat restrictions). Messages are sent when new cryptocurrency announcements are detected on Bybit.
