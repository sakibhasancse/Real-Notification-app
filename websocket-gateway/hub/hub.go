package hub

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
	sharedRedis "github.com/notification-system/shared/redis"
)

const (
	pushChannel    = "push-notifications"
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// PushMessage represents a message pushed to WebSocket clients.
type PushMessage struct {
	NotificationID string            `json:"notification_id"`
	UserID         string            `json:"user_id"`
	Title          string            `json:"title"`
	Message        string            `json:"message"`
	Priority       string            `json:"priority"`
	Channel        string            `json:"channel"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	Timestamp      time.Time         `json:"timestamp"`
}

// Connection wraps a WebSocket connection with user metadata.
type Connection struct {
	Conn   *websocket.Conn
	UserID string
	ID     string
}

// Hub manages WebSocket connections and message broadcasting.
type Hub struct {
	connections map[string]map[string]*Connection // userID -> connID -> Connection
	mu          sync.RWMutex
	redis       *sharedRedis.Client
	cfg         *config.Config
	log         *logger.Logger
	serverID    string
}

// New creates a new WebSocket Hub.
func New(redis *sharedRedis.Client, cfg *config.Config, log *logger.Logger) *Hub {
	return &Hub{
		connections: make(map[string]map[string]*Connection),
		redis:       redis,
		cfg:         cfg,
		log:         log,
		serverID:    uuid.New().String()[:8],
	}
}

// ConnectionCount returns the number of active connections.
func (h *Hub) ConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, conns := range h.connections {
		count += len(conns)
	}
	return count
}

// UpgradeMiddleware returns middleware that validates JWT before WebSocket upgrade.
func (h *Hub) UpgradeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !websocket.IsWebSocketUpgrade(c) {
			return fiber.ErrUpgradeRequired
		}

		token := c.Query("token")
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "token query parameter required",
			})
		}

		parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(h.cfg.JWT.Secret), nil
		})

		if err != nil || !parsed.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid token",
			})
		}

		claims, ok := parsed.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid claims",
			})
		}

		c.Locals("user_id", claims["user_id"])
		return c.Next()
	}
}

// HandleWebSocket returns the WebSocket handler.
func (h *Hub) HandleWebSocket() fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		userID, ok := c.Locals("user_id").(string)
		if !ok {
			h.log.Error().Msg("no user_id in websocket connection")
			c.Close()
			return
		}

		connID := uuid.New().String()[:8]
		conn := &Connection{
			Conn:   c,
			UserID: userID,
			ID:     connID,
		}

		// Register connection
		h.addConnection(conn)
		h.redis.SetUserConnection(context.Background(), userID, h.serverID+":"+connID)
		middleware.WebSocketConnections.Inc()

		h.log.Info().
			Str("user_id", userID).
			Str("conn_id", connID).
			Msg("websocket client connected")

		// Send welcome message
		welcome := PushMessage{
			Title:     "Connected",
			Message:   "WebSocket connection established",
			Channel:   "system",
			Timestamp: time.Now().UTC(),
		}
		data, _ := json.Marshal(welcome)
		c.WriteMessage(websocket.TextMessage, data)

		// Setup ping-pong
		c.SetReadLimit(maxMessageSize)
		c.SetPongHandler(func(string) error {
			return nil
		})

		// Start ping ticker
		ticker := time.NewTicker(pingPeriod)
		defer ticker.Stop()

		done := make(chan struct{})

		// Ping goroutine
		go func() {
			for {
				select {
				case <-ticker.C:
					if err := c.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(writeWait)); err != nil {
						return
					}
				case <-done:
					return
				}
			}
		}()

		// Read loop (keeps connection alive)
		for {
			_, _, err := c.ReadMessage()
			if err != nil {
				break
			}
		}

		close(done)

		// Cleanup
		h.removeConnection(conn)
		h.redis.RemoveUserConnection(context.Background(), userID, h.serverID+":"+connID)
		middleware.WebSocketConnections.Dec()

		h.log.Info().
			Str("user_id", userID).
			Str("conn_id", connID).
			Msg("websocket client disconnected")
	})
}

// SubscribeToNotifications listens for push notifications from Redis pub/sub.
func (h *Hub) SubscribeToNotifications(ctx context.Context) {
	pubsub := h.redis.Subscribe(ctx, pushChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	h.log.Info().Str("channel", pushChannel).Msg("subscribed to push notifications")

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			if msg == nil {
				continue
			}

			var pushMsg PushMessage
			if err := json.Unmarshal([]byte(msg.Payload), &pushMsg); err != nil {
				h.log.Error().Err(err).Msg("failed to unmarshal push message")
				continue
			}

			h.sendToUser(pushMsg.UserID, []byte(msg.Payload))
		}
	}
}

// CloseAll closes all active connections.
func (h *Hub) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, conns := range h.connections {
		for _, conn := range conns {
			conn.Conn.Close()
		}
	}
	h.connections = make(map[string]map[string]*Connection)
}

func (h *Hub) addConnection(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.connections[conn.UserID]; !ok {
		h.connections[conn.UserID] = make(map[string]*Connection)
	}
	h.connections[conn.UserID][conn.ID] = conn
}

func (h *Hub) removeConnection(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if userConns, ok := h.connections[conn.UserID]; ok {
		delete(userConns, conn.ID)
		if len(userConns) == 0 {
			delete(h.connections, conn.UserID)
		}
	}
}

func (h *Hub) sendToUser(userID string, data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	conns, ok := h.connections[userID]
	if !ok {
		return
	}

	for _, conn := range conns {
		if err := conn.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
			h.log.Error().
				Err(err).
				Str("user_id", userID).
				Str("conn_id", conn.ID).
				Msg("failed to send message to websocket client")
		}
	}
}
