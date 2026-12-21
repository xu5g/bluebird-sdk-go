package query

// 海纳人脸摄像头取视频请求定义

// HainaVideoTriggerQuery 异步触发获取摄像头[StartTime,EndTime]区间内的录像, 返回task_id
type HainaVideoTriggerQuery struct {
	ImeiSn    string `json:"imei_sn"`    // 海纳设备唯一ID(tsp develop-haina2 起由 device_id 更名为 imei_sn)
	StartTime string `json:"start_time"` // 区间开始时间(格式2006-01-02 15:04:05)
	EndTime   string `json:"end_time"`   // 区间结束时间(格式2006-01-02 15:04:05, 与开始时间间隔不大于10秒)
}

// HainaImageTriggerQuery 异步触发摄像头照片抓拍上传(协议4.4), 返回task_id
type HainaImageTriggerQuery struct {
	ImeiSn string `json:"imei_sn"` // 海纳设备唯一ID(tsp develop-haina2 起由 device_id 更名为 imei_sn)
}
