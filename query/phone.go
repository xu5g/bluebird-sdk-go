package query

// 视频话机统一后台接口（/tsp/videophone/*，AXD-101 与开架易共用业务层，TSP 按设备归属引擎路由）

// 设置学生信息（PUT /tsp/videophone/student，添加/修改共用；删除用 PhoneStudentDeleteQuery）
type PhoneStudentSetQuery struct {
	ImeiSn   string         // 设备Imei号
	Students []PhoneStudent // 学生信息 单次最多200个
}

type PhoneStudent struct {
	StudentId     int64  `json:"student_id"`     // 学生id（设备侧vipID）必须大于0
	Name          string `json:"name"`           // 学生姓名 必填，长度1至20个字符
	Avatar        string `json:"avatar"`         // 学生面部图片链接，可空，不为空时长度不超过255
	StudentNumber string `json:"student_number"` // 学号 必填，长度1至20个字符
	StudentClass  string `json:"student_class"`  // 班级 可空，不为空时长度不超过20
	Rf24gId       string `json:"rf24g_id"`       // 校徽rfid：AXD-101必填，长度1至50；开架易可空，不为空时长度不超过50
	IccardId      string `json:"iccard_id"`      // 校徽iccard：开架易必填，长度1至20；AXD-101可空，不为空时长度不超过20
}

// 删除学生（DELETE /tsp/videophone/student）
type PhoneStudentDeleteQuery struct {
	ImeiSn     string  // 设备Imei号
	StudentIds []int64 `json:"student_ids"` // 学生id（设备侧vipID）列表，不能为空且每一项须大于0
}

// 设置家长关系（PUT /tsp/videophone/parent，添加/修改共用；删除用 PhoneParentDeleteQuery）
type PhoneParentSetQuery struct {
	ImeiSn  string        // 设备Imei号
	Parents []PhoneParent // 家长信息 单次最多200个
}

type PhoneParent struct {
	ParentId  int64  `json:"parent_id"`  // 家长id 必须大于0
	StudentId int64  `json:"student_id"` // 学生id 必须大于0（须已导入该设备）
	Name      string `json:"name"`       // 家长姓名：AXD-101必填，长度1至20
	Relation  string `json:"relation"`   // 关系名称：开架易必填，长度1至20
	Avatar    string `json:"avatar"`     // 家长头像 可空，不为空时长度不超过255
	OpenId    string `json:"open_id"`    // 家长openid 必填，长度1至64
}

// 删除家长（DELETE /tsp/videophone/parent，删除该家长在该设备上的全部关系行）
type PhoneParentDeleteQuery struct {
	ImeiSn    string   // 设备Imei号
	ParentIds []string `json:"parent_ids"` // 家长parent_id列表（数字id字符串）
}

// 学校通知（PUT/DELETE /tsp/videophone/notice）
type PhoneNoticeSaveQuery struct {
	ImeiSn   string // 设备Imei号
	Id       int64  // 通知id：新增传0由平台分配，传入则为修改
	Title    string // 标题 必填，长度1至50
	ImageUrl string // 图片url 可空，长度不超过255
	Content  string // 内容 必填，长度1至1000
}

type PhoneNoticeDeleteQuery struct {
	ImeiSn string // 设备Imei号
	Id     int64  // 通知id，须大于0
}

// 学生请假（PUT/DELETE /tsp/videophone/leave）
type PhoneLeaveSaveQuery struct {
	ImeiSn    string // 设备Imei号
	Id        int64  // 请假id：新增传0由平台分配，传入则为修改（AXD-101 引擎）
	StudentId int64  // 学生id，须大于0且已导入该设备
	StartTime string // 请假开始时间，格式 Y-m-d H:i:s
	EndTime   string // 请假结束时间，格式 Y-m-d H:i:s，须大于开始时间
	Content   string // 请假原因 必填，长度1至200
}

type PhoneLeaveDeleteQuery struct {
	ImeiSn string // 设备Imei号
	Id     int64  // 请假id，须大于0
}

// 家长向学生发送留言（POST /tsp/videophone/message）
type PhoneParentMessageQuery struct {
	ImeiSn    string // 设备Imei号
	Id        int64  // 留言id：传0由平台分配
	ParentId  int64  // 家长id 必须大于0（须为该设备上该学生的家长）
	StudentId int64  // 学生id 必须大于0（须已导入该设备）
	Type      int    // 留言类型：1-文本 2-语音
	Content   string // 文本内容：Type=1时必填，长度不超过200
	AudioUrl  string // 语音文件mp3地址：Type=2时必填，且后缀必须为mp3
}
