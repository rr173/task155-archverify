package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"task155-archverify/internal/api"
	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dbPath := flag.String("db", "archverify.db", "SQLite 数据库路径")
	smoke := flag.Bool("smoke-test", false, "运行自检，健康则退出码 0")
	flag.Parse()
	// 兼容 docker 调用把二进制路径作为首个位置参数的情况（flag.Parse 遇首个
	// 非 - 参数即停止解析，会导致 --smoke-test 不生效）。
	for _, a := range os.Args[1:] {
		if a == "--smoke-test" || a == "-smoke-test" {
			*smoke = true
		}
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc := service.NewService(st)
	srv := api.New(svc)

	if *smoke {
		if _, err := svc.Stats(); err != nil {
			fmt.Fprintln(os.Stderr, "smoke-test FAILED:", err)
			os.Exit(1)
		}
		fmt.Println("smoke-test OK")
		os.Exit(0)
	}

	log.Printf("档案脱敏发布核验服务监听于 %s", *addr)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatalf("server: %v", err)
	}
}
