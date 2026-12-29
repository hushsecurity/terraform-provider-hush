package acc_tests

import (
	"maps"
	"net/http"
	"slices"
	"strconv"

	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

// The scan engine routes of the fake.

// fakeEngineType is what the fake knows of a type of scan engine.
type fakeEngineType struct {
	config []string // the settings returned in config
	other  []string // those returned next to it
	auth   string   // the credential, returned without its secret
}

var (
	fakeEngineTypes = map[string]fakeEngineType{
		"lua": {config: []string{"script", "params"}, other: []string{"supports_mask"}, auth: "auth"},
		"google_dlp": {
			config: []string{"project_id", "info_types", "region", "inspect_template"}, auth: "credential",
		},
		"microsoft_purview": {
			config: []string{"tenant_id", "user_id", "use_entra_user"}, auth: "credential",
		},
	}
	// The members of a credential the API never returns.
	engineSecretKeys = []string{"token", "password", "value", "client_secret", "api_key", "service_account_key"}

	engines = map[string]map[string]any{
		"sce-builtin": {
			"id": "sce-builtin", "type": "pii_simple", "name": "acc-pii", "display_name": "PII",
			"deployment_ids": []any{mockDeploymentID}, "supports_mask": true,
		},
	}
	engineAuths  = map[string]map[string]any{} // engine id -> its credential as last sent
	nextEngineID int
)

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		const path = "/v1/scan_engines"
		ms.Handle("GET "+path, heimdall.listEngines)
		ms.Handle("POST "+path+"/{type}", heimdall.createEngine)
		ms.Handle("GET "+path+"/{id}", heimdall.getEngine)
		ms.Handle("PATCH "+path+"/{id}", heimdall.patchEngine)
		ms.Handle("DELETE "+path+"/{id}", heimdall.deleteEngine)
		ms.Handle("GET "+path+"/{id}/{type}", heimdall.getEngine)
		ms.Handle("PATCH "+path+"/{id}/{type}", heimdall.patchTypedEngine)
	})
}

// storeEngine applies the settings in body to the engine as it is returned.
func storeEngine(engine, body map[string]any, typ fakeEngineType) {
	config := maps.Clone(engine["config"].(map[string]any))
	for key, value := range body {
		switch {
		case slices.Contains(typ.config, key):
			config[key] = value
		case key != typ.auth:
			engine[key] = value
		case value == nil:
			engine[key] = nil
			delete(engineAuths, engine["id"].(string))
		default:
			auth := value.(map[string]any)
			engineAuths[engine["id"].(string)] = auth
			shown := maps.Clone(auth)
			for _, secret := range engineSecretKeys {
				delete(shown, secret)
			}
			engine[key] = shown
		}
	}
	engine["config"] = config
}

func engineBody(w http.ResponseWriter, r *http.Request, allowed ...string) map[string]any {
	var body map[string]any
	if !decodeBody(w, r, &body) {
		return nil
	}
	for key := range body {
		if !slices.Contains(allowed, key) {
			testutil.WriteError(w, http.StatusUnprocessableEntity, "unknown field "+key)
			return nil
		}
	}
	return body
}

func (typ fakeEngineType) keys() []string {
	return slices.Concat(typ.config, typ.other, []string{typ.auth})
}

func (h *fakeHeimdall) createEngine(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	name := r.PathValue("type")
	typ, ok := fakeEngineTypes[name]
	if !ok {
		testutil.WriteError(w, http.StatusNotFound, r.URL.Path)
		return
	}
	body := engineBody(w, r, append(typ.keys(), "name", "display_name", "deployment_ids")...)
	if body == nil {
		return
	}
	for _, engine := range engines {
		if engine["name"] == body["name"] {
			testutil.WriteError(w, http.StatusConflict, "the name is taken")
			return
		}
	}
	nextEngineID++
	id := "sce-acc" + strconv.Itoa(nextEngineID)
	engine := map[string]any{"id": id, "type": name, "supports_mask": false, "config": map[string]any{}}
	storeEngine(engine, body, typ)
	engines[id] = engine
	testutil.WriteJSON(w, http.StatusCreated, engine)
}

// findEngine is the engine the path names; one of another type than the
// path's is not found.
func findEngine(w http.ResponseWriter, r *http.Request) map[string]any {
	engine, typ := engines[r.PathValue("id")], r.PathValue("type")
	if engine == nil || (typ != "" && engine["type"] != typ) {
		testutil.WriteError(w, http.StatusNotFound, "engine "+r.PathValue("id"))
		return nil
	}
	return engine
}

func (h *fakeHeimdall) listEngines(w http.ResponseWriter, _ *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	testutil.WriteJSON(w, http.StatusOK, map[string]any{
		"items": slices.Collect(maps.Values(engines)), "next_page": nil,
	})
}

func (h *fakeHeimdall) getEngine(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if engine := findEngine(w, r); engine != nil {
		testutil.WriteJSON(w, http.StatusOK, engine)
	}
}

func (h *fakeHeimdall) patchEngine(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	engine := findEngine(w, r)
	if engine == nil {
		return
	}
	if body := engineBody(w, r, "display_name", "deployment_ids"); body != nil {
		maps.Copy(engine, body)
		testutil.WriteJSON(w, http.StatusOK, engine)
	}
}

func (h *fakeHeimdall) patchTypedEngine(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	engine := findEngine(w, r)
	if engine == nil {
		return
	}
	typ := fakeEngineTypes[r.PathValue("type")]
	if body := engineBody(w, r, typ.keys()...); body != nil {
		if body["tenant_id"] != nil && body["credential"] == nil {
			testutil.WriteError(w, http.StatusUnprocessableEntity, "tenant_id changes only with credential")
			return
		}
		storeEngine(engine, body, typ)
		testutil.WriteJSON(w, http.StatusOK, engine)
	}
}

func (h *fakeHeimdall) deleteEngine(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if engine := findEngine(w, r); engine != nil {
		delete(engines, r.PathValue("id"))
		testutil.WriteJSON(w, http.StatusOK, engine)
	}
}
