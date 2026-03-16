package vectorstore

import (
	"AIWorkHelper/internal/model"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SignalKOLIndex         = "signal_kol_relations"
	KOLPerformanceIndex    = "kol_performance"
	WalletPerformanceIndex = "wallet_performance"
	EmbeddingDim           = 1536
)

type RedisVectorStore struct {
	client *redis.Client
}

func NewRedisVectorStore(addr, password string, db int) *RedisVectorStore {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisVectorStore{client: client}
}

func (s *RedisVectorStore) Close() error {
	return s.client.Close()
}

type SignalKOLVector struct {
	SignalID       string    `json:"signalId"`
	KOLID          string    `json:"kolId"`
	KOLHandle      string    `json:"kolHandle"`
	TokenAddress   string    `json:"tokenAddress"`
	TokenSymbol    string    `json:"tokenSymbol"`
	SignalReturn   float64   `json:"signalReturn"`
	KOLSuccessRate float64   `json:"kolSuccessRate"`
	KOLAvgReturn   float64   `json:"kolAvgReturn"`
	Confidence     float64   `json:"confidence"`
	Embedding      []float32 `json:"embedding"`
	Timestamp      int64     `json:"timestamp"`
	CreateAt       time.Time `json:"createAt"`
}

type KOLPerformanceVector struct {
	KOLID       string    `json:"kolId"`
	Handle      string    `json:"handle"`
	Period      string    `json:"period"`
	SignalCount int       `json:"signalCount"`
	WinCount    int       `json:"winCount"`
	TotalReturn float64   `json:"totalReturn"`
	AvgReturn   float64   `json:"avgReturn"`
	MaxReturn   float64   `json:"maxReturn"`
	SuccessRate float64   `json:"successRate"`
	Embedding   []float32 `json:"embedding"`
	UpdateAt    time.Time `json:"updateAt"`
}

type WalletPerformanceVector struct {
	WalletID    string    `json:"walletId"`
	Address     string    `json:"address"`
	WinRate     float64   `json:"winRate"`
	TotalProfit float64   `json:"totalProfit"`
	TradesCount int       `json:"tradesCount"`
	AvgHoldTime float64   `json:"avgHoldTime"`
	Tags        []string  `json:"tags"`
	Embedding   []float32 `json:"embedding"`
	UpdateAt    time.Time `json:"updateAt"`
}

func (s *RedisVectorStore) StoreSignalKOLRelation(ctx context.Context, vector *SignalKOLVector) error {
	key := fmt.Sprintf("%s:%s:%s", SignalKOLIndex, vector.SignalID, vector.KOLID)

	data, err := json.Marshal(vector)
	if err != nil {
		return err
	}

	pipe := s.client.Pipeline()
	pipe.Set(ctx, key, data, 30*24*time.Hour)

	if len(vector.Embedding) > 0 {
		embeddingKey := fmt.Sprintf("%s:embedding:%s", SignalKOLIndex, key)
		embeddingData, _ := json.Marshal(vector.Embedding)
		pipe.Set(ctx, embeddingKey, embeddingData, 30*24*time.Hour)
	}

	scoreKey := fmt.Sprintf("%s:score:%s", SignalKOLIndex, vector.SignalID)
	pipe.ZAdd(ctx, scoreKey, redis.Z{
		Score:  vector.Confidence,
		Member: vector.KOLID,
	})

	_, err = pipe.Exec(ctx)
	return err
}

func (s *RedisVectorStore) FindSimilarSignalKOLRelations(ctx context.Context, signalID string, minConfidence float64) ([]*SignalKOLVector, error) {
	scoreKey := fmt.Sprintf("%s:score:%s", SignalKOLIndex, signalID)

	results, err := s.client.ZRevRangeByScoreWithScores(ctx, scoreKey, &redis.ZRangeBy{
		Min: strconv.FormatFloat(minConfidence, 'f', 2, 64),
		Max: "+inf",
	}).Result()
	if err != nil {
		return nil, err
	}

	relations := make([]*SignalKOLVector, 0, len(results))
	for _, z := range results {
		kolID := z.Member.(string)
		key := fmt.Sprintf("%s:%s:%s", SignalKOLIndex, signalID, kolID)

		data, err := s.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var vector SignalKOLVector
		if err := json.Unmarshal([]byte(data), &vector); err != nil {
			continue
		}

		relations = append(relations, &vector)
	}

	return relations, nil
}

func (s *RedisVectorStore) SearchByKOLPerformance(ctx context.Context, minSuccessRate, minAvgReturn float64, limit int64) ([]*SignalKOLVector, error) {
	pattern := fmt.Sprintf("%s:*", SignalKOLIndex)
	keys, err := s.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	relations := make([]*SignalKOLVector, 0)
	for _, key := range keys {
		if len(relations) >= int(limit) {
			break
		}

		data, err := s.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var vector SignalKOLVector
		if err := json.Unmarshal([]byte(data), &vector); err != nil {
			continue
		}

		if vector.KOLSuccessRate >= minSuccessRate && vector.KOLAvgReturn >= minAvgReturn {
			relations = append(relations, &vector)
		}
	}

	return relations, nil
}

func (s *RedisVectorStore) StoreKOLPerformance(ctx context.Context, vector *KOLPerformanceVector) error {
	key := fmt.Sprintf("%s:%s:%s", KOLPerformanceIndex, vector.KOLID, vector.Period)

	data, err := json.Marshal(vector)
	if err != nil {
		return err
	}

	pipe := s.client.Pipeline()
	pipe.Set(ctx, key, data, 90*24*time.Hour)

	sortedSetKey := fmt.Sprintf("%s:ranking:%s", KOLPerformanceIndex, vector.Period)
	pipe.ZAdd(ctx, sortedSetKey, redis.Z{
		Score:  vector.SuccessRate,
		Member: vector.KOLID,
	})

	_, err = pipe.Exec(ctx)
	return err
}

func (s *RedisVectorStore) GetKOLPerformance(ctx context.Context, kolID, period string) (*KOLPerformanceVector, error) {
	key := fmt.Sprintf("%s:%s:%s", KOLPerformanceIndex, kolID, period)

	data, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var vector KOLPerformanceVector
	if err := json.Unmarshal([]byte(data), &vector); err != nil {
		return nil, err
	}

	return &vector, nil
}

func (s *RedisVectorStore) GetTopKOLs(ctx context.Context, period string, limit int64) ([]*KOLPerformanceVector, error) {
	sortedSetKey := fmt.Sprintf("%s:ranking:%s", KOLPerformanceIndex, period)

	results, err := s.client.ZRevRangeWithScores(ctx, sortedSetKey, 0, limit-1).Result()
	if err != nil {
		return nil, err
	}

	kols := make([]*KOLPerformanceVector, 0, len(results))
	for _, z := range results {
		kolID := z.Member.(string)
		vector, err := s.GetKOLPerformance(ctx, kolID, period)
		if err != nil || vector == nil {
			continue
		}
		kols = append(kols, vector)
	}

	return kols, nil
}

func (s *RedisVectorStore) StoreWalletPerformance(ctx context.Context, vector *WalletPerformanceVector) error {
	key := fmt.Sprintf("%s:%s", WalletPerformanceIndex, vector.WalletID)

	data, err := json.Marshal(vector)
	if err != nil {
		return err
	}

	pipe := s.client.Pipeline()
	pipe.Set(ctx, key, data, 90*24*time.Hour)

	rankingKey := fmt.Sprintf("%s:ranking", WalletPerformanceIndex)
	pipe.ZAdd(ctx, rankingKey, redis.Z{
		Score:  vector.WinRate,
		Member: vector.WalletID,
	})

	profitKey := fmt.Sprintf("%s:profit_ranking", WalletPerformanceIndex)
	pipe.ZAdd(ctx, profitKey, redis.Z{
		Score:  vector.TotalProfit,
		Member: vector.WalletID,
	})

	_, err = pipe.Exec(ctx)
	return err
}

func (s *RedisVectorStore) GetWalletPerformance(ctx context.Context, walletID string) (*WalletPerformanceVector, error) {
	key := fmt.Sprintf("%s:%s", WalletPerformanceIndex, walletID)

	data, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var vector WalletPerformanceVector
	if err := json.Unmarshal([]byte(data), &vector); err != nil {
		return nil, err
	}

	return &vector, nil
}

func (s *RedisVectorStore) GetTopWallets(ctx context.Context, sortBy string, limit int64) ([]*WalletPerformanceVector, error) {
	var sortedSetKey string
	switch sortBy {
	case "profit":
		sortedSetKey = fmt.Sprintf("%s:profit_ranking", WalletPerformanceIndex)
	default:
		sortedSetKey = fmt.Sprintf("%s:ranking", WalletPerformanceIndex)
	}

	results, err := s.client.ZRevRangeWithScores(ctx, sortedSetKey, 0, limit-1).Result()
	if err != nil {
		return nil, err
	}

	wallets := make([]*WalletPerformanceVector, 0, len(results))
	for _, z := range results {
		walletID := z.Member.(string)
		vector, err := s.GetWalletPerformance(ctx, walletID)
		if err != nil || vector == nil {
			continue
		}
		wallets = append(wallets, vector)
	}

	return wallets, nil
}

func (s *RedisVectorStore) VectorSearch(ctx context.Context, index string, queryVector []float32, topK int) ([]string, error) {
	if len(queryVector) == 0 {
		return nil, fmt.Errorf("empty query vector")
	}

	pattern := fmt.Sprintf("%s:embedding:*", index)
	keys, err := s.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	type scoredKey struct {
		key   string
		score float64
	}

	scoredKeys := make([]scoredKey, 0, len(keys))
	for _, key := range keys {
		data, err := s.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var vector []float32
		if err := json.Unmarshal([]byte(data), &vector); err != nil {
			continue
		}

		similarity := cosineSimilarity(queryVector, vector)
		scoredKeys = append(scoredKeys, scoredKey{
			key:   key,
			score: similarity,
		})
	}

	for i := 0; i < len(scoredKeys); i++ {
		for j := i + 1; j < len(scoredKeys); j++ {
			if scoredKeys[j].score > scoredKeys[i].score {
				scoredKeys[i], scoredKeys[j] = scoredKeys[j], scoredKeys[i]
			}
		}
	}

	resultCount := topK
	if resultCount > len(scoredKeys) {
		resultCount = len(scoredKeys)
	}

	results := make([]string, resultCount)
	for i := 0; i < resultCount; i++ {
		results[i] = scoredKeys[i].key
	}

	return results, nil
}

func (s *RedisVectorStore) BatchStoreSignalKOLRelations(ctx context.Context, vectors []*SignalKOLVector) error {
	pipe := s.client.Pipeline()

	for _, vector := range vectors {
		key := fmt.Sprintf("%s:%s:%s", SignalKOLIndex, vector.SignalID, vector.KOLID)

		data, err := json.Marshal(vector)
		if err != nil {
			continue
		}

		pipe.Set(ctx, key, data, 30*24*time.Hour)

		if len(vector.Embedding) > 0 {
			embeddingKey := fmt.Sprintf("%s:embedding:%s", SignalKOLIndex, key)
			embeddingData, _ := json.Marshal(vector.Embedding)
			pipe.Set(ctx, embeddingKey, embeddingData, 30*24*time.Hour)
		}

		scoreKey := fmt.Sprintf("%s:score:%s", SignalKOLIndex, vector.SignalID)
		pipe.ZAdd(ctx, scoreKey, redis.Z{
			Score:  vector.Confidence,
			Member: vector.KOLID,
		})
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (s *RedisVectorStore) DeleteSignalKOLRelation(ctx context.Context, signalID, kolID string) error {
	key := fmt.Sprintf("%s:%s:%s", SignalKOLIndex, signalID, kolID)
	embeddingKey := fmt.Sprintf("%s:embedding:%s", SignalKOLIndex, key)
	scoreKey := fmt.Sprintf("%s:score:%s", SignalKOLIndex, signalID)

	pipe := s.client.Pipeline()
	pipe.Del(ctx, key)
	pipe.Del(ctx, embeddingKey)
	pipe.ZRem(ctx, scoreKey, kolID)

	_, err := pipe.Exec(ctx)
	return err
}

func (s *RedisVectorStore) SyncFromMongoDB(ctx context.Context, signalModel model.SignalModel, kolModel model.KOLModel) error {
	signals, _, err := signalModel.FindMany(ctx, nil, 1, 1000)
	if err != nil {
		return err
	}

	vectors := make([]*SignalKOLVector, 0)
	for _, signal := range signals {
		for _, kolID := range signal.KOLIDs {
			kol, err := kolModel.FindOne(ctx, kolID)
			if err != nil {
				continue
			}

			priceChange := 0.0
			if signal.PriceEntry > 0 {
				priceChange = (signal.PriceCurrent - signal.PriceEntry) / signal.PriceEntry * 100
			}

			confidence := kol.SuccessRate * 0.5
			if priceChange > 0 {
				confidence += 20
			}

			vector := &SignalKOLVector{
				SignalID:       signal.ID,
				KOLID:          kol.ID,
				KOLHandle:      kol.Handle,
				TokenAddress:   signal.TokenAddress,
				TokenSymbol:    signal.TokenSymbol,
				SignalReturn:   priceChange,
				KOLSuccessRate: kol.SuccessRate,
				KOLAvgReturn:   kol.AvgReturn,
				Confidence:     confidence,
				Embedding:      kol.Embedding,
				Timestamp:      signal.Timestamp,
				CreateAt:       time.Now(),
			}

			vectors = append(vectors, vector)
		}
	}

	if len(vectors) > 0 {
		return s.BatchStoreSignalKOLRelations(ctx, vectors)
	}

	return nil
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	dotProduct := 0.0
	normA := 0.0
	normB := 0.0

	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i] * b[i])
		normA += float64(a[i] * a[i])
		normB += float64(b[i] * b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
