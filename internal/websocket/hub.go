package websocket

import (
	"context"
	"daily/stock/internal/config"
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = 54 * time.Second

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

// Message WebSocket消息
type Message struct {
	Type    string      `json:"type"`    // 消息类型: nav_update, position_update, etc.
	Data    interface{} `json:"data"`    // 消息数据
	Time    int64       `json:"time"`    // 时间戳
}

// Client WebSocket客户端
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan *Message
	userID int64
	// 真实IP
	RemoteAddr string
}

// Hub WebSocket连接管理中心
type Hub struct {
	// 注册的客户端
	clients map[*Client]bool

	// 按用户ID索引的客户端
	userClients map[int64]map[*Client]bool

	// 广播频道
	broadcast chan *Message

	// 注册请求
	register chan *Client

	// 注销请求
	unregister chan *Client

	// 用户订阅的基金代码
	userSubscriptions map[int64]map[string]bool

	logger *zap.Logger
	mu     sync.RWMutex
}

// NewHub 创建Hub
func NewHub(logger *zap.Logger) *Hub {
	return &Hub{
		clients:           make(map[*Client]bool),
		userClients:       make(map[int64]map[*Client]bool),
		broadcast:         make(chan *Message, 256),
		register:          make(chan *Client),
		unregister:        make(chan *Client),
		userSubscriptions: make(map[int64]map[string]bool),
		logger:            logger,
	}
}

// Run 运行Hub
func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			h.logger.Info("hub shutting down")
			return

		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)

		case <-ticker.C:
			h.sendPings()
		}
	}
}

// registerClient 注册客户端
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client] = true

	if h.userClients[client.userID] == nil {
		h.userClients[client.userID] = make(map[*Client]bool)
	}
	h.userClients[client.userID][client] = true

	h.logger.Info("client registered",
		zap.Int64("user_id", client.userID),
		zap.String("remote_addr", client.RemoteAddr))
}

// unregisterClient 注销客户端
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)

		if clients, ok := h.userClients[client.userID]; ok {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.userClients, client.userID)
				delete(h.userSubscriptions, client.userID)
			}
		}

		h.logger.Info("client unregistered",
			zap.Int64("user_id", client.userID),
			zap.String("remote_addr", client.RemoteAddr))
	}
}

// broadcastMessage 广播消息
func (h *Hub) broadcastMessage(message *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	message.Time = time.Now().Unix()

	data, err := json.Marshal(message)
	if err != nil {
		h.logger.Error("failed to marshal message", zap.Error(err))
		return
	}

	for client := range h.clients {
		select {
		case client.send <- &Message{Type: message.Type, Data: data, Time: message.Time}:
		default:
			h.unregister <- client
		}
	}
}

// SendToUser 发送消息给指定用户
func (h *Hub) SendToUser(userID int64, messageType string, data interface{}) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.userClients[userID]
	if !ok || len(clients) == 0 {
		return nil // 用户没有在线连接
	}

	message := &Message{
		Type: messageType,
		Data: data,
		Time: time.Now().Unix(),
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return err
	}

	for client := range clients {
		select {
		case client.send <- &Message{Type: messageType, Data: jsonData, Time: message.Time}:
		default:
			// 发送失败，标记为注销
			go func(c *Client) {
				h.unregister <- c
			}(client)
		}
	}

	return nil
}

// SendToUsers 批量发送消息给多个用户
func (h *Hub) SendToUsers(userIDs []int64, messageType string, data interface{}) {
	for _, userID := range userIDs {
		if err := h.SendToUser(userID, messageType, data); err != nil {
			h.logger.Error("failed to send message to user",
				zap.Int64("user_id", userID),
				zap.Error(err))
		}
	}
}

// Broadcast 广播消息给所有客户端
func (h *Hub) Broadcast(messageType string, data interface{}) {
	h.broadcast <- &Message{
		Type: messageType,
		Data: data,
	}
}

// SubscribeFund 用户订阅基金更新
func (h *Hub) SubscribeFund(userID int64, fundCode string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.userSubscriptions[userID] == nil {
		h.userSubscriptions[userID] = make(map[string]bool)
	}
	h.userSubscriptions[userID][fundCode] = true

	h.logger.Debug("user subscribed to fund",
		zap.Int64("user_id", userID),
		zap.String("fund_code", fundCode))
}

// UnsubscribeFund 用户取消订阅基金
func (h *Hub) UnsubscribeFund(userID int64, fundCode string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if subs, ok := h.userSubscriptions[userID]; ok {
		delete(subs, fundCode)
	}

	h.logger.Debug("user unsubscribed from fund",
		zap.Int64("user_id", userID),
		zap.String("fund_code", fundCode))
}

// GetSubscribers 获取订阅某基金的用户列表
func (h *Hub) GetSubscribers(fundCode string) []int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var users []int64
	for userID, subs := range h.userSubscriptions {
		if subs[fundCode] {
			users = append(users, userID)
		}
	}
	return users
}

// GetOnlineUsers 获取在线用户列表
func (h *Hub) GetOnlineUsers() []int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]int64, 0, len(h.userClients))
	for userID := range h.userClients {
		users = append(users, userID)
	}
	return users
}

// sendPings 发送心跳
func (h *Hub) sendPings() {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		select {
		case client.send <- &Message{Type: "ping", Time: time.Now().Unix()}:
		default:
			h.unregister <- client
		}
	}
}

// ReadPump 读循环
func (c *Client) ReadPump(ctx context.Context, cfg *config.WebSocketConfig) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
			_, _, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					c.hub.logger.Error("websocket read error",
						zap.Int64("user_id", c.userID),
						zap.Error(err))
				}
				return
			}
		}
	}
}

// WritePump 写循环
func (c *Client) WritePump(ctx context.Context, cfg *config.WebSocketConfig) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				c.hub.logger.Error("failed to marshal message",
					zap.Int64("user_id", c.userID),
					zap.Error(err))
				continue
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// GetOnlineCount 获取在线用户数量
func (h *Hub) GetOnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.userClients)
}
