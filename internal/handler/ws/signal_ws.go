package ws

import (
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/token"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/segmentio/ksuid"
)

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

type SignalWebSocketHandler struct {
	svcCtx  *svc.ServiceContext
	manager *SignalAnalysisManager
}

func NewSignalWebSocketHandler(svcCtx *svc.ServiceContext) *SignalWebSocketHandler {
	return &SignalWebSocketHandler{
		svcCtx:  svcCtx,
		manager: NewSignalAnalysisManager(svcCtx),
	}
}

func (h *SignalWebSocketHandler) HandleWebSocket(c *gin.Context) {
	userID := token.GetUId(c.Request.Context())
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	sessionID := ksuid.New().String()

	session := h.manager.CreateSession(sessionID, userID, conn)

	h.sendWelcomeMessage(conn, sessionID)

	go h.readPump(session)
	go h.writePump(session)

	select {}
}

func (h *SignalWebSocketHandler) readPump(session *SignalAnalysisSession) {
	defer func() {
		h.manager.RemoveSession(session.ID)
		session.Conn.Close()
	}()

	session.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	session.Conn.SetPongHandler(func(string) error {
		session.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := session.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
			}
			break
		}

		var msg SignalAnalysisMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msg.SessionID = session.ID
		msg.Timestamp = time.Now().Unix()

		select {
		case session.MessageChan <- &msg:
		default:
		}
	}
}

func (h *SignalWebSocketHandler) writePump(session *SignalAnalysisSession) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		session.Conn.Close()
	}()

	for {
		select {
		case <-ticker.C:
			session.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := session.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *SignalWebSocketHandler) sendWelcomeMessage(conn *websocket.Conn, sessionID string) {
	welcome := SignalAnalysisResponse{
		Type:   "welcome",
		Action: "connected",
		Data: map[string]string{
			"sessionId": sessionID,
			"message":   "Signal analysis session established",
		},
		Success:   true,
		Timestamp: time.Now().Unix(),
	}

	data, _ := json.Marshal(welcome)
	conn.WriteMessage(websocket.TextMessage, data)
}
