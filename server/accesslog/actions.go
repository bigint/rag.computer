package accesslog

import (
	"net/http"
	"net/url"
	"strings"
)

const (
	ActionQueryRun      = "query.run"
	ActionQueryMulti    = "query.multi"
	ActionQueryBatch    = "query.batch"
	ActionEvaluationRun = "evaluation.run"
	ActionChatGenerate  = "chat.generate"
	ActionVectorsUpsert = "vectors.upsert"
	ActionVectorsDelete = "vectors.delete"
)

var Actions = []string{
	ActionChatGenerate,
	ActionEvaluationRun,
	ActionQueryBatch,
	ActionQueryMulti,
	ActionQueryRun,
	ActionVectorsDelete,
	ActionVectorsUpsert,
}

const collectionsPrefix = "/v1/collections/"

type kind struct {
	action       string
	resourceType string
	route        string
	collection   string
}

func classify(method string, path string) (kind, bool) {
	if method != http.MethodPost {
		return kind{}, false
	}
	switch path {
	case "/v1/chat":
		return kind{action: ActionChatGenerate, resourceType: "chat", route: path}, true
	case "/v1/query":
		return kind{action: ActionQueryMulti, resourceType: "collections", route: path}, true
	case "/v1/batch/query":
		return kind{action: ActionQueryBatch, resourceType: "collections", route: path}, true
	case "/v1/evaluation":
		return kind{action: ActionEvaluationRun, resourceType: "collection", route: path}, true
	}
	name, rest, ok := collectionPath(path)
	if !ok {
		return kind{}, false
	}
	switch rest {
	case "query":
		return kind{action: ActionQueryRun, resourceType: "collection",
			route: collectionsPrefix + "{collection_name}/query", collection: name}, true
	case "vectors/upsert":
		return kind{action: ActionVectorsUpsert, resourceType: "collection",
			route: collectionsPrefix + "{collection_name}/vectors/upsert", collection: name}, true
	case "vectors/delete":
		return kind{action: ActionVectorsDelete, resourceType: "collection",
			route: collectionsPrefix + "{collection_name}/vectors/delete", collection: name}, true
	}
	return kind{}, false
}

func collectionPath(path string) (string, string, bool) {
	tail, ok := strings.CutPrefix(path, collectionsPrefix)
	if !ok {
		return "", "", false
	}
	escaped, rest, ok := strings.Cut(tail, "/")
	if !ok || escaped == "" {
		return "", "", false
	}
	name, err := url.PathUnescape(escaped)
	if err != nil {
		return "", "", false
	}
	return name, rest, true
}
