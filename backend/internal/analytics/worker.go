package analytics

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/suryanshog/url-shortener/internal/storage"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func StartWorker(store *storage.Storage) {
	go func() {
		for {
			time.Sleep(10 * time.Second)
			flush(store)
		}
	}()
}

func flush(store *storage.Storage) {
	ctx := context.Background()
	events, err := store.RedisClient.LRange(ctx, "analytics", 0, -1).Result()
	if err != nil || len(events) == 0 {
		return
	}
	store.RedisClient.LTrim(ctx, "analytics", int64(len(events)), -1)
	var docs []interface{}
	for _, e := range events {
		parts := strings.Split(e, "i")
		if len(parts) < 4 {
			continue
		}
		docs = append(docs, bson.M{
			"short_code": parts[0],
			"ip":         parts[1],
			"user_agent": parts[2],
			"timestamp":  parts[3],
		})
	}
	if len(docs) > 0 {
		_, err := store.GetCollection("analytics").InsertMany(ctx, docs)
		if err != nil {
			log.Println("Bulk insert failed : ", err)
		} else {
			log.Printf("Flushed %d analytics events into the mongodb", len(docs))
		}
	}
}
