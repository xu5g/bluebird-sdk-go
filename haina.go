package tspsdk

import (
	"encoding/json"
	"github.com/xu5g/bluebird-sdk-go/v2/query"
	"github.com/xu5g/bluebird-sdk-go/v2/result"
	"github.com/xu5g/bluebird-sdk-go/v2/util"
	"time"
)

type Haina struct {
	Cfg *Config
}

// 海纳摄像头-异步触发获取[StartTime,EndTime]区间录像(区间≤10秒), 立即返回task_id(受理),
// 设备转码完成后由tsp转存七牛, 结果经RabbitMQ按应用配置推送业务层(router=device.hnvideo), 无轮询接口
func (p *Haina) TriggerVideo(query *query.HainaVideoTriggerQuery) *result.HainaVideoTriggerResult {
	var data = make(map[string]interface{})
	data["imei_sn"] = query.ImeiSn
	data["start_time"] = query.StartTime
	data["end_time"] = query.EndTime
	// tsp api 自身需内部转发 core/mqtt 进程（其转发超时 15s），SDK 默认 5s 客户端超时会先到
	// （表现为"触发取视频失败:context deadline exceeded"），放宽到 15s 与 tsp 内部转发对齐
	res, err := p.Cfg.HttpClient.SetMethod("post").SetUrl(p.Cfg.HttpClient.GateWay + util.TspHainaVideoGet).SetData(data).SetTimeout(15 * time.Second).HttpRequest()
	if err != nil {
		return &result.HainaVideoTriggerResult{
			Result: result.Result{
				Status:  1,
				Message: err.Error(),
			},
		}
	}
	var resData = new(result.HainaVideoTriggerResult)
	err = json.Unmarshal([]byte(res.MustToJsonString()), resData)
	if err != nil {
		return &result.HainaVideoTriggerResult{
			Result: result.Result{
				Status:  1,
				Message: err.Error(),
			},
		}
	}
	return resData
}

// 海纳摄像头-异步触发照片抓拍上传(MQTT协议4.4), 立即返回task_id(受理),
// 设备抓拍完成后推送照片到tsp转存七牛, 结果经RabbitMQ按应用配置推送业务层(router=device.hnimage), 无轮询接口
func (p *Haina) TriggerImage(query *query.HainaImageTriggerQuery) *result.HainaVideoTriggerResult {
	var data = make(map[string]interface{})
	data["imei_sn"] = query.ImeiSn
	// 同 TriggerVideo：tsp api 内部转发 core/mqtt 进程，SDK 默认 5s 客户端超时会先到，放宽到 15s
	res, err := p.Cfg.HttpClient.SetMethod("post").SetUrl(p.Cfg.HttpClient.GateWay + util.TspHainaImageGet).SetData(data).SetTimeout(15 * time.Second).HttpRequest()
	if err != nil {
		return &result.HainaVideoTriggerResult{
			Result: result.Result{
				Status:  1,
				Message: err.Error(),
			},
		}
	}
	var resData = new(result.HainaVideoTriggerResult)
	err = json.Unmarshal([]byte(res.MustToJsonString()), resData)
	if err != nil {
		return &result.HainaVideoTriggerResult{
			Result: result.Result{
				Status:  1,
				Message: err.Error(),
			},
		}
	}
	return resData
}
