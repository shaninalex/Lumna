package column_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/column"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestColumnDeleteResponseTasks(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		deleted   []int
		wantTasks []int
		wantCmd   contract.StageDelete
	}{
		{
			name:      "with_tasks=false returns empty tasks slice instead of null",
			path:      "/columns/7?with_tasks=false",
			deleted:   nil,
			wantTasks: []int{},
			wantCmd:   contract.StageDelete{StageId: 7, WithTasks: false},
		},
		{
			name:      "with_tasks=true returns deleted task ids under tasks key",
			path:      "/columns/7?with_tasks=true",
			deleted:   []int{11, 12},
			wantTasks: []int{11, 12},
			wantCmd:   contract.StageDelete{StageId: 7, WithTasks: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := test.NewApp()
			calls := &test.Calls{}
			test.RecordCommand[contract.StageDelete](t, app, calls, contract.StageDeleteView{
				StageId:      7,
				DeletedTasks: tt.deleted,
			})

			r := test.NewEngine()
			column.Register(test.Resolve(app), r.Group("/columns"))

			w, resp := test.Serve(t, r, http.MethodDelete, tt.path, "")
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d\nbody: %s", w.Code, http.StatusOK, w.Body.String())
			}
			if !resp.Status {
				t.Fatalf("expected success response, got errors: %+v", resp.Errors)
			}

			var payload struct {
				Id    int   `json:"id"`
				Tasks []int `json:"tasks"`
			}
			if err := json.Unmarshal(resp.Data, &payload); err != nil {
				t.Fatalf("unmarshal response data: %v", err)
			}
			if payload.Id != 7 {
				t.Errorf("id = %d, want 7", payload.Id)
			}
			if payload.Tasks == nil {
				t.Fatalf("tasks marshaled as null, want %v", tt.wantTasks)
			}
			if !reflect.DeepEqual(payload.Tasks, tt.wantTasks) {
				t.Errorf("tasks = %v, want %v", payload.Tasks, tt.wantTasks)
			}
			if len(calls.List) != 1 || !reflect.DeepEqual(calls.List[0], tt.wantCmd) {
				t.Errorf("commands = %+v, want [%+v]", calls.List, tt.wantCmd)
			}
		})
	}
}
