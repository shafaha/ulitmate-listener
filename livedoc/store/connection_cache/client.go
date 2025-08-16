package connection_cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/ultimate-listener/livedoc/models"
)

type redisClient struct {
	client   *redis.Client
	serverID string
}

func NewClient(client *redis.Client, serverID string) (*redisClient, error) {

	return &redisClient{
		client:   client,
		serverID: serverID,
	}, nil
}

func (c *redisClient) AddUserConnection(ctx context.Context, userID, connID string) error {
	conn := models.UserConnection{
		ServerID: c.serverID,
		ConnID:   connID,
	}
	data, err := json.Marshal(conn)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("user:%s:connection", userID)
	return c.client.Set(ctx, key, data, 24*time.Hour).Err()
}

func (c *redisClient) GetUserConnection(ctx context.Context, userID string) (*models.UserConnection, error) {
	key := fmt.Sprintf("user:%s:connection", userID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var conn models.UserConnection
	if err := json.Unmarshal(data, &conn); err != nil {
		return nil, err
	}

	return &conn, nil
}

func (c *redisClient) RemoveUserConnection(ctx context.Context, userID string) error {
	key := fmt.Sprintf("user:%s:connection", userID)
	return c.client.Del(ctx, key).Err()
}

func (c *redisClient) IsUserActive(ctx context.Context, userID string) (bool, error) {
	key := fmt.Sprintf("user:%s:connection", userID)
	exists, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists == 1, nil
}

func (c *redisClient) Close() error {
	return c.client.Close()
}
