package svc

import (
	"AIWorkHelper/internal/config"
	"AIWorkHelper/internal/middleware"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/vectorstore"
	"AIWorkHelper/pkg/langchain/callbackx"
	"AIWorkHelper/pkg/mongoutil"
	"AIWorkHelper/pkg/token"
	"context"
	"errors"

	"gitee.com/dn-jinmin/tlog"
	"github.com/tmc/langchaingo/callbacks"
	"github.com/tmc/langchaingo/llms/openai"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrAuth = errors.New("不具有权限")

type ServiceContext struct {
	Config config.Config

	Mongo               *mongo.Database
	UserModel           model.UserModel
	DepartmentModel     model.DepartmentModel
	DepartmentUserModel model.DepartmentUserModel
	TodoModel           model.TodoModel
	UserTodoModel       model.UserTodoModel
	TodoRecordModel     model.TodoRecordModel
	ApprovalModel       model.ApprovalModel
	ChatLogModel        model.ChatLogModel
	GroupMemberModel    model.GroupMemberModel

	SignalModel         model.SignalModel
	KOLModel            model.KOLModel
	WalletModel         model.WalletModel
	BacktestConfigModel model.BacktestConfigModel
	BacktestResultModel model.BacktestResultModel
	PriceDataModel      model.PriceDataModel
	TradeModel          model.TradeModel

	VectorStore *vectorstore.RedisVectorStore

	Jwt *middleware.Jwt

	LLMs      *openai.LLM
	Callbacks callbacks.Handler

	Auth func(ctx context.Context) error
}

func NewServiceContext(c config.Config) (*ServiceContext, error) {
	mongoDb, err := mongoutil.MongodbDatabase(&mongoutil.MongodbConfig{
		User:     c.Mongo.User,
		Password: c.Mongo.Password,
		Hosts:    c.Mongo.Hosts,
		Port:     c.Mongo.Port,
		Database: c.Mongo.Database,
	})
	if err != nil {
		return nil, err
	}

	logger := tlog.NewLogger()
	callbackHandlers := callbacks.CombiningHandler{
		Callbacks: []callbacks.Handler{
			callbackx.NewLogHandler(logger),
			callbackx.NewTitTokenHandle(logger),
		}}

	opts := []openai.Option{
		openai.WithBaseURL(c.Langchain.Url),
		openai.WithToken(c.Langchain.ApiKey),
		openai.WithCallback(callbackHandlers),
		openai.WithEmbeddingModel("text-embedding-v3"),
		openai.WithModel("qwen3-max-preview"),
	}

	llm, err := openai.New(opts...)
	if err != nil {
		return nil, err
	}

	vectorStore := vectorstore.NewRedisVectorStore(c.Redis.Addr, "", 0)

	userModel := model.NewUserModel(mongoDb)

	svc := &ServiceContext{
		Config:              c,
		Mongo:               mongoDb,
		UserModel:           userModel,
		DepartmentModel:     model.NewDepartmentModel(mongoDb),
		DepartmentUserModel: model.NewDepartmentUserModel(mongoDb),
		TodoModel:           model.NewTodoModel(mongoDb),
		UserTodoModel:       model.NewUserTodoModel(mongoDb),
		TodoRecordModel:     model.NewTodoRecordModel(mongoDb),
		ApprovalModel:       model.NewApprovalModel(mongoDb),
		ChatLogModel:        model.NewChatLogModel(mongoDb),
		GroupMemberModel:    model.NewGroupMemberModel(mongoDb),

		SignalModel:         model.NewSignalModel(mongoDb),
		KOLModel:            model.NewKOLModel(mongoDb),
		WalletModel:         model.NewWalletModel(mongoDb),
		BacktestConfigModel: model.NewBacktestConfigModel(mongoDb),
		BacktestResultModel: model.NewBacktestResultModel(mongoDb),
		PriceDataModel:      model.NewPriceDataModel(mongoDb),
		TradeModel:          model.NewTradeModel(mongoDb),

		VectorStore: vectorStore,

		Jwt:       middleware.NewJwt(c.Jwt.Secret),
		LLMs:      llm,
		Callbacks: callbackHandlers,
		Auth: func(ctx context.Context) error {
			uid := token.GetUId(ctx)
			if uid == "" {
				return ErrAuth
			}

			user, err := userModel.FindOne(ctx, uid)
			if err != nil {
				return err
			}

			if !user.IsAdmin {
				return ErrAuth
			}

			return nil
		},
	}

	if err := initUser(svc); err != nil {
		return nil, err
	}

	return svc, nil
}

func initUser(svc *ServiceContext) error {
	ctx := context.Background()

	systemUser, err := svc.UserModel.FindAdminUser(ctx)
	if err != nil && err != model.ErrNotUser {
		return err
	}

	if systemUser != nil {
		return nil
	}

	return svc.UserModel.Insert(ctx, &model.User{
		Name:     "root",
		Password: "$2a$10$/UfHc5FZSS.gj7C7uWIOWeTao//mq.OMdmgSpW09AbCopkWPwl59e",
		Status:   0,
		IsAdmin:  true,
	})
}
