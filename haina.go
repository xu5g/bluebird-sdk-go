package tspsdk

import (
	"encoding/json"
	"github.com/xu5g/bluebird-sdk-go/v2/query"
	"github.com/xu5g/bluebird-sdk-go/v2/result"
	"github.com/xu5g/bluebird-sdk-go/v2/util"
	"net/url"
	"time"
)

type Haina struct {
	Cfg *Config
}

// 海纳摄像头-异步触发获取[StartTime,EndTime]区间录像(区间≤10秒), 立即返回task_id(pending),
// 设备转码完成后由tsp转存七牛, 经 GetVideoResult 轮询结果
func (p *Haina) TriggerVideo(query *query.HainaVideoTriggerQuery) *result.HainaVideoTriggerResult {
	var data = make(map[string]interface{})
	data["device_id"] = query.DeviceId
	data["start_time"] = query.StartTime
	data["end_time"] = query.EndTime
	// tsp 触发接口在 set_video_url 缓存未命中(1h)时会同步下发设备指令并等 5s ack，冷缓存+设备未及时 ack
	// 时 tsp 端响应 >5s，SDK 默认 5s 客户端超时会先到（"触发取视频失败:context deadline exceeded"），放宽到 15s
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

// 海纳摄像头-按task_id查询取视频任务结果(pending/success/failed), 业务层轮询
func (p *Haina) GetVideoResult(query *query.HainaVideoResultQuery) *result.HainaVideoResultResult {
	// GET 参数必须拼进 URL：util.Request.get() 不携带 SetData 的内容（与其余 GET 接口一致）
	params := url.Values{}
	params.Set("task_id", query.TaskId)
	res, err := p.Cfg.HttpClient.SetMethod("get").SetUrl(p.Cfg.HttpClient.GateWay + util.TspHainaVideoResult + "?" + params.Encode()).HttpRequest()
	if err != nil {
		return &result.HainaVideoResultResult{
			Result: result.Result{
				Status:  1,
				Message: err.Error(),
			},
		}
	}
	var resData = new(result.HainaVideoResultResult)
	err = json.Unmarshal([]byte(res.MustToJsonString()), resData)
	if err != nil {
		return &result.HainaVideoResultResult{
			Result: result.Result{
				Status:  1,
				Message: err.Error(),
			},
		}
	}
	return resData
}
