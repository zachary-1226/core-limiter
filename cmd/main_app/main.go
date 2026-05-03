package main

import (
	"core-limiter"
	"fmt"
)

func main() {
	offset := limiter.NewRandomOffset(96)
	_, err := limiter.NewEqualizer(96, 16, offset)
	if err != nil {
		fmt.Printf("Error creating limiter: %v\n", err)
		return
	}
	fmt.Println("Zachary 的本地服务已启动，一切正常...")
}
