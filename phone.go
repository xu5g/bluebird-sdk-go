package tspsdk

import (
	"encoding/json"
	"github.com/xu5g/bluebird-sdk-go/v2/query"
	"github.com/xu5g/bluebird-sdk-go/v2/result"
	"github.com/xu5g/bluebird-sdk-go/v2/util"
)

type Phone struct {
	Cfg *Config
}

// 视频话机统一接口（/tsp/videophone/*）：TSP 按设备自动路由 AXD-101 / 开架易引擎
func (p *Phone) request(method, path string, data map[string]interface{}) *result.Result {
	res, err := p.Cfg.HttpClient.SetMethod(method).SetUrl(p.Cfg.HttpClient.GateWay + path).SetData(data).HttpRequest()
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

// 设置学生信息（添加/修改共用，删除学生用 DeletePhoneStudents）
func (p *Phone) SetPhoneStudents(query *query.PhoneStudentSetQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn":  query.ImeiSn,
		"students": query.Students,
	}
	return p.request("put", util.TspVideophoneStudent, data)
}

// 删除学生（PUT 是添加/修改语义，已删学生不会被快照覆盖，必须显式删除）
func (p *Phone) DeletePhoneStudents(query *query.PhoneStudentDeleteQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn":     query.ImeiSn,
		"student_ids": query.StudentIds,
	}
	return p.request("delete", util.TspVideophoneStudent, data)
}

// 设置家长关系（添加/修改共用，删除用 DeletePhoneParents）
func (p *Phone) SetPhoneParents(query *query.PhoneParentSetQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn": query.ImeiSn,
		"parents": query.Parents,
	}
	return p.request("put", util.TspVideophoneParent, data)
}

// 删除家长（删除该家长在该设备上的全部关系行）
func (p *Phone) DeletePhoneParents(query *query.PhoneParentDeleteQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn":    query.ImeiSn,
		"parent_ids": query.ParentIds,
	}
	return p.request("delete", util.TspVideophoneParent, data)
}

// 发布/修改学校通知
func (p *Phone) SetPhoneNotice(query *query.PhoneNoticeSaveQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn":   query.ImeiSn,
		"id":        query.Id,
		"title":     query.Title,
		"image_url": query.ImageUrl,
		"content":   query.Content,
	}
	return p.request("put", util.TspVideophoneNotice, data)
}

// 删除学校通知
func (p *Phone) DeletePhoneNotice(query *query.PhoneNoticeDeleteQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn": query.ImeiSn,
		"id":      query.Id,
	}
	return p.request("delete", util.TspVideophoneNotice, data)
}

// 发布/修改学生请假
func (p *Phone) SetPhoneLeave(query *query.PhoneLeaveSaveQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn":    query.ImeiSn,
		"id":         query.Id,
		"student_id": query.StudentId,
		"start_time": query.StartTime,
		"end_time":   query.EndTime,
		"content":    query.Content,
	}
	return p.request("put", util.TspVideophoneLeave, data)
}

// 删除学生请假
func (p *Phone) DeletePhoneLeave(query *query.PhoneLeaveDeleteQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn": query.ImeiSn,
		"id":      query.Id,
	}
	return p.request("delete", util.TspVideophoneLeave, data)
}

// 家长向学生发送留言（type=1 文本传 content，type=2 语音传 audio_url 且必须为 mp3）
func (p *Phone) SendPhoneMessage(query *query.PhoneParentMessageQuery) *result.Result {
	data := map[string]interface{}{
		"imei_sn":    query.ImeiSn,
		"id":         query.Id,
		"parent_id":  query.ParentId,
		"student_id": query.StudentId,
		"type":       query.Type,
		"content":    query.Content,
		"audio_url":  query.AudioUrl,
	}
	return p.request("post", util.TspVideophoneMessage, data)
}
