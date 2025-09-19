package pubsub

import (
	"sync"
	"test_Ozon/backend/internal/domain"
)

type SubscriptionManager struct {
	subscribers map[string][]chan *domain.Comment
	mu          sync.Mutex
}

type SubscriptionManagerInterface interface {
	Subscribe(postID string) (<-chan *domain.Comment, func())
	Publish(postID string, comment *domain.Comment)
}

func NewSubscriptionManager() *SubscriptionManager {
	return &SubscriptionManager{
		subscribers: make(map[string][]chan *domain.Comment),
	}
}

func (m *SubscriptionManager) Subscribe(postID string) (<-chan *domain.Comment, func()) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ch := make(chan *domain.Comment, 1)
	m.subscribers[postID] = append(m.subscribers[postID], ch)

	//функция для отписки
	cancel := func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		subs := m.subscribers[postID]
		for i, sub := range subs {
			if sub == ch {
				m.subscribers[postID] = append(subs[:i], subs[i+1:]...)
				close(ch)
				break
			}
		}
	}
	return ch, cancel
}

func (m *SubscriptionManager) Publish(postID string, comment *domain.Comment) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, sub := range m.subscribers[postID] {
		select {
		case sub <- comment:
		default:
			//если канал переполнен — пропускаем
		}
	}
}
