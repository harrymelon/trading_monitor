package os

import (
	"log"
	"testing"
	"trading_helper/consts"
	"trading_helper/model"

	"github.com/luci/go-render/render"
)

func TestGetOsObject(t *testing.T) {
	MustInit()
	output := &model.Strategy{}
	err := GetOsObject(consts.StrategyKey, output)
	if err != nil {
		log.Printf("err: %s", err.Error())
	}
	log.Printf("output: %s", render.Render(output))

}
