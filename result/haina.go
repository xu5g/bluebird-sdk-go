package result

// 海纳人脸摄像头取视频定义(tsp develop-haina2: 触发同步返回受理task_id,
// 结果由tsp经RabbitMQ推送业务层, 本模块不再有结果轮询接口)

type HainaVideoTaskEntity struct {
	TaskId   string `json:"task_id"`  // 任务id(设备推送视频时回带, 业务层凭此关联)
	ImeiSn   string `json:"imei_sn"`   // 海纳设备唯一ID(tsp develop-haina2 起由 device_id 更名为 imei_sn)
	Status   string `json:"status"`    // 兼容字段: 触发受理时无值, 结果推送时为 success/failed
	VideoUrl string `json:"video_url"` // 视频七牛CDN地址(success时有值)
	ErrCode  int    `json:"err_code"`  // 设备错误码: 1-暂无录像 2-录像不完整 3-获取录像失败, 0成功
	ErrMsg   string `json:"err_msg"`   // 错误信息
}

type HainaVideoTriggerResult struct {
	Result
	Data HainaVideoTaskEntity `json:"data"` // 触发受理返回task_id+imei_sn
}
