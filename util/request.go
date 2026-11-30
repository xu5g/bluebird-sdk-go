package util

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
	"strings"
	"time"
)

type Request struct {
	GateWay string
	Token   string
	AppKey  string
	Secret  string
	Method  string
	Url     string
	Data    []interface{}
	Timeout time.Duration
}

func (p *Request) SetMethod(method string) *Request {
	p.Method = strings.ToLower(method)
	return p
}

func (p *Request) SetUrl(url string) *Request {
	p.Url = url
	return p
}
func (p *Request) SetData(data ...interface{}) *Request {
	p.Data = data
	return p
}

func (p *Request) SetTimeout(timeout time.Duration) *Request {
	p.Timeout = timeout
	return p
}

// clientTimeout per-request 超时覆盖（如海纳触发接口需 >5s），未设置时维持全局默认 5s
func (p *Request) clientTimeout() time.Duration {
	if p.Timeout > 0 {
		return p.Timeout
	}
	return 5 * time.Second
}

func (p *Request) HttpRequest() (*gjson.Json, error) {
	if p.Method == "get" {
		return p.get()
	} else if p.Method == "post" {
		return p.post()
	} else if p.Method == "put" {
		return p.put()
	} else if p.Method == "delete" {
		return p.delete()
	}
	return nil, nil
}

/**
 * @Desc GET
 */
func (p *Request) get() (*gjson.Json, error) {
	client := g.Client()
	client.SetTimeout(p.clientTimeout())
	if p.Token != "" {
		client.SetHeader("token", p.Token)
	}
	client.SetHeader("sdkversion", SdkVersion)
	client.SetHeader("transid", fmt.Sprintf("%s%s%s", p.AppKey, gtime.Now().Format("YmdHis"), grand.Digits(12)))

	res, err := client.Get(context.TODO(), p.Url)

	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		return nil, errors.New(res.Status)
	}

	con := res.ReadAllString()
	json := gjson.New(con)
	status := json.Get("status").String()
	message := json.Get("message").String()
	if status == "0" {
		return json, nil
	} else {
		return nil, errors.New(message)
	}
}

/**
 * @Desc POST
 */
func (p *Request) post() (*gjson.Json, error) {
	client := g.Client()
	client.SetTimeout(p.clientTimeout())
	if p.Token != "" {
		client.SetHeader("token", p.Token)
	}
	client.SetHeader("sdkversion", SdkVersion)
	client.SetHeader("transid", fmt.Sprintf("%s%s%s", p.AppKey, gtime.Now().Format("YmdHis"), grand.Digits(12)))

	res, err := client.Post(context.TODO(), p.Url, p.Data)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		return nil, errors.New(res.Status)
	}
	context := res.ReadAllString()
	json := gjson.New(context)
	status := json.Get("status").String()
	message := json.Get("message").String()
	if status == "0" {
		return json, nil
	} else {
		return nil, errors.New(message)
	}
}

/**
 * @Desc PUT
 */
func (p *Request) put() (*gjson.Json, error) {
	client := g.Client()
	client.SetTimeout(p.clientTimeout())
	if p.Token != "" {
		client.SetHeader("token", p.Token)
	}
	client.SetHeader("sdkversion", SdkVersion)
	client.SetHeader("transid", fmt.Sprintf("%s%s%s", p.AppKey, gtime.Now().Format("YmdHis"), grand.Digits(12)))

	res, err := client.Put(context.TODO(), p.Url, p.Data)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		return nil, errors.New(res.Status)
	}
	context := res.ReadAllString()
	json := gjson.New(context)
	status := json.Get("status").String()
	message := json.Get("message").String()
	if status == "0" {
		return json, nil
	} else {
		return nil, errors.New(message)
	}
}

/**
 * @Desc DELETE
 */
func (p *Request) delete() (*gjson.Json, error) {
	client := g.Client()
	client.SetTimeout(p.clientTimeout())
	if p.Token != "" {
		client.SetHeader("token", p.Token)
	}
	client.SetHeader("sdkversion", SdkVersion)
	client.SetHeader("transid", fmt.Sprintf("%s%s%s", p.AppKey, gtime.Now().Format("YmdHis"), grand.Digits(12)))

	res, err := client.Delete(context.TODO(), p.Url, p.Data)

	//if res.StatusCode != 200 {
	//	return nil, errors.New(res.Status)
	//}
	if err != nil {
		return nil, err
	}
	context := res.ReadAllString()
	json := gjson.New(context)
	status := json.Get("status").String()
	message := json.Get("message").String()
	if status == "0" {
		return json, nil
	} else {
		return nil, errors.New(message)
	}
}
