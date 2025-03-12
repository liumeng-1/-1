package service

import (
	"gale/utils/eventbus"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

type TradeService struct {
	StallService
}

func NewTradeService(db *mongo.Database, rdb *redis.Client, eventBus *eventbus.EventBus) *TradeService {
	return &TradeService{
		StallService: NewStallService(),
	}
}
