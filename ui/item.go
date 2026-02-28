package ui

// Item represents a selectable item in the sidebar list
type Item struct {
	Name        string
	Description string
	Detail      string
	Tags        []string
	Status      string
}

// SampleItems returns demo data
func SampleItems() []Item {
	return []Item{
		{
			Name:        "Authentication Service",
			Description: "OAuth2 + JWT token management",
			Detail:      "Handles user authentication, token refresh, and session management.\nSupports Google, GitHub, and Apple sign-in providers.\n\nEndpoints:\n  POST /auth/login\n  POST /auth/refresh\n  POST /auth/logout\n  GET  /auth/me",
			Tags:        []string{"go", "security"},
			Status:      "● active",
		},
		{
			Name:        "Event Bus",
			Description: "Async message broker with NATS",
			Detail:      "Distributed event system for inter-service communication.\nGuaranteed delivery with at-least-once semantics.\n\nTopics:\n  user.created\n  order.placed\n  payment.completed\n  notification.send",
			Tags:        []string{"nats", "async"},
			Status:      "● active",
		},
		{
			Name:        "API Gateway",
			Description: "Rate limiting, routing, middleware",
			Detail:      "Central entry point for all client requests.\nIncludes rate limiting, request validation, and circuit breaking.\n\nFeatures:\n  - 10k req/s per client\n  - Automatic retries\n  - Request/response logging\n  - OpenTelemetry tracing",
			Tags:        []string{"http", "proxy"},
			Status:      "● active",
		},
		{
			Name:        "Cache Layer",
			Description: "Redis cluster with read-through cache",
			Detail:      "Multi-tier caching strategy with Redis Cluster.\nL1: In-memory (100ms TTL)\nL2: Redis (5min TTL)\nL3: Database fallback\n\nHit rate: 94.2%\nAvg latency: 0.8ms",
			Tags:        []string{"redis", "perf"},
			Status:      "● active",
		},
		{
			Name:        "Search Engine",
			Description: "Full-text search with Elasticsearch",
			Detail:      "Provides full-text search across all indexed entities.\nSupports fuzzy matching, faceted search, and auto-complete.\n\nIndices:\n  - products (2.1M docs)\n  - users (340K docs)\n  - orders (8.7M docs)",
			Tags:        []string{"elastic", "search"},
			Status:      "◐ syncing",
		},
		{
			Name:        "Notification Service",
			Description: "Push, email, SMS delivery",
			Detail:      "Multi-channel notification delivery system.\nSupports templating, scheduling, and delivery tracking.\n\nChannels:\n  - Push (FCM/APNs)\n  - Email (SES)\n  - SMS (Twilio)\n  - Webhook",
			Tags:        []string{"messaging"},
			Status:      "● active",
		},
		{
			Name:        "ML Pipeline",
			Description: "Feature store + model serving",
			Detail:      "End-to-end machine learning pipeline.\nFeature computation, model training, and real-time inference.\n\nModels:\n  - Recommendation engine (v3.2)\n  - Fraud detection (v1.8)\n  - Search ranking (v2.1)",
			Tags:        []string{"python", "ml"},
			Status:      "○ idle",
		},
		{
			Name:        "Database Migrator",
			Description: "Schema versioning + zero-downtime migrations",
			Detail:      "Manages PostgreSQL schema migrations with zero-downtime.\nSupports forward/backward migrations and dry-run mode.\n\nCurrent: v47\nPending: 0\nLast run: 2h ago",
			Tags:        []string{"postgres", "ops"},
			Status:      "✓ done",
		},
	}
}
