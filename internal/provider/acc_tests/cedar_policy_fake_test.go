package acc_tests

import (
	"maps"
	"net/http"
	"slices"
	"strconv"

	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

// The Cedar policy routes of the fake.

var (
	cedarKeys = map[string]bool{
		"name": true, "policy": true, "enabled": true, "mode": true, "on_error": true,
	}
	cedarPolicies = map[string][]map[string]any{} // application id -> its policies
	nextCedarID   int
)

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		const path = "/v1/applications/{id}/cedar_policies"
		// POST {id}/cedar_policies would overlap mcp/{app}.
		ms.Handle("POST /v1/applications/{id}/{sub}", heimdall.addCedarPolicy)
		ms.Handle("GET "+path, heimdall.listCedarPolicies)
		ms.Handle("PATCH "+path+"/{policy_id}", heimdall.changeCedarPolicy)
		ms.Handle("DELETE "+path+"/{policy_id}", heimdall.changeCedarPolicy)
	})
}

func cedarBody(w http.ResponseWriter, r *http.Request) map[string]any {
	var body map[string]any
	if !decodeBody(w, r, &body) {
		return nil
	}
	if key := unknownKey(body, cedarKeys); key != "" {
		testutil.WriteError(w, http.StatusUnprocessableEntity, "unknown field "+key)
		return nil
	}
	return body
}

func (h *fakeHeimdall) addCedarPolicy(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := r.PathValue("id")
	if r.PathValue("sub") != "cedar_policies" || h.apps[id] == nil {
		testutil.WriteError(w, http.StatusNotFound, r.URL.Path)
		return
	}
	body := cedarBody(w, r)
	if body == nil {
		return
	}
	if len(cedarPolicies[id]) == 0 {
		cedarPolicies[id] = []map[string]any{{
			"id": "cpl-starter" + id, "name": "Allow by default", "enabled": true,
			"policy": "permit (principal, action, resource);", "mode": "enforce", "on_error": "deny",
		}}
	}
	nextCedarID++
	body["id"] = "cpl-acc" + strconv.Itoa(nextCedarID)
	cedarPolicies[id] = append(cedarPolicies[id], body)
	testutil.WriteJSON(w, http.StatusOK, cedarPolicies[id])
}

func (h *fakeHeimdall) listCedarPolicies(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := r.PathValue("id")
	if h.apps[id] == nil {
		testutil.WriteError(w, http.StatusNotFound, "application "+id)
		return
	}
	testutil.WriteJSON(w, http.StatusOK, cedarPolicies[id])
}

func (h *fakeHeimdall) changeCedarPolicy(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := r.PathValue("id")
	i := slices.IndexFunc(cedarPolicies[id], func(p map[string]any) bool {
		return p["id"] == r.PathValue("policy_id")
	})
	if i < 0 {
		testutil.WriteError(w, http.StatusNotFound, "policy "+r.PathValue("policy_id"))
		return
	}
	if r.Method == http.MethodDelete {
		cedarPolicies[id] = slices.Delete(cedarPolicies[id], i, i+1)
	} else {
		body := cedarBody(w, r)
		if body == nil {
			return
		}
		old := cedarPolicies[id][i]
		if body["policy"] == old["policy"] {
			testutil.WriteError(w, http.StatusUnprocessableEntity, "the policy hasn't changed")
			return
		}
		maps.Copy(old, body)
	}
	testutil.WriteJSON(w, http.StatusOK, cedarPolicies[id])
}
