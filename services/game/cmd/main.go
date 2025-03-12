//go:build amd64
// +build amd64

package main

import (
	"context"
	"fmt"
	"gale/conf"
	"gale/engine"
	"gale/log"
	"gale/utils/eventbus"
	"os"
	"os/signal"
	"runtime"

	accountHandler "server/services/game/internal/modules/account/handler"
	account "server/services/game/internal/modules/account/service"
	itemHandler "server/services/game/internal/modules/item/handler"
	item "server/services/game/internal/modules/item/service"
	petHandler "server/services/game/internal/modules/pet/handler"
	pet "server/services/game/internal/modules/pet/service"
	playerHandler "server/services/game/internal/modules/player/handler"
	player "server/services/game/internal/modules/player/service"
	socialHandler "server/services/game/internal/modules/social/handler"
	social "server/services/game/internal/modules/social/service"
	worldHandler "server/services/game/internal/modules/world/handler"
	world "server/services/game/internal/modules/world/service"
	"server/services/game/internal/pb"

	"server/services/game/internal/common/config"
	"server/services/game/internal/common/datatable"

	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// 1. 加载配置
	cfg := new(config.Config)
	if err := conf.LoadAndWatch("configs/game.yaml", cfg); err != nil {
		panic("加载配置失败: " + err.Error())
	}
	if err := cfg.Validate(); err != nil {
		panic("配置验证失败: " + err.Error())
	}

	//加载表格数据
	log.Info("开始加载数据表...")
	if cfg.Game.DataTablePath == "" {
		log.Error("数据表路径未配置")
		panic("数据表路径未配置")
	}

	if err := datatable.LoadTables(cfg.Game.DataTablePath); err != nil {
		log.Errorf("加载表格数据失败: %v", err)
		panic("加载表格数据失败: " + err.Error())
	}

	// 3. 监听信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// 4. 创建并启动服务器(非阻塞)
	galeEngine, err := engine.NewGaleEngine()
	if err != nil {
		panic(fmt.Sprintf("创建引擎失败: %v", err))
	}

	//启动心跳检测
	galeEngine.StartHeartBeatWithOption(5*time.Second, &engine.HeartBeatOption{
		HeartBeatFunc:  HeartBeatMsg,
		RouterSlices:   []engine.RouterHandler{HeatBeatHandle},
		HeartBeatMsgID: 1,
	})

	errCh := make(chan error, 1)
	// 5. 注册模块
	registerModules(cfg, galeEngine)
	go func() {
		if err := galeEngine.Start(); err != nil {
			log.Errorf("服务启动失败: %v", err)
			errCh <- err
		}
	}()

	// 5. 等待信号或错误
	select {
	case sig := <-sigCh:
		log.Infof("收到信号: %v, 开始关闭游戏服务器", sig)
	case err := <-errCh:
		log.Errorf("服务器运行出错: %v", err)
	}

	// 6. 优雅关闭
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	galeEngine.Stop(shutdownCtx)

}

// printMemUsage 打印当前内存使用情况
func printMemUsage(stage string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 转换为MB以便于阅读
	allocMB := float64(m.Alloc) / 1024 / 1024
	totalAllocMB := float64(m.TotalAlloc) / 1024 / 1024
	sysMB := float64(m.Sys) / 1024 / 1024

	log.Debugf("[内存统计] %s: 当前分配: %.2fMB, 总分配: %.2fMB, 系统: %.2fMB, GC次数: %d",
		stage, allocMB, totalAllocMB, sysMB, m.NumGC)
}

func registerModules(cfg *config.Config, galeEngine *engine.GaleEngine) {
	// 初始化前的内存使用
	printMemUsage("初始化前")

	// 1. 初始化MongoDB
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(cfg.MongoConfig.Uri).
		SetMaxPoolSize(uint64(cfg.MongoConfig.MaxPoolSize)).
		SetTimeout(cfg.MongoConfig.Timeout))
	if err != nil {
		panic(fmt.Sprintf("连接MongoDB失败: %v", err))
	}
	mongoDatabase := mongoClient.Database(cfg.MongoConfig.Database)

	// 2. 初始化Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.RedisConfig.Host, cfg.RedisConfig.Port),
		Password:     cfg.RedisConfig.Password,
		DB:           cfg.RedisConfig.Db,
		PoolSize:     cfg.RedisConfig.PoolSize,
		ReadTimeout:  time.Second * 2,
		WriteTimeout: time.Second * 2,
	})

	// 验证连接
	if err := mongoClient.Ping(context.Background(), nil); err != nil {
		panic(fmt.Sprintf("MongoDB连接测试失败: %v", err))
	}
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		panic(fmt.Sprintf("Redis连接测试失败: %v", err))
	}

	printMemUsage("数据库连接后")

	//event
	eventbus := eventbus.New()

	// 4. 创建服务
	accountService := account.NewAccountService(mongoDatabase, redisClient)
	printMemUsage("账号服务初始化后")

	playerService := player.NewPlayerService(mongoDatabase, redisClient, eventbus)
	printMemUsage("玩家服务初始化后")

	itemService := item.NewItemService(mongoDatabase, redisClient, eventbus)
	printMemUsage("物品服务初始化后")

	petService := pet.NewPetService(mongoDatabase, redisClient, eventbus)
	printMemUsage("宠物服务初始化后")

	worldService := world.NewWorldService(eventbus)
	printMemUsage("世界服务初始化后")

	// 手动触发GC，确保内存统计准确
	runtime.GC()
	printMemUsage("社交服务初始化前")

	socialService := social.NewSocialService(mongoDatabase, redisClient, eventbus)
	printMemUsage("社交服务初始化后")

	// 5. 创建处理器
	accountHandler := accountHandler.NewAccountHandler(accountService, playerService, itemService, petService, &cfg.Game.Version)
	playerHandler := playerHandler.NewPlayerHandler(playerService)
	itemHandler := itemHandler.NewItemHandler(itemService)
	petHandler := petHandler.NewPetHandler(petService, playerService)
	worldHandler := worldHandler.NewWorldHandler(worldService)
	socialHandler := socialHandler.NewSocialHandler(socialService, playerService, worldService)

	printMemUsage("所有处理器初始化后")

	// 6. 注册路由
	accountHandler.RegisterRouter(galeEngine)
	playerHandler.RegisterRouter(galeEngine)
	itemHandler.RegisterRouter(galeEngine)
	petHandler.RegisterRouter(galeEngine)
	worldHandler.RegisterRouter(galeEngine)
	socialHandler.RegisterRouter(galeEngine)

	// 设置连接关闭回调
	galeEngine.SetOnConnClose(func(conn engine.Connection) {
		playerID, ok := conn.GetPlayerID()
		if !ok {
			return
		}
		playerService.PlayerLogout(context.Background(), playerID)
	})

	printMemUsage("游戏启动后")
}

// 心跳消息
func HeartBeatMsg(conn engine.Connection) error {
	msg := pb.HeartBeatBoth{
		Timestamp: time.Now().Unix(),
	}

	return conn.SendProtoMsg(uint32(pb.MsgID_MSG_HeartBeatBoth), &msg)
}

// 心跳消息处理
func HeatBeatHandle(req engine.Request) {
	log.Infof("收到心跳消息, MsgID = %+v, Data = %s",
		req.GetMsgID(), string(req.GetData()))
}
