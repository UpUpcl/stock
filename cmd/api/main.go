package main

import (
	"daily/stock/internal/app"
	"log"
)

func main() {
	// 配置文件路径
	configPath := "configs/config.yaml"

	// 如果指定了环境变量，则使用环境变量中的配置路径
	// if cfgPath := os.Getenv("CONFIG_PATH"); cfgPath != "" {
	// 	configPath = cfgPath
	// }

	// 创建应用程序
	application, err := app.New(configPath)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	// 运行应用程序
	if err := application.Run(); err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}
}
