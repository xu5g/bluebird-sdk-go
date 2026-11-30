package result

// 海纳人脸摄像头取视频结果定义(tsp library/haina VideoResult 同构)

type HainaVideoTaskEntity struct {
	TaskId   string `json:"task_id"`           // 任务id
	DeviceId string `json:"device_id"`         // 海纳设备唯一ID
	Status   string `json:"status"`            // pending/success/failed
	VideoUrl string `json:"video_url"`         // 视频七牛CDN地址(success时有值)
	ErrCode  int    `json:"err_code"`          // 设备错误码: 1-暂无录像 2-录像不完整 3-获取录像失败, 0成功
	ErrMsg   string `json:"err_msg"`           // 错误信息
}

type HainaVideoTriggerResult struct {
	Result
	Data HainaVideoTaskEntity `json:"data"` // 触发成功返回task_id+pending
}

type HainaVideoResultResult struct {
	Result
	Data HainaVideoTaskEntity `json:"data"` // 轮询返回任务状态/结果
}
