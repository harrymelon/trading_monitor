package os

import (
	stdos "os"
	"path/filepath"
	"testing"
	"trading_helper/consts"
	"trading_helper/model"
)

func TestGetOsObject(t *testing.T) {
	t.Setenv("CONFIG_BACKEND", "local")
	t.Setenv("LOCAL_CONFIG_DIR", t.TempDir())

	data := []byte(`{"list":[{"long":"BTCUSDT","short":"ETHUSDT","stop":1.5,"top":2,"bottom":1,"cur":1.2}]}`)
	if err := stdos.WriteFile(filepath.Join(localConfigDir(), consts.StrategyKey), data, 0644); err != nil {
		t.Fatalf("write local fixture: %v", err)
	}

	MustInit()
	output := &model.Strategy{}
	err := GetOsObject(consts.StrategyKey, output)
	if err != nil {
		t.Fatalf("GetOsObject() error = %v", err)
	}
	if len(output.List) != 1 || output.List[0].Long != "BTCUSDT" {
		t.Fatalf("unexpected strategy: %+v", output)
	}
}
