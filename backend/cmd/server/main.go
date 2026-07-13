package main

import (
	"log"

	"vip-system/internal/app"
)

func main() {
	// 入口尽量保持简洁，便于后续加多进程/多命令（如 migrate、seed 等）
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
