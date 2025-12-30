package read_repository

import (
	"context"
	"encoding/json"
	"time"

	"ecom/products-service/internal/core/domain"
	"ecom/products-service/internal/core/port"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisProductRepository struct {
	next        port.ProductRepository
	redisClient *redis.Client
}

func NewRedisProductRepository(next port.ProductRepository, redisClient *redis.Client) port.ProductRepository {
	return &RedisProductRepository{
		next:        next,
		redisClient: redisClient,
	}
}

func (r *RedisProductRepository) getCacheKey(id uuid.UUID) string {
	return "product:" + id.String()
}

func (r *RedisProductRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	// 1. Try to get from cache first
	key := r.getCacheKey(id)
	val, err := r.redisClient.Get(ctx, key).Result()
	if err == nil {
		// Found in cache
		p := &domain.Product{}
		if json.Unmarshal([]byte(val), p) == nil {
			return p, nil
		}
	}

	// 2. If not in cache, get from the main repository
	product, err := r.next.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, nil // Not found
	}

	// 3. Store the result in cache for next time
	jsonData, err := json.Marshal(product)
	if err == nil {
		r.redisClient.Set(ctx, key, jsonData, time.Minute*10) // Cache for 10 minutes
	}

	return product, nil
}

func (r *RedisProductRepository) Save(ctx context.Context, product *domain.Product) error {
	// 1. Save to the main repository first
	if err := r.next.Save(ctx, product); err != nil {
		return err
	}

	// 2. Invalidate (delete) the cache to avoid stale data
	key := r.getCacheKey(product.ID)
	r.redisClient.Del(ctx, key)

	return nil
}

func (r *RedisProductRepository) FindAll(ctx context.Context) ([]*domain.Product, error) {
	products, err := r.next.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, product := range products {
		key := r.getCacheKey(product.ID)
		jsonData, err := json.Marshal(product)
		if err == nil {
			r.redisClient.Set(ctx, key, jsonData, time.Minute*10) // Cache for 10 minutes
		}
	}
	return products, nil
}
