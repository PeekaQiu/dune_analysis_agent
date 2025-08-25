package ws

import (
	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/logic"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/token"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gitee.com/dn-jinmin/tlog"
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
)

type Ws struct {
	websocket.Upgrader
	svc *svc.ServiceContext

	uidToConn map[string]*websocket.Conn
	ConnToUid map[*websocket.Conn]string

	sync.RWMutex
	tokenParser *token.Parse

	chat logic.Chat
}

func NewWs(svc *svc.ServiceContext) *Ws {
	tlog.Init(
		tlog.WithLoggerWriter(tlog.NewLoggerWriter()),
		tlog.WithLabel(svc.Config.Tlog.Label),
		tlog.WithMode(svc.Config.Tlog.Mode),
	)

	return &Ws{
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		svc:         svc,
		chat:        logic.NewChat(svc),
		tokenParser: token.NewTokenParse(svc.Config.Jwt.Secret),

		uidToConn: make(map[string]*websocket.Conn),
		ConnToUid: make(map[*websocket.Conn]string),
	}
}

func (s *Ws) Run() {
	http.HandleFunc("/ws", s.ServerWs)
	fmt.Println("启动websocket服务", s.svc.Config.Ws.Addr)
	http.ListenAndServe(s.svc.Config.Ws.Addr, nil)
}

func (s *Ws) ServerWs(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if e := recover(); e != nil {
			tlog.ErrorCtx(r.Context(), "serverWs", e)
		}
	}()

	// 鉴权
	uid, token, err := s.auth(r)
	if err != nil {
		tlog.ErrorfCtx(r.Context(), "serverWs", "auth fail %v", err.Error())
		return
	}

	// 请求升级
	respHeader := http.Header{
		"websocket": []string{token},
	}
	c, err := s.Upgrade(w, r, respHeader)
	if err != nil {
		tlog.ErrorfCtx(r.Context(), "serverWs", "Upgrade fail %v", err.Error())
		return
	}

	// 记录连接
	s.addConn(c, uid)

	go s.handleConn(c, uid, token)
}

// 添加连接
func (s *Ws) addConn(conn *websocket.Conn, uid string) {
	s.RWMutex.Lock()
	defer s.RWMutex.Unlock()

	if c := s.uidToConn[uid]; c != nil {
		c.Close()
	}

	s.uidToConn[uid] = conn
	s.ConnToUid[conn] = uid
}

// closeConn 关闭连接
func (s *Ws) closeConn(conn *websocket.Conn) {
	s.RWMutex.Lock()
	defer s.RWMutex.Unlock()

	uid := s.ConnToUid[conn]
	if uid == "" {
		return
	}

	fmt.Printf("关闭 %s 连接\n", uid)

	delete(s.ConnToUid, conn)
	delete(s.uidToConn, uid)

	conn.Close()
}

// 基于连接发送消息
func (s *Ws) send(ctx context.Context, conn *websocket.Conn, v interface{}) error {
	b, err := json.Marshal(v)
	if err != nil {
		tlog.ErrorCtx(ctx, "conn.send", err.Error())
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, b)
}

// 向用户id发送消息
func (s *Ws) sendByUids(ctx context.Context, msg interface{}, uids ...string) error {
	s.RWMutex.RLock()
	defer s.RWMutex.RUnlock()

	if len(uids) == 0 {
		for i, _ := range s.uidToConn {
			if err := s.send(ctx, s.uidToConn[i], msg); err != nil {
				tlog.ErrorCtx(ctx, "sendByUids.all.send", err.Error())
				return err
			}
		}
	}

	for _, uid := range uids {
		c, ok := s.uidToConn[uid]
		if !ok {
			continue
		}
		if err := s.send(ctx, c, msg); err != nil {
			tlog.ErrorfCtx(ctx, "sendByUids.one.send err %v, uid %v", err.Error(), uid)
			return err
		}
	}
	return nil
}

func (s *Ws) auth(r *http.Request) (uid string, tokenStr string, err error) {
		tok := r.Header.Get("websocket")
		if tok == "" {
			return "", "", errors.New("没有登入，不存在访问权限")
		}




		claims, tokenStr, err := s.tokenParser.ParseToken(tok)
		if err != nil {
			return "", "", err
		}

		return claims[token.Identify].(string), tokenStr, nil
	}

// 处理连接
func (s *Ws) handleConn(conn *websocket.Conn, uid, tok string) {
	for {
		// 接收请求
		_, msg, err := conn.ReadMessage()
		if err != nil {
			tlog.Errorf("serverWs", "conn.ReadMessage fail %v, uid %v", err.Error(), uid)
			s.closeConn(conn)
			return
		}

		ctx := s.context(uid, tok)

		var req domain.Message
		if err := json.Unmarshal(msg, &req); err != nil {
			tlog.ErrorfCtx(ctx, "handlerConn", "json.Unmarshal fail %v", err.Error())
			return
		}
		req.SendId = uid

		// 分发请求
		switch model.ChatType(req.ChatType) {
		case model.SingleChatType:
			err = s.privateChat(ctx, conn, &req)
		case model.GroupChatType:
			err = s.groupChat(ctx, conn, &req)
		}

		if err != nil {
			tlog.ErrorfCtx(ctx, "handlerConn", "message handle fail %v, msg %v", err.Error(), req)
			return
		}
	}
}

func (s *Ws) context(uid, tok string) context.Context {
	ctx := context.WithValue(context.Background(), token.Identify, uid)
	ctx = context.WithValue(ctx, token.Authorization, tok)

	return tlog.TraceStart(ctx) // 开启日志
}
