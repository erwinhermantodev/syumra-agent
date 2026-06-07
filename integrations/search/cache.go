// Package search — cache.go provides a MongoDB-backed search result cache
// with a 24-hour TTL to reduce redundant web searches.
// Integration Layer — no business logic.
package search

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CacheEntry represents a cached search result set in MongoDB.
type CacheEntry struct {
	Query     string    `bson:"query"`
	Results   []Result  `bson:"results"`
	CreatedAt time.Time `bson:"created_at"`
}

var cacheCol *mongo.Collection

// InitSearchCache connects to MongoDB and creates the search_cache collection
// with a 24-hour TTL index on created_at.
func init() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Printf("search_cache: failed to connect to mongo: %v", err)
		return
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Printf("search_cache: mongo ping failed: %v", err)
		return
	}

	cacheCol = client.Database("syumra").Collection("search_cache")

	// Create TTL index — documents expire 24 hours after created_at
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "created_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(24 * 3600),
	}
	_, err = cacheCol.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Printf("search_cache: failed to create TTL index: %v", err)
	} else {
		log.Println("search_cache: connected to MongoDB, TTL index ready")
	}
}

// GetCache looks up cached search results for the given query.
// Returns the cached results and true if found, or nil and false otherwise.
func GetCache(query string) ([]Result, bool) {
	if cacheCol == nil {
		return nil, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var entry CacheEntry
	err := cacheCol.FindOne(ctx, bson.M{"query": strings.ToLower(query)}).Decode(&entry)
	if err != nil {
		return nil, false
	}
	return entry.Results, true
}

// SetCacheAsync saves search results to the cache asynchronously.
// This is called in a goroutine so it doesn't block the search response.
func SetCacheAsync(query string, results []Result) {
	go func() {
		if cacheCol == nil {
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		entry := CacheEntry{
			Query:     strings.ToLower(query),
			Results:   results,
			CreatedAt: time.Now(),
		}
		opts := options.Update().SetUpsert(true)
		_, err := cacheCol.UpdateOne(
			ctx,
			bson.M{"query": entry.Query},
			bson.M{"$set": entry},
			opts,
		)
		if err != nil {
			log.Printf("search_cache: set failed for %q: %v", query, err)
		}
	}()
}
