package query

// LED显示屏-内码文字下发（tsp.display.text，POST /tsp/display/text）
// 晟昊(shled)控制卡：版面(区域/表格骨架/固定内容)由厂商编辑软件制作烧卡，平台只按素材UID更新模板中内码文字区域
// 多条 Texts 逐帧下发（每条一个0x31帧，同UID后发替换前发）；高频刷新必须用默认RAM模式(Storage=0)
type DisplaySetTextQuery struct {
	ImeiSn string            // 设备号（控制卡8字节内部码hex大写，即平台建档imei_sn），必填，长度不超过20
	Texts  []DisplayTextItem // 内码文字列表，必填
}

// DisplayTextItem 内码文字单条参数
type DisplayTextItem struct {
	Uid     string // 9位素材UID（编辑软件模板中内码文字素材的UID），必填
	Content string // 显示内容(UTF-8，引擎转GB2312，生僻字/emoji报错；GB2312字节≤1KB)，必填
	Style   int    // 显示方式1-16: 1右向左移动/2左向右移动/.../9立即显示(静止)/14闪烁，0默认9
	Speed   int    // 移动速度0-8，越大越慢，默认0
	Stay    int    // 停留时间0-255(单位5秒，0不停留)，默认0
	Color   int    // 颜色：1红 2绿 3黄 4蓝 5紫 6青 7白，0默认1
	Font    int    // 高4位字体(1宋2楷3黑4隶5行) 低4位字号(0-12号/1-16号/.../7-96号)，0默认0x11(宋体16)
	Storage int    // 存储方式：0默认掉电不保存(RAM,可高频刷新) 1掉电保存(flash,频繁写入损坏存储芯片，仅低频长期通知用)
}

// LED显示屏-开关屏（tsp.display.screen，POST /tsp/display/screen）
// 晟昊(shled)控制卡：0x51 开启显示 / 0x52 熄灭显示
type DisplaySetScreenQuery struct {
	ImeiSn string // 设备号（控制卡8字节内部码hex大写，即平台建档imei_sn），必填，长度不超过20
	On     int    // 1开启显示(亮屏) 0熄灭显示(息屏)，必填
}
