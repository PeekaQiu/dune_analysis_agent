package model

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SignalModel struct {
	collection *mongo.Collection
}

func NewSignalModel(db *mongo.Database) SignalModel {
	return SignalModel{collection: db.Collection("signal")}
}

func (m *SignalModel) Insert(ctx context.Context, data *Signal) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	now := time.Now()
	data.CreateAt = now
	data.UpdateAt = now
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *SignalModel) FindOne(ctx context.Context, id string) (*Signal, error) {
	var data Signal
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *SignalModel) FindByTokenAddress(ctx context.Context, address string) (*Signal, error) {
	var data Signal
	err := m.collection.FindOne(ctx, bson.M{"token_address": address}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *SignalModel) FindMany(ctx context.Context, filter bson.M, page, limit int64) ([]*Signal, int64, error) {
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"timestamp": -1})
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*Signal
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, filter)
	return list, count, err
}

func (m *SignalModel) Update(ctx context.Context, data *Signal) error {
	data.UpdateAt = time.Now()
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data})
	return err
}

func (m *SignalModel) UpdatePrice(ctx context.Context, id string, price float64) error {
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{
		"$set": bson.M{
			"price_current": price,
			"update_at":     time.Now(),
		},
	})
	return err
}

func (m *SignalModel) Delete(ctx context.Context, id string) error {
	_, err := m.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (m *SignalModel) FindActiveByTimeRange(ctx context.Context, startTime, endTime int64) ([]*Signal, error) {
	filter := bson.M{
		"status":    SignalStatusActive,
		"timestamp": bson.M{"$gte": startTime, "$lte": endTime},
	}
	cursor, err := m.collection.Find(ctx, filter, options.Find().SetSort(bson.M{"timestamp": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*Signal
	err = cursor.All(ctx, &list)
	return list, err
}

type KOLModel struct {
	collection *mongo.Collection
}

func NewKOLModel(db *mongo.Database) KOLModel {
	return KOLModel{collection: db.Collection("kol")}
}

func (m *KOLModel) Insert(ctx context.Context, data *KOL) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	now := time.Now()
	data.CreateAt = now
	data.UpdateAt = now
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *KOLModel) FindOne(ctx context.Context, id string) (*KOL, error) {
	var data KOL
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *KOLModel) FindByHandle(ctx context.Context, handle string) (*KOL, error) {
	var data KOL
	err := m.collection.FindOne(ctx, bson.M{"handle": handle}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *KOLModel) FindMany(ctx context.Context, filter bson.M, page, limit int64) ([]*KOL, int64, error) {
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"success_rate": -1})
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*KOL
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, filter)
	return list, count, err
}

func (m *KOLModel) Update(ctx context.Context, data *KOL) error {
	data.UpdateAt = time.Now()
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data})
	return err
}

func (m *KOLModel) UpdateStats(ctx context.Context, id string, winRate, avgReturn float64, totalSignals, winCount, lossCount int) error {
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{
		"$set": bson.M{
			"success_rate":  winRate,
			"avg_return":    avgReturn,
			"total_signals": totalSignals,
			"win_count":     winCount,
			"loss_count":    lossCount,
			"update_at":     time.Now(),
		},
	})
	return err
}

func (m *KOLModel) Delete(ctx context.Context, id string) error {
	_, err := m.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

type WalletModel struct {
	collection *mongo.Collection
}

func NewWalletModel(db *mongo.Database) WalletModel {
	return WalletModel{collection: db.Collection("wallet")}
}

func (m *WalletModel) Insert(ctx context.Context, data *Wallet) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	now := time.Now()
	data.CreateAt = now
	data.UpdateAt = now
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *WalletModel) FindOne(ctx context.Context, id string) (*Wallet, error) {
	var data Wallet
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *WalletModel) FindByAddress(ctx context.Context, address string) (*Wallet, error) {
	var data Wallet
	err := m.collection.FindOne(ctx, bson.M{"address": address}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *WalletModel) FindMany(ctx context.Context, filter bson.M, page, limit int64) ([]*Wallet, int64, error) {
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"win_rate": -1})
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*Wallet
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, filter)
	return list, count, err
}

func (m *WalletModel) Update(ctx context.Context, data *Wallet) error {
	data.UpdateAt = time.Now()
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data})
	return err
}

func (m *WalletModel) UpdateStats(ctx context.Context, id string, winRate, totalProfit float64, tradesCount, successTrades int) error {
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{
		"$set": bson.M{
			"win_rate":       winRate,
			"total_profit":   totalProfit,
			"trades_count":   tradesCount,
			"success_trades": successTrades,
			"update_at":      time.Now(),
		},
	})
	return err
}

func (m *WalletModel) Delete(ctx context.Context, id string) error {
	_, err := m.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

type BacktestConfigModel struct {
	collection *mongo.Collection
}

func NewBacktestConfigModel(db *mongo.Database) BacktestConfigModel {
	return BacktestConfigModel{collection: db.Collection("backtest_config")}
}

func (m *BacktestConfigModel) Insert(ctx context.Context, data *BacktestConfig) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	data.CreateAt = time.Now()
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *BacktestConfigModel) FindOne(ctx context.Context, id string) (*BacktestConfig, error) {
	var data BacktestConfig
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *BacktestConfigModel) FindMany(ctx context.Context, page, limit int64) ([]*BacktestConfig, int64, error) {
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"create_at": -1})
	cursor, err := m.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*BacktestConfig
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, bson.M{})
	return list, count, err
}

func (m *BacktestConfigModel) Update(ctx context.Context, data *BacktestConfig) error {
	_, err := m.collection.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data})
	return err
}

func (m *BacktestConfigModel) Delete(ctx context.Context, id string) error {
	_, err := m.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

type BacktestResultModel struct {
	collection *mongo.Collection
}

func NewBacktestResultModel(db *mongo.Database) BacktestResultModel {
	return BacktestResultModel{collection: db.Collection("backtest_result")}
}

func (m *BacktestResultModel) Insert(ctx context.Context, data *BacktestResult) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	data.CreateAt = time.Now()
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *BacktestResultModel) FindOne(ctx context.Context, id string) (*BacktestResult, error) {
	var data BacktestResult
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

func (m *BacktestResultModel) FindByConfigID(ctx context.Context, configID string, page, limit int64) ([]*BacktestResult, int64, error) {
	filter := bson.M{"config_id": configID}
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"create_at": -1})
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*BacktestResult
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, filter)
	return list, count, err
}

func (m *BacktestResultModel) FindMany(ctx context.Context, filter bson.M, page, limit int64) ([]*BacktestResult, int64, error) {
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"create_at": -1})
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*BacktestResult
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, filter)
	return list, count, err
}

func (m *BacktestResultModel) Delete(ctx context.Context, id string) error {
	_, err := m.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

type PriceDataModel struct {
	collection *mongo.Collection
}

func NewPriceDataModel(db *mongo.Database) PriceDataModel {
	return PriceDataModel{collection: db.Collection("price_data")}
}

func (m *PriceDataModel) Insert(ctx context.Context, data *PriceData) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	data.CreateAt = time.Now()
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *PriceDataModel) InsertMany(ctx context.Context, data []*PriceData) error {
	if len(data) == 0 {
		return nil
	}
	now := time.Now()
	docs := make([]interface{}, len(data))
	for i, d := range data {
		if d.ID == "" {
			d.ID = primitive.NewObjectID().Hex()
		}
		d.CreateAt = now
		docs[i] = d
	}
	_, err := m.collection.InsertMany(ctx, docs)
	return err
}

func (m *PriceDataModel) FindByTokenAndTimeRange(ctx context.Context, tokenAddress string, startTime, endTime int64) ([]*PriceData, error) {
	filter := bson.M{
		"token_address": tokenAddress,
		"timestamp":     bson.M{"$gte": startTime, "$lte": endTime},
	}
	cursor, err := m.collection.Find(ctx, filter, options.Find().SetSort(bson.M{"timestamp": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*PriceData
	err = cursor.All(ctx, &list)
	return list, err
}

func (m *PriceDataModel) FindLatestByToken(ctx context.Context, tokenAddress string) (*PriceData, error) {
	var data PriceData
	err := m.collection.FindOne(ctx, bson.M{"token_address": tokenAddress}, options.FindOne().SetSort(bson.M{"timestamp": -1})).Decode(&data)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &data, err
}

type TradeModel struct {
	collection *mongo.Collection
}

func NewTradeModel(db *mongo.Database) TradeModel {
	return TradeModel{collection: db.Collection("trade")}
}

func (m *TradeModel) Insert(ctx context.Context, data *Trade) error {
	if data.ID == "" {
		data.ID = primitive.NewObjectID().Hex()
	}
	data.CreateAt = time.Now()
	_, err := m.collection.InsertOne(ctx, data)
	return err
}

func (m *TradeModel) FindByWalletID(ctx context.Context, walletID string, page, limit int64) ([]*Trade, int64, error) {
	filter := bson.M{"wallet_id": walletID}
	opts := options.Find().SetSkip((page - 1) * limit).SetLimit(limit).SetSort(bson.M{"entry_time": -1})
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var list []*Trade
	if err = cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}

	count, err := m.collection.CountDocuments(ctx, filter)
	return list, count, err
}

func (m *TradeModel) FindBySignalID(ctx context.Context, signalID string) ([]*Trade, error) {
	filter := bson.M{"signal_id": signalID}
	cursor, err := m.collection.Find(ctx, filter, options.Find().SetSort(bson.M{"entry_time": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*Trade
	err = cursor.All(ctx, &list)
	return list, err
}
