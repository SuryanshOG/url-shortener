package storage

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Storage struct {
	MongoClient *mongo.Client
	RedisClient *redis.Client
	DBName      string
}

func NewStorage(mongoURI, redisAddr, dbName string) (*Storage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mClient, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	if err := mClient.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("mongodb ping failed: %w", err)
	}

	rClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	if err := rClient.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	log.Println("connected to mongodb and redis")

	return &Storage{
		MongoClient: mClient,
		RedisClient: rClient,
		DBName:      dbName,
	}, nil
}

func (s *Storage) GetCollection(name string) *mongo.Collection {
	return s.MongoClient.Database(s.DBName).Collection(name)
}
