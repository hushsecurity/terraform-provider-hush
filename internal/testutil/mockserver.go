package testutil

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Operation represents a CRUD operation type.
type Operation string

const (
	OpCreate Operation = "create"
	OpRead   Operation = "read"
	OpUpdate Operation = "update"
	OpDelete Operation = "delete"
)

// HookError allows hooks to override responses.
type HookError struct {
	Status int
	Detail string
}

// HookFunc can modify objects or return errors.
type HookFunc func(op Operation, obj map[string]any) *HookError

// route represents a parsed endpoint pattern.
type route struct {
	method    string
	pattern   *regexp.Regexp
	template  string // original pattern like "/v1/deployments/{deployment_id}"
	response  map[string]any
	singleton bool // see isSingleton
}

// isSingleton reports whether a route addresses one fixed object instead of a
// collection: a literal path nested under a collection (for example
// /v1/deployments/image_pull_credentials) whose response is not a list
// envelope. No store backs such an endpoint, so it is served straight from the
// fixture response.
func isSingleton(template string, response map[string]any) bool {
	if response == nil {
		return false // no object to serve: a fixture whose 200 is not one
	}
	if strings.Contains(template, "{") {
		return false
	}
	if strings.Count(strings.Trim(template, "/"), "/") < 2 {
		return false // /v1/<collection>, i.e. a list endpoint
	}
	_, isList := response["items"]
	return !isList
}

// MockServer is a dynamic mock HTTP server driven by fixtures.
type MockServer struct {
	Server   *httptest.Server
	store    map[string]map[string]any // resourceKey -> id -> object
	routes   []route
	hooks    map[string]map[Operation][]HookFunc
	fixtures *Fixtures
	pageSize int // when > 0, list responses are paginated with this page size
	// resourceKey -> top-level field whose object a PATCH merges rather than
	// replaces. Empty by default: see MergeNested.
	mergeNested map[string]map[string]bool
	// Routes a test serves itself, ahead of the fixture-driven ones: see Handle.
	extra *http.ServeMux
	mu    sync.RWMutex
}

// NewMockServer creates a mock server from fixtures.
func NewMockServer(f *Fixtures) *MockServer {
	ms := &MockServer{
		store:       make(map[string]map[string]any),
		routes:      parseRoutes(f.Endpoints),
		hooks:       make(map[string]map[Operation][]HookFunc),
		mergeNested: make(map[string]map[string]bool),
		extra:       http.NewServeMux(),
		fixtures:    f,
	}
	ms.Server = httptest.NewServer(http.HandlerFunc(ms.handler))
	return ms
}

// URL returns the mock server URL.
func (ms *MockServer) URL() string { return ms.Server.URL }

// Close shuts down the mock server.
func (ms *MockServer) Close() { ms.Server.Close() }

// SetPageSize enables cursor pagination of list responses with the given page
// size. Zero (the default) disables it: a list returns every match in one page,
// as before.
func (ms *MockServer) SetPageSize(n int) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.pageSize = n
}

// MergeNested makes a PATCH apply the named top-level field member by member
// when both the stored value and the sent one are objects, instead of replacing
// the stored object outright.
//
// Off by default, and opt in per resource, because the APIs differ. A
// deployment's agw block is merged -- shepherd resolves it with
// model_copy(update=changes), so a patch naming one member leaves the rest
// standing -- while other nested objects are replaced wholesale by the API that
// owns them, and merging those here would keep fields a real request drops.
//
// An explicit null still clears: it arrives as a nil rather than as an object,
// so it takes the replacing path.
func (ms *MockServer) MergeNested(resourceType, field string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if ms.mergeNested[resourceType] == nil {
		ms.mergeNested[resourceType] = make(map[string]bool)
	}
	ms.mergeNested[resourceType][field] = true
}

// Handle serves pattern (a net/http ServeMux pattern, such as
// "GET /v1/applications/{application_id}/mcp") with handler, ahead of every
// fixture-driven route.
//
// The fixtures are generated from the public OpenAPI schema, which leaves out
// the routes a service hides from it -- heimdall's applications and gateway
// settings among them -- and their paths do not follow the one-collection-per-
// resource shape the generic store assumes. A test that needs such a route
// fakes it here. The handler does its own locking: the mock's store and hooks
// are not involved.
func (ms *MockServer) Handle(pattern string, handler http.HandlerFunc) {
	ms.extra.HandleFunc(pattern, handler)
}

// AliasRoutes serves every fixture endpoint under from (such as
// "access_credentials/elasticsearch") under to as well, for a resource type the
// published fixtures predate. A path the fixtures already have is left alone,
// so the alias retires itself once they catch up. Call it before the server
// takes requests: routes are read without the lock.
func (ms *MockServer) AliasRoutes(from, to string) {
	from, to = "/v1/"+from, "/v1/"+to
	aliased := map[string]map[string]any{}
	for endpoint, responses := range ms.fixtures.Endpoints {
		method, path, ok := strings.Cut(endpoint, " ")
		if !ok || (path != from && !strings.HasPrefix(path, from+"/")) {
			continue
		}
		alias := method + " " + to + strings.TrimPrefix(path, from)
		if _, exists := ms.fixtures.Endpoints[alias]; !exists {
			aliased[alias] = responses
		}
	}
	ms.routes = append(ms.routes, parseRoutes(aliased)...)
	sortRoutes(ms.routes)
}

// SeedObject inserts a pre-existing object into the mock store.
// Useful for resources that require pre-existing data (e.g., predefined configs).
func (ms *MockServer) SeedObject(storeKey, id string, obj map[string]any) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if ms.store[storeKey] == nil {
		ms.store[storeKey] = make(map[string]any)
	}
	ms.store[storeKey][id] = obj
}

// HasObject reports whether the mock store holds the object.
func (ms *MockServer) HasObject(storeKey, id string) bool {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	_, ok := ms.store[storeKey][id]
	return ok
}

// Object returns a copy of an object in the mock store.
func (ms *MockServer) Object(storeKey, id string) (map[string]any, bool) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	obj, ok := ms.store[storeKey][id].(map[string]any)
	if !ok {
		return nil, false
	}
	return maps.Clone(obj), true
}

// OnOperation registers a hook for a resource type and operation.
func (ms *MockServer) OnOperation(resourceType string, op Operation, hook HookFunc) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if ms.hooks[resourceType] == nil {
		ms.hooks[resourceType] = make(map[Operation][]HookFunc)
	}
	ms.hooks[resourceType][op] = append(ms.hooks[resourceType][op], hook)
}

func (ms *MockServer) handler(w http.ResponseWriter, r *http.Request) {
	// Handle OAuth token endpoint
	if r.URL.Path == "/v1/oauth/token" && r.Method == http.MethodPost {
		ms.handleAuth(w)
		return
	}

	// Handler only looks the route up; ServeHTTP is what fills in the path
	// values the handler reads, so the request goes through the mux again.
	if _, pattern := ms.extra.Handler(r); pattern != "" {
		ms.extra.ServeHTTP(w, r)
		return
	}

	// Match against routes
	for _, rt := range ms.routes {
		if r.Method != rt.method {
			continue
		}
		if matches := rt.pattern.FindStringSubmatch(r.URL.Path); matches != nil {
			ms.handleRoute(w, r, rt, matches)
			return
		}
	}

	ms.writeError(w, 404, "endpoint not found: "+r.Method+" "+r.URL.Path)
}

func (ms *MockServer) handleAuth(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": "mock-token-" + generateUUID(),
		"token_type":   "Bearer",
		"expires_in":   3600,
	})
}

func (ms *MockServer) handleRoute(w http.ResponseWriter, r *http.Request, rt route, matches []string) {
	if r.Method == http.MethodGet && rt.singleton {
		WriteJSON(w, http.StatusOK, rt.response)
		return
	}

	resourceKey := extractResourceKey(rt.template)
	storeKey := normalizeStoreKey(resourceKey)
	var id string
	if len(matches) > 1 {
		id = matches[1]
	}

	ms.mu.Lock()
	defer ms.mu.Unlock()

	if ms.store[storeKey] == nil {
		ms.store[storeKey] = make(map[string]any)
	}

	switch r.Method {
	case http.MethodPost:
		ms.handleCreate(w, r, resourceKey, storeKey, rt.response)
	case http.MethodGet:
		if id != "" {
			ms.handleGet(w, storeKey, id, rt.response)
		} else {
			ms.handleList(w, r, storeKey)
		}
	case http.MethodPatch:
		ms.handleUpdate(w, r, resourceKey, storeKey, id, rt.response)
	case http.MethodPut:
		ms.handlePut(w, r, storeKey, id)
	case http.MethodDelete:
		ms.handleDelete(w, storeKey, id)
	default:
		ms.writeError(w, 405, "method not allowed")
	}
}

func (ms *MockServer) handleCreate(w http.ResponseWriter, r *http.Request, resourceKey, storeKey string, template map[string]any) {
	var obj map[string]any
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		ms.writeError(w, 400, "invalid JSON body")
		return
	}

	uuid := generateUUID()
	id := ms.generateID(resourceKey, uuid)
	obj["id"] = id

	// Set terminal status so provider status-polling succeeds immediately.
	// Resources that implement statusFields() poll until status is "ok".
	// Hooks can override this for testing non-happy paths.
	if _, exists := obj["status"]; !exists {
		obj["status"] = "ok"
	}
	if _, exists := obj["status_detail"]; !exists {
		obj["status_detail"] = ""
	}

	// Merge computed fields
	computed := ms.fixtures.GetComputedFields(ms.getComputedFieldsKey(resourceKey), uuid)
	for k, v := range computed {
		if _, exists := obj[k]; !exists {
			obj[k] = v
		}
	}

	// Apply hooks
	if err := ms.runHooks(resourceKey, OpCreate, obj); err != nil {
		ms.writeError(w, err.Status, err.Detail)
		return
	}

	ms.store[storeKey][id] = obj
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(obj)
}

func (ms *MockServer) handleGet(w http.ResponseWriter, storeKey, id string, template map[string]any) {
	obj, ok := ms.store[storeKey][id]
	if !ok {
		ms.writeError(w, 404, id+" not found")
		return
	}

	objMap := obj.(map[string]any)
	if err := ms.runHooks(storeKey, OpRead, objMap); err != nil {
		ms.writeError(w, err.Status, err.Detail)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(obj)
}

func (ms *MockServer) handleList(w http.ResponseWriter, r *http.Request, storeKey string) {
	var items []any
	for _, obj := range ms.store[storeKey] {
		if ms.matchesFilters(obj.(map[string]any), r.URL.Query()) {
			items = append(items, obj)
		}
	}
	if items == nil {
		items = []any{}
	}

	total := len(items)
	var nextPage *string
	if ms.pageSize > 0 {
		// Stable order so cursor offsets are consistent across pages; map
		// iteration order is otherwise random.
		sort.Slice(items, func(i, j int) bool {
			return fmt.Sprintf("%v", items[i].(map[string]any)["id"]) <
				fmt.Sprintf("%v", items[j].(map[string]any)["id"])
		})
		start := 0
		if cur := r.URL.Query().Get("cursor"); cur != "" {
			if n, err := strconv.Atoi(cur); err == nil && n > 0 {
				start = n
			}
		}
		if start > len(items) {
			start = len(items)
		}
		end := start + ms.pageSize
		if end > len(items) {
			end = len(items)
		}
		if end < len(items) {
			np := strconv.Itoa(end)
			nextPage = &np
		}
		items = items[start:end]
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items":     items,
		"total":     total,
		"next_page": nextPage,
		"has_more":  nextPage != nil,
		"has_next":  nextPage != nil,
	})
}

func (ms *MockServer) handleUpdate(w http.ResponseWriter, r *http.Request, resourceKey, storeKey, id string, template map[string]any) {
	obj, ok := ms.store[storeKey][id]
	if !ok {
		ms.writeError(w, 404, id+" not found")
		return
	}

	var updates map[string]any
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		ms.writeError(w, 400, "invalid JSON body")
		return
	}

	objMap := obj.(map[string]any)
	for k, v := range updates {
		if ms.mergesNested(resourceKey, k) {
			sent, isObject := v.(map[string]any)
			stored, wasObject := objMap[k].(map[string]any)
			if isObject && wasObject {
				mergeInto(stored, sent)
				continue
			}
		}
		objMap[k] = v
	}

	if err := ms.runHooks(resourceKey, OpUpdate, objMap); err != nil {
		ms.writeError(w, err.Status, err.Detail)
		return
	}

	ms.store[storeKey][id] = objMap
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(objMap)
}

// mergeInto applies one object's members onto another, one level deep, which is
// what model_copy(update=...) does: a member is replaced whole, however nested
// it is. Reached only for a field a resource opted into through MergeNested.
func mergeInto(dst, updates map[string]any) {
	maps.Copy(dst, updates)
}

func (ms *MockServer) handleDelete(w http.ResponseWriter, storeKey, id string) {
	if _, ok := ms.store[storeKey][id]; !ok {
		ms.writeError(w, 404, id+" not found")
		return
	}

	obj := ms.store[storeKey][id].(map[string]any)
	if err := ms.runHooks(storeKey, OpDelete, obj); err != nil {
		ms.writeError(w, err.Status, err.Detail)
		return
	}

	delete(ms.store[storeKey], id)
	w.WriteHeader(204)
}

func (ms *MockServer) handlePut(w http.ResponseWriter, r *http.Request, storeKey, id string) {
	// PUT is used for credential/token replacement - just acknowledge success
	if id == "" {
		ms.writeError(w, 400, "missing resource ID")
		return
	}
	if _, ok := ms.store[storeKey][id]; !ok {
		ms.writeError(w, 404, id+" not found")
		return
	}
	w.WriteHeader(200)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
}

// mergesNested resolves the resource the same way runHooks does, since callers
// name it the same way for both: the route yields a plural key and the base
// resource type is the singular one.
func (ms *MockServer) mergesNested(resourceKey, field string) bool {
	for _, key := range []string{resourceKey, ms.getComputedFieldsKey(resourceKey)} {
		if ms.mergeNested[key][field] {
			return true
		}
	}
	return false
}

func (ms *MockServer) runHooks(resourceKey string, op Operation, obj map[string]any) *HookError {
	// Try exact match first, then base resource type
	keys := []string{resourceKey, ms.getComputedFieldsKey(resourceKey)}
	for _, key := range keys {
		if hooks, ok := ms.hooks[key]; ok {
			for _, hook := range hooks[op] {
				if err := hook(op, obj); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (ms *MockServer) matchesFilters(obj map[string]any, params map[string][]string) bool {
	for key, values := range params {
		if key == "cursor" || len(values) == 0 {
			continue
		}
		val := fmt.Sprintf("%v", obj[key])
		if val != values[0] {
			return false
		}
	}
	return true
}

func (ms *MockServer) generateID(resourceKey, uuid string) string {
	prefix := ms.getIDPrefix(resourceKey)
	return prefix + "-" + uuid[:8]
}

func (ms *MockServer) getIDPrefix(resourceKey string) string {
	prefixes := map[string]string{
		"deployments":                 "dep",
		"access_credentials":          "acr",
		"access_policies":             "apl",
		"access_privileges":           "apr",
		"notification_channels":       "nch",
		"notification_configurations": "ncf",
		"integrations":                "int",
		"secret_stores":               "sst",
		"oidc_providers":              "uca",
	}
	// Check for base resource type
	for base, prefix := range prefixes {
		if strings.Contains(resourceKey, base) {
			return prefix
		}
	}
	// Default: first 3 chars
	if len(resourceKey) >= 3 {
		return resourceKey[:3]
	}
	return "id"
}

func (ms *MockServer) getComputedFieldsKey(resourceKey string) string {
	// Map resource paths to computed_fields keys
	if strings.Contains(resourceKey, "access_credentials") {
		return "access_credential"
	}
	if strings.Contains(resourceKey, "access_policies") {
		return "access_policy"
	}
	if strings.Contains(resourceKey, "access_privileges") {
		return "access_privilege"
	}
	if strings.Contains(resourceKey, "deployments") {
		return "deployment"
	}
	if strings.Contains(resourceKey, "notification_channels") {
		return "notification_channel"
	}
	if strings.Contains(resourceKey, "notification_configurations") {
		return "notification_configuration"
	}
	if strings.Contains(resourceKey, "integrations") {
		if strings.Contains(resourceKey, "gitlab") {
			return "gitlab_integration"
		}
		if strings.Contains(resourceKey, "confluence") {
			return "confluence_integration"
		}
		if strings.Contains(resourceKey, "jira") {
			return "jira_integration"
		}
		return "gcp_integration"
	}
	return resourceKey
}

func (ms *MockServer) writeError(w http.ResponseWriter, status int, detail string) {
	WriteError(w, status, detail)
}

// parseRoutes converts fixture endpoints to route patterns.
func parseRoutes(endpoints map[string]map[string]any) []route {
	var routes []route
	for endpoint, responses := range endpoints {
		parts := strings.SplitN(endpoint, " ", 2)
		if len(parts) != 2 {
			continue
		}
		method, path := parts[0], parts[1]

		// Convert path params like {id} to regex
		pattern := "^" + regexp.QuoteMeta(path) + "$"
		pattern = regexp.MustCompile(`\\{[^}]+\\}`).ReplaceAllString(pattern, "([^/]+)")

		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}

		var resp map[string]any
		if r200, ok := responses["200"].(map[string]any); ok {
			resp = r200
		}

		routes = append(routes, route{
			method:    method,
			pattern:   re,
			template:  path,
			response:  resp,
			singleton: isSingleton(path, resp),
		})
	}

	sortRoutes(routes)
	return routes
}

// sortRoutes orders routes so the most specific one matches first.
// /v1/deployments/{deployment_id} also matches
// /v1/deployments/image_pull_credentials, and map iteration order is random, so
// literal paths go ahead of parameterized ones.
func sortRoutes(routes []route) {
	sort.SliceStable(routes, func(i, j int) bool {
		literalI := !strings.Contains(routes[i].template, "{")
		literalJ := !strings.Contains(routes[j].template, "{")
		if literalI != literalJ {
			return literalI
		}
		return routes[i].template < routes[j].template
	})
}

// extractResourceKey extracts resource identifier from path template.
func extractResourceKey(template string) string {
	// Remove /v1/ prefix and parameter placeholders
	path := strings.TrimPrefix(template, "/v1/")
	// Remove trailing /{param}
	if idx := strings.LastIndex(path, "/{"); idx != -1 {
		path = path[:idx]
	}
	return path
}

// normalizeStoreKey maps subtype-specific paths to a shared store key.
// E.g. "access_credentials/postgres" and "access_credentials" share one store.
func normalizeStoreKey(resourceKey string) string {
	bases := []string{"access_credentials", "access_privileges", "access_policies", "integrations"}
	for _, base := range bases {
		if strings.HasPrefix(resourceKey, base) {
			return base
		}
	}
	return resourceKey
}

func generateUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// WriteJSON answers a request served through Handle with status and body.
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

// WriteError answers a request served through Handle with the problem-details
// body the real API sends, which is what client.APIError decodes.
func WriteError(w http.ResponseWriter, status int, detail string) {
	WriteJSON(w, status, map[string]any{
		"status":      status,
		"status_code": status,
		"detail":      detail,
		"title":       http.StatusText(status),
	})
}
