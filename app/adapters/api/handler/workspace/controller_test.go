package workspace_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/workspace"
	"gitlab.com/shaninalex/lumna/app/modules/workspace/contract"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestWorkspaceMemberEndpoints(t *testing.T) {
	joined := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	app := test.NewApp()
	calls := &test.Calls{}
	test.RecordQuery[contract.MembersList](t, app, calls, []contract.MemberView{
		{
			ID:          42,
			IdentityID:  7,
			Email:       "alice@example.com",
			FullName:    "Alice",
			Role:        "admin",
			DateJoined:  joined,
			WorkspaceId: 3,
		},
	})
	test.RecordCommand[contract.RemoveMember](t, app, calls, true)

	router := test.NewEngine()
	workspace.Register(test.Resolve(app), router.Group("/workspaces"))

	t.Run("GET members returns membership id and identity_id", func(t *testing.T) {
		calls.List = nil
		w, resp := test.Serve(t, router, http.MethodGet, "/workspaces/3/members", "")
		if w.Code != http.StatusOK || !resp.Status {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}

		var data []struct {
			ID          int    `json:"id"`
			IdentityID  int    `json:"identity_id"`
			WorkspaceID int    `json:"workspace_id"`
			Email       string `json:"email"`
		}
		if err := json.Unmarshal(resp.Data, &data); err != nil {
			t.Fatalf("decode data: %v", err)
		}
		if len(data) != 1 {
			t.Fatalf("expected 1 member, got %+v", data)
		}
		if data[0].ID != 42 || data[0].IdentityID != 7 || data[0].WorkspaceID != 3 {
			t.Fatalf("unexpected member payload: %+v", data[0])
		}
	})

	t.Run("DELETE member dispatches RemoveMember with member_id and workspace_id", func(t *testing.T) {
		calls.List = nil
		w, resp := test.Serve(t, router, http.MethodDelete, "/workspaces/3/members/42", "")
		if w.Code != http.StatusOK || !resp.Status {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}

		want := contract.RemoveMember{MemberID: 42, WorkspaceID: 3}
		if len(calls.List) != 1 || !reflect.DeepEqual(calls.List[0], want) {
			t.Fatalf("got calls=%+v, want [%+v]", calls.List, want)
		}
	})

	t.Run("DELETE member rejects non-numeric member_id", func(t *testing.T) {
		calls.List = nil
		w, _ := test.Serve(t, router, http.MethodDelete, "/workspaces/3/members/abc", "")
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		if len(calls.List) != 0 {
			t.Fatalf("expected no command calls, got %+v", calls.List)
		}
	})
}
