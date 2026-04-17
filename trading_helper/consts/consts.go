package consts

import "os"

var (
	AliOSEndPoint1 = os.Getenv("ALI_OSS_ENDPOINT")
	AliOSEndPoint2 = os.Getenv("ALI_OSS_ENDPOINT_INTERNAL")
	BucketName     = os.Getenv("ALI_OSS_BUCKET")

	AliAk = os.Getenv("ALI_ACCESS_KEY")
	AliSk = os.Getenv("ALI_SECRET_KEY")

	JwtSignKey = os.Getenv("JWT_SIGN_KEY")
)

const (
	StrategyKey      = "strategy.json"
	ConfigKey        = "config.json"
	AlertKey         = "alert.json"
	SpecialKLinesKey = "special_klines.json"
)

const (
	StopLoss = 1
	StopEarn = 2

	On     = 1
	Closed = 2
)

const (
	Amount = 80
)
