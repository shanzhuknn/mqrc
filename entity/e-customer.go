package entity

type Customer struct {
	Guid     string `json:"guid"`     //客户端全局唯一标识
	Interval int    `json:"interval"` // 返回云端的时间间隔

}

type MqConf struct {
	Ip       string
	Port     int
	User     string
	Tls      int
	PassWord string
	CaPath   string
}
