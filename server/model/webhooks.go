package model

import (
	"time"

	"github.com/google/uuid"
)

type WebhookEvent string

const (
	EventCollectionCreated     WebhookEvent = "collection.created"
	EventCollectionUpdated     WebhookEvent = "collection.updated"
	EventCollectionDeleted     WebhookEvent = "collection.deleted"
	EventCollectionTruncated   WebhookEvent = "collection.truncated"
	EventConnectorSyncStarted  WebhookEvent = "connector.sync.started"
	EventConnectorSyncComplete WebhookEvent = "connector.sync.completed"
	EventConnectorSyncFailed   WebhookEvent = "connector.sync.failed"
	EventWebhookTest           WebhookEvent = "webhook.test"
)

var WebhookEvents = []WebhookEvent{
	EventCollectionCreated,
	EventCollectionUpdated,
	EventCollectionDeleted,
	EventCollectionTruncated,
	EventConnectorSyncStarted,
	EventConnectorSyncComplete,
	EventConnectorSyncFailed,
}

type WebhookDeliveryStatus string

const (
	DeliveryPending   WebhookDeliveryStatus = "pending"
	DeliveryDelivered WebhookDeliveryStatus = "delivered"
	DeliveryFailed    WebhookDeliveryStatus = "failed"
)

type Webhook struct {
	ID          uuid.UUID  `json:"id"`
	URL         string     `json:"url"`
	Events      []string   `json:"events"`
	Collections *[]string  `json:"collections"`
	Active      bool       `json:"active"`
	CreatedBy   *uuid.UUID `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreatedWebhook struct {
	Webhook `json:",inline"`
	Secret  string `json:"secret"`
}

type WebhookList struct {
	Webhooks   []Webhook `json:"webhooks"`
	Total      *int      `json:"total"`
	NextCursor *string   `json:"next_cursor"`
}

type WebhookInput struct {
	URL         string   `json:"url"`
	Events      []string `json:"events"`
	Collections []string `json:"collections,omitempty" ts:"nullable"`
}

type WebhookUpdate struct {
	URL         *string   `json:"url,omitempty"`
	Events      *[]string `json:"events,omitempty"`
	Collections *[]string `json:"collections,omitempty" ts:"nullable"`
	Active      *bool     `json:"active,omitempty"`
}

type WebhookDelivery struct {
	ID             uuid.UUID             `json:"id"`
	WebhookID      uuid.UUID             `json:"webhook_id"`
	Event          string                `json:"event"`
	Payload        map[string]any        `json:"payload"`
	Status         WebhookDeliveryStatus `json:"status"`
	Attempts       int                   `json:"attempts"`
	LastStatusCode *int                  `json:"last_status_code"`
	LastError      *string               `json:"last_error"`
	CreatedAt      time.Time             `json:"created_at"`
	CompletedAt    *time.Time            `json:"completed_at"`
}

type WebhookDeliveryList struct {
	Deliveries []WebhookDelivery `json:"deliveries"`
	Total      *int              `json:"total"`
	NextCursor *string           `json:"next_cursor"`
}

type WebhookTestResult struct {
	Status     WebhookDeliveryStatus `json:"status"`
	StatusCode *int                  `json:"status_code"`
	Error      *string               `json:"error"`
}

func webhooksDeclarations() []declaration {
	return []declaration{
		enumOf(EventCollectionCreated, EventCollectionUpdated, EventCollectionDeleted, EventCollectionTruncated,
			EventConnectorSyncStarted, EventConnectorSyncComplete, EventConnectorSyncFailed, EventWebhookTest),
		enumOf(DeliveryPending, DeliveryDelivered, DeliveryFailed),
		typeOf(Webhook{}),
		typeOf(CreatedWebhook{}),
		typeOf(WebhookList{}),
		typeOf(WebhookInput{}),
		typeOf(WebhookUpdate{}),
		typeOf(WebhookDelivery{}),
		typeOf(WebhookDeliveryList{}),
		typeOf(WebhookTestResult{}),
	}
}
