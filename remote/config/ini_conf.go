package config

import (
	"github.com/BurntSushi/toml"
	"gopkg.in/natefinch/lumberjack.v2"
	"mqrc/entity"
	"mqrc/utils/log"
)

type Config struct {
	Log      *log.LogE        `yaml:"log"`
	Customer *entity.Customer `toml:"customer"`
	Mq       *entity.MqConf   `toml:"mq"`
}

var (
	Conf = &Config{
		Log: &log.LogE{
			Out:             "file",
			Level:           "debug",
			Fmt:             "text",
			JsonPrettyPrint: false,
			OutColor:        true,
			ReportCaller:    true,
			TimestampFormat: "2006-01-02 15:04:05.000000",
			FileConf: &lumberjack.Logger{
				MaxSize:    2, //缩小每个文件体积
				MaxAge:     15,
				MaxBackups: 30,
				LocalTime:  true,
				Compress:   false,
			},
		},
	}
)

func initLog() {

	//pwd, _ := os.Getwd()
	Conf.Log.FileConf.Filename = "/home/jpkj/remote/logs/remote.log"
	log.InitLogger(Conf.Log)

}

func InitConfig() {

	log.Info("------Controlled Start----------")

	//初始化配置文件
	_, err := toml.DecodeFile("/home/jpkj/conf/conf.toml", &Conf)
	//_, err := toml.DecodeFile("D:\\JuPeng\\06gitlab-code\\acp\\conf\\conf.toml", &Conf)
	if err != nil {
		log.Error("配置文件出错，err:", err)
		panic(err)
	} else {

		log.Info(">> 读取配置文件成功.")
		log.Debugf("Conf.Mq: %+v", Conf.Mq)
		log.Debugf("Conf.Customer: %+v", Conf.Customer)

	}

}

func init() {
	initLog()
	InitConfig()
}
