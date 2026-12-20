package vault

import (
	"github.com/google/uuid"
)

type Binding struct {
	text string
}

func (b Binding) String() string {
	return b.text
}

func Bind(kind string, id string, field string) Binding {
	return Binding{text: "for/" + kind + "/" + id + "/" + field}
}

var bindingKeyCheck = Binding{text: "for/vault/1/key-check"}

func BindingSetting(key string) Binding {
	return Bind("setting", key, "value")
}

func BindingCollectionEmbeddingKey(collection uuid.UUID) Binding {
	return Bind("collection", collection.String(), "embedding-api-key")
}

func BindingCollectionRerankingKey(collection uuid.UUID) Binding {
	return Bind("collection", collection.String(), "reranking-api-key")
}

func BindingPresetKey(preset uuid.UUID) Binding {
	return Bind("embedding-preset", preset.String(), "api-key")
}

func BindingWebhookSecret(webhook uuid.UUID) Binding {
	return Bind("webhook", webhook.String(), "secret")
}

func BindingConnectorCredential(source uuid.UUID, field string) Binding {
	return Bind("connector-source", source.String(), field)
}

func BindingChatKey(user uuid.UUID) Binding {
	return Bind("user", user.String(), "chat-openai-key")
}

func BindingEmbeddingCache(modelKey string, contentHash string) Binding {
	return Bind("embedding-cache", modelKey, contentHash)
}
