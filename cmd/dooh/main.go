package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/adortb/adortb-dooh/internal/api"
	"github.com/adortb/adortb-dooh/internal/auction"
	"github.com/adortb/adortb-dooh/internal/campaign"
	"github.com/adortb/adortb-dooh/internal/playout"
	"github.com/adortb/adortb-dooh/internal/screen"
	"github.com/adortb/adortb-dooh/internal/store"
)

func main() {
	cfg := loadConfig()

	db, err := store.NewDB(cfg.databaseURL)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	screenReg := screen.NewRegistry(db)
	campaignRepo := campaign.NewRepository(db)
	scheduler := playout.NewScheduler(db)
	auctionSvc := auction.NewSlotAuction(screenReg, campaignRepo)
	handler := api.NewHandler(screenReg, campaignRepo, auctionSvc, scheduler)
	srv := api.NewServer(cfg.port, handler)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("adortb-dooh DOOH 服务启动，端口 :%d", cfg.port)
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器错误: %v", err)
		}
	}()

	<-sigCh
	log.Println("收到停机信号，优雅退出...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("停机错误: %v", err)
	}
	log.Println("服务已停止")
}

type config struct {
	port        int
	databaseURL string
}

func loadConfig() config {
	port := 8099
	if v := os.Getenv("DOOH_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &port)
	}
	return config{
		port:        port,
		databaseURL: os.Getenv("DATABASE_URL"),
	}
}
