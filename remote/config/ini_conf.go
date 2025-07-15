package config

import (
	"fmt"
	"github.com/BurntSushi/toml"
	"gopkg.in/natefinch/lumberjack.v2"
	"mqrc/entity"
	"mqrc/utils/log"
	"os"
	"path/filepath"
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

	// 获取当前可执行文件的绝对路径
	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("Failed to get executable path:", err)
		os.Exit(1)
	}

	// 获取程序所在目录
	exeDir := filepath.Dir(exePath)

	// 拼接配置文件和日志目录（使用绝对路径）
	configPath := filepath.Join(exeDir, "config.yaml")
	logDir := filepath.Join(exeDir, "logs")

	fmt.Printf("Config file: %s\n", configPath)
	fmt.Printf("Log directory: %s\n", logDir)

	// 确保日志目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Failed to create log directory: %v", err)
	}

	//pwd, _ := os.Getwd()
	Conf.Log.FileConf.Filename = logDir
	log.InitLogger(Conf.Log)

}

func InitConfig() {

	log.Debug("---remote--0630 is run...")

	//初始化配置文件
	_, err := toml.DecodeFile("../conf/conf.toml", &Conf)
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
	//initLog()
	//InitConfig()

	// 获取当前可执行文件的绝对路径
	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("Failed to get executable path:", err)
		os.Exit(1)
	}

	//fmt.Println("01 exePath:", exePath)

	// 获取程序所在目录
	exeDir := filepath.Dir(exePath)

	// 拼接配置文件和日志目录（使用绝对路径）
	configPath := filepath.Join(exeDir, "conf.toml")
	logDir := filepath.Join(exeDir, "logs")
	//
	//fmt.Printf("Config file: %s\n", configPath)
	//fmt.Printf("Log directory: %s\n", logDir)

	Conf.Log.FileConf.Filename = logDir + "/remote.log"
	log.InitLogger(Conf.Log)

	//初始化配置文件
	_, err = toml.DecodeFile(configPath, &Conf)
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
