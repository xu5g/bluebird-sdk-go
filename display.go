package tspsdk

import (
	"encoding/json"
	"github.com/xu5g/bluebird-sdk-go/v2/query"
	"github.com/xu5g/bluebird-sdk-go/v2/result"
	"github.com/xu5g/bluebird-sdk-go/v2/util"
)

type Display struct {
	Cfg *Config
}

// LED显示屏-内码文字下发（晟昊shled 0x31，按素材UID更新模板中内码文字区域，多条逐帧下发）
func (p *Display) SetText(query *query.DisplaySetTextQuery) *result.Result {
	texts := make([]map[string]interface{}, 0, len(query.Texts))
	for _, item := range query.Texts {
		texts = append(texts, map[string]interface{}{
			"uid":     item.Uid,
			"content": item.Content,
			"style":   item.Style,
			"speed":   item.Speed,
			"stay":    item.Stay,
			"color":   item.Color,
			"font":    item.Font,
			"storage": item.Storage,
		})
	}
	var data = make(map[string]interface{})
	data["imei_sn"] = query.ImeiSn
	data["texts"] = texts
	res, err := p.Cfg.HttpClient.SetMethod("post").SetUrl(p.Cfg.HttpClient.GateWay + util.TspDisplayText).SetData(data).HttpRequest()
	if err != nil {
		return &result.Result{
			Status:  1,
			Message: err.Error(),
		}
	}
	jsonString := res.MustToJsonString()

	var resData = new(result.Result)
	err = json.Unmarshal([]byte(jsonString), resData)
	if err != nil {
		return &result.Result{
			Status:  1,
			Message: err.Error(),
		}
	}
	return resData
}

// LED显示屏-开关屏（晟昊shled 0x51亮屏 / 0x52息屏）
func (p *Display) SetScreen(query *query.DisplaySetScreenQuery) *result.Result {
	var data = make(map[string]interface{})
	data["imei_sn"] = query.ImeiSn
	data["on"] = query.On
	res, err := p.Cfg.HttpClient.SetMethod("post").SetUrl(p.Cfg.HttpClient.GateWay + util.TspDisplayScreen).SetData(data).HttpRequest()
	if err != nil {
		return &result.Result{
			Status:  1,
			Message: err.Error(),
		}
	}
	jsonString := res.MustToJsonString()

	var resData = new(result.Result)
	err = json.Unmarshal([]byte(jsonString), resData)
	if err != nil {
		return &result.Result{
			Status:  1,
			Message: err.Error(),
		}
	}
	return resData
}
