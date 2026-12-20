package hub

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/google/uuid"
)

type topicKind int

const (
	topicCollections topicKind = iota
	topicSettings
	topicWebhooks
	topicConnectors
	topicUsers
	topicKeys
	topicCollection
	topicDocument
)

var plainTopics = map[string]topicKind{
	"collections": topicCollections,
	"settings":    topicSettings,
	"webhooks":    topicWebhooks,
	"connectors":  topicConnectors,
	"users":       topicUsers,
	"keys":        topicKeys,
}

var namedTopics = map[string]topicKind{
	"collection": topicCollection,
	"document":   topicDocument,
}

type Topic struct {
	kind topicKind
	id   uuid.UUID
}

var (
	TopicCollections = Topic{kind: topicCollections}
	TopicSettings    = Topic{kind: topicSettings}
	TopicWebhooks    = Topic{kind: topicWebhooks}
	TopicConnectors  = Topic{kind: topicConnectors}
	TopicUsers       = Topic{kind: topicUsers}
	TopicKeys        = Topic{kind: topicKeys}
)

func TopicCollection(id uuid.UUID) Topic {
	return Topic{kind: topicCollection, id: id}
}

func TopicDocument(id uuid.UUID) Topic {
	return Topic{kind: topicDocument, id: id}
}

func ParseTopic(text string) (Topic, bool) {
	name, id, found := strings.Cut(text, ":")
	if !found {
		kind, ok := plainTopics[text]
		return Topic{kind: kind}, ok
	}
	kind, ok := namedTopics[name]
	if !ok {
		return Topic{}, false
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return Topic{}, false
	}
	return Topic{kind: kind, id: parsed}, true
}

func (t Topic) String() string {
	for name, kind := range namedTopics {
		if kind == t.kind {
			return name + ":" + t.id.String()
		}
	}
	for name, kind := range plainTopics {
		if kind == t.kind {
			return name
		}
	}
	return ""
}

func compareTopics(a, b Topic) int {
	if c := cmp.Compare(a.kind, b.kind); c != 0 {
		return c
	}
	return bytes.Compare(a.id[:], b.id[:])
}

func Sorted(set map[Topic]struct{}) []Topic {
	topics := make([]Topic, 0, len(set))
	for topic := range set {
		topics = append(topics, topic)
	}
	slices.SortFunc(topics, compareTopics)
	return topics
}
