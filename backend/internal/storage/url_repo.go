package storage

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type URLModel struct {
	ID          string    `bson:"_id,omitempty"`
	OriginalURL string    `bson:"original_url" json:"original_url"`
	ShortCode   string    `bson:"short_code" json:"short_code"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
}

type URLStats struct {
	TotalClicks int64                    `json:"total_clicks"`
	LastClicks  []map[string]interface{} `json:"last_clicks"`
}

func (s *Storage) SaveURL(ctx context.Context, shortCode, originalURL string) error {
	if shortCode == "" || originalURL == "" {
		return fmt.Errorf("shortCode and originalURL cannot be empty")
	}

	urlData := URLModel{
		ID:          shortCode,
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		CreatedAt:   time.Now().UTC(),
	}

	collection := s.GetCollection("urls")

	_, err := collection.InsertOne(ctx, urlData)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("short code already exists")
		}
		return err
	}

	if err := s.RedisClient.Set(ctx, "url:"+shortCode, originalURL, 24*time.Hour).Err(); err != nil {
		log.Println("warning: failed to cache url:", err)
	}

	return nil
}

func (s *Storage) GetURL(ctx context.Context, shortCode string) (string, error) {
	val, err := s.RedisClient.Get(ctx, "url:"+shortCode).Result()
	if err == nil {
		return val, nil
	}
	if err != redis.Nil {
		return "", err
	}
	var result URLModel
	collection := s.GetCollection("urls")
	err = collection.FindOne(ctx, bson.M{"_id": shortCode}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", fmt.Errorf("url not found")
		}
		return "", err
	}

	if err := s.RedisClient.Set(ctx, "url:"+shortCode, result.OriginalURL, 24*time.Hour).Err(); err != nil {
		log.Println("warning: failed to cache:", err)
	}

	return result.OriginalURL, nil
}

func (s *Storage) GetURLStats(ctx context.Context, shortCode string) (*URLStats, error) {
	collection := s.GetCollection("analytics")
	total, err := collection.CountDocuments(ctx, bson.M{"short_code": shortCode})
	if err != nil {
		return &URLStats{}, err
	}
	cursor, err := collection.Find(ctx, bson.M{"short_code": shortCode}, options.Find().SetLimit(5).SetSort(bson.M{"timestamp": -1}))
	var lastClicks []map[string]interface{}
	if err == nil {
		cursor.All(ctx, &lastClicks)
	}
	return &URLStats{
		TotalClicks: total,
		LastClicks:  lastClicks,
	}, nil
}
