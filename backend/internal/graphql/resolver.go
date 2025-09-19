package graphql

import (
	"test_Ozon/backend/internal/pubsub"
	"test_Ozon/backend/internal/service"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	Service service.Service
	PubSub  pubsub.SubscriptionManagerInterface
}

// Query resolver

// Mutation resolver
