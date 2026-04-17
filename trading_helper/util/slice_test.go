package util

import (
	"fmt"
	"testing"
	"trading_helper/model"

	"github.com/luci/go-render/render"
)

func TestReverseSlice(t *testing.T) {
	var list []model.BybitAnnouncement
	list = append(list, model.BybitAnnouncement{Title: "1"})
	list = append(list, model.BybitAnnouncement{Title: "2"})

	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	fmt.Printf(render.Render(list))
}
