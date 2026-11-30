package query

// 海纳人脸摄像头取视频请求定义

// HainaVideoTriggerQuery 异步触发获取摄像头[StartTime,EndTime]区间内的录像, 返回task_id
type HainaVideoTriggerQuery struct {
	DeviceId  string `json:"device_id"`  // 海纳设备唯一ID
	StartTime string `json:"start_time"` // 区间开始时间(格式2006-01-02 15:04:05)
	EndTime   string `json:"end_time"`   // 区间结束时间(格式2006-01-02 15:04:05, 与开始时间间隔不大于10秒)
}

// HainaVideoResultQuery 取视频任务结果查询请求
type HainaVideoResultQuery struct {
	TaskId string `json:"task_id"` // 触发时返回的任务id
}
