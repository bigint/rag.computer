package accesslog

import (
	"context"
	"log/slog"
	"time"
)

type row struct {
	keyDigest      []byte
	sessionDigest  []byte
	action         string
	resourceType   string
	resourceID     string
	collectionName string
	method         string
	path           string
	route          string
	status         int
	latencyMs      float64
	requestID      string
	metadata       string
	ip             string
	userAgent      string
	createdAt      time.Time
}

const insertRows = `INSERT INTO access_log
    (actor_id, actor_email, api_key_id, api_key_name, auth_method, action, resource_type, resource_id,
     collection_name, method, path, route, status_code, success, latency_ms, request_id, metadata, ip,
     user_agent, created_at)
SELECT COALESCE(key_owner.id, session_owner.id), COALESCE(key_owner.email, session_owner.email),
       k.id, k.name,
       CASE WHEN k.id IS NOT NULL THEN 'api_key' WHEN s.id IS NOT NULL THEN 'session' END,
       r.action, r.resource_type, NULLIF(r.resource_id, ''), NULLIF(r.collection_name, ''), r.method, r.path,
       NULLIF(r.route, ''), r.status_code, r.status_code BETWEEN 200 AND 399, r.latency_ms,
       NULLIF(r.request_id, ''), r.metadata::jsonb, NULLIF(r.ip, ''), NULLIF(r.user_agent, ''), r.created_at
FROM unnest($1::bytea[], $2::bytea[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[],
            $9::text[], $10::int4[], $11::float8[], $12::text[], $13::text[], $14::text[], $15::text[],
            $16::timestamptz[])
     WITH ORDINALITY AS r (key_digest, session_digest, action, resource_type, resource_id, collection_name,
                           method, path, route, status_code, latency_ms, request_id, metadata, ip, user_agent,
                           created_at, position)
LEFT JOIN api_keys k ON k.key_digest = r.key_digest
LEFT JOIN users key_owner ON key_owner.id = k.user_id
LEFT JOIN sessions s ON s.token_digest = r.session_digest
LEFT JOIN users session_owner ON session_owner.id = s.user_id
ORDER BY r.position`

func (l *Log) write(ctx context.Context, batch []row) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()
	var (
		keyDigests      = make([][]byte, len(batch))
		sessionDigests  = make([][]byte, len(batch))
		actions         = make([]string, len(batch))
		resourceTypes   = make([]string, len(batch))
		resourceIDs     = make([]string, len(batch))
		collectionNames = make([]string, len(batch))
		methods         = make([]string, len(batch))
		paths           = make([]string, len(batch))
		routes          = make([]string, len(batch))
		statuses        = make([]int32, len(batch))
		latencies       = make([]float64, len(batch))
		requestIDs      = make([]string, len(batch))
		metadata        = make([]string, len(batch))
		ips             = make([]string, len(batch))
		userAgents      = make([]string, len(batch))
		times           = make([]time.Time, len(batch))
	)
	for i, entry := range batch {
		keyDigests[i] = entry.keyDigest
		sessionDigests[i] = entry.sessionDigest
		actions[i] = entry.action
		resourceTypes[i] = entry.resourceType
		resourceIDs[i] = entry.resourceID
		collectionNames[i] = entry.collectionName
		methods[i] = entry.method
		paths[i] = entry.path
		routes[i] = entry.route
		statuses[i] = int32(entry.status)
		latencies[i] = entry.latencyMs
		requestIDs[i] = entry.requestID
		metadata[i] = entry.metadata
		ips[i] = entry.ip
		userAgents[i] = entry.userAgent
		times[i] = entry.createdAt
	}
	_, err := l.core.Store.WritePool().Exec(ctx, insertRows,
		keyDigests, sessionDigests, actions, resourceTypes, resourceIDs, collectionNames, methods, paths, routes,
		statuses, latencies, requestIDs, metadata, ips, userAgents, times)
	if err != nil {
		slog.Warn("access log: couldn't write rows", "count", len(batch), "error", err.Error())
	}
}
