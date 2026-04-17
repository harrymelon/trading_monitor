package service

import (
	"fmt"
	"log"
	"trading_helper/model"

	"github.com/luci/go-render/render"
)

func PackPosition(strategy *model.Strategy, pMap map[string]*model.PositionPair) (
	output []*model.CurPair) {
	list := strategy.List
	for _, v := range list {
		longP, ok1 := pMap[v.Long]
		shortP, ok2 := pMap[v.Short]
		if !(ok1 && ok2) {
			log.Printf("[Judge] empty long:%s short:%s\n",
				render.Render(longP), render.Render(shortP))

			if ok1 {
				output = append(output, &model.CurPair{
					LongKey: longP.Key,
				})
			}
			if ok2 {
				output = append(output, &model.CurPair{
					ShortKey: shortP.Key,
				})
			}

			continue
		}

		item := ReturnCurPair(longP, shortP)
		item.Top = fmt.Sprintf("%.2f", v.Top)
		item.Bottom = fmt.Sprintf("%.2f", v.Bottom)
		output = append(output, item)
	}

	return output
}
