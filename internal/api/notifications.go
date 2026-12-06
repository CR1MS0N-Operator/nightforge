package api

import (
	"sync"
	"time"
)

// Notification represents a TETHER notification.
type Notification struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"` // "info", "warning", "error"
	Timestamp time.Time `json:"timestamp"`
	Read      bool      `json:"read"`
}

// NotificationManager manages TETHER notifications.
type NotificationManager struct {
	mu            sync.RWMutex
	notifications []Notification
	maxSize       int
}

// NewNotificationManager creates a new notification manager.
func NewNotificationManager(maxSize int) *NotificationManager {
	if maxSize <= 0 {
		maxSize = 100
	}
	return &NotificationManager{
		notifications: make([]Notification, 0),
		maxSize:       maxSize,
	}
}

// GetNotifications returns all notifications.
func (nm *NotificationManager) GetNotifications() []Notification {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	result := make([]Notification, len(nm.notifications))
	copy(result, nm.notifications)
	return result
}

// GetUnreadCount returns the number of unread notifications.
func (nm *NotificationManager) GetUnreadCount() int {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	count := 0
	for _, n := range nm.notifications {
		if !n.Read {
			count++
		}
	}
	return count
}

// MarkAllRead marks all notifications as read.
func (nm *NotificationManager) MarkAllRead() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	for i := range nm.notifications {
		nm.notifications[i].Read = true
	}
}

// Clear removes all notifications.
func (nm *NotificationManager) Clear() {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.notifications = nm.notifications[:0]
}

// Global notification manager instance.
var notifications = NewNotificationManager(100)
