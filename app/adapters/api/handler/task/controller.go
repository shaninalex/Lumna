package task

import (
	"encoding/json"
	"fmt"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
)

func Register(resolve core.Resolve, router *gin.RouterGroup) {
	router.GET("", handleList(resolve))
	router.POST("", handleCreate(resolve))
	router.POST("move", handleBoardAction(resolve))
	router.PATCH(":task_id", handleTaskUpdate(resolve))
	router.PUT(":task_id/assignees/:identity_id", handleTaskAssign(resolve))
	router.DELETE(":task_id/assignees/:identity_id", handleTaskUnassign(resolve))
	router.DELETE(":task_id", handleTaskDelete(resolve))
}

func handleList(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		boardID, err := httpx.GetQueryInt(c, "board_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		columnID, err := httpx.GetQueryIntOptional(c, "column_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		assigneeID, err := httpx.GetQueryIntOptional(c, "assignee_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		limit, err := httpx.GetQueryIntOptional(c, "limit")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		offset, err := httpx.GetQueryIntOptional(c, "offset")
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		results, err := contract.AskWorkItemList(c.Request.Context(), resolve(), contract.WorkItemList{
			ScopeId:    boardID,
			StageId:    columnID,
			AssigneeId: assigneeID,
			Search:     c.Query("search"),
			Limit:      limit,
			Offset:     offset,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		tasks := make([]taskDTO, len(results.Items))
		for i, task := range results.Items {
			tasks[i] = toTaskDTO(task)
		}

		httpx.Success(c, tasks)
	}
}

func handleCreate(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := httpx.BindPayload(c, taskCreateDTO{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		result, err := contract.ExecWorkItemCreate(c.Request.Context(), resolve(), contract.WorkItemCreate{
			Title:       data.Title,
			Description: data.Body,
			ProjectId:   data.ProjectId,
			Position:    data.Position,
			StageId:     data.ColumnId,
			ScopeId:     data.BoardId,
			DueTo:       data.DueTo,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Success(c, toTaskDTO(result))
	}
}

func handleBoardAction(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := httpx.BindPayload(c, boardActionPayload{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		switch data.Action {
		case boardActionMoveTask:
			var action boardActionMoveTaskDTO
			if err := json.Unmarshal(data.Data, &action); err != nil {
				httpx.Fail(c, httpx.Invalid(err))
				return
			}
			actionMoveWorkItem(c, resolve, action)
			return

		case boardActionMoveColumn:
			var action boardActionMoveColumnDTO
			if err := json.Unmarshal(data.Data, &action); err != nil {
				httpx.Fail(c, httpx.Invalid(err))
				return
			}
			actionMoveColumn(c, resolve, action)
			return

		case boardActionChangeStage:
			var action boardActionTransferTaskDTO
			if err := json.Unmarshal(data.Data, &action); err != nil {
				httpx.Fail(c, httpx.Invalid(err))
				return
			}
			actionTransferWorkItem(c, resolve, action)
			return

		default:
			httpx.Fail(c, httpx.Invalid(errInvalidBoardAction))
			return
		}
	}
}

func actionMoveWorkItem(c *gin.Context, resolve core.Resolve, action boardActionMoveTaskDTO) {
	result, err := contract.ExecWorkItemMove(c.Request.Context(), resolve(), contract.WorkItemMove{
		WorkItemId: action.TaskId,
		Rank:       action.Position,
		ScopeId:    action.BoardId,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Success(c, toTaskDTO(result))
}

func actionTransferWorkItem(c *gin.Context, resolve core.Resolve, action boardActionTransferTaskDTO) {
	result, err := contract.ExecWorkItemTransfer(c.Request.Context(), resolve(), contract.WorkItemTransfer{
		WorkItemId: action.TaskId,
		Rank:       action.Position,
		ScopeId:    action.BoardId,
		StageId:    action.ColumnId,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Success(c, toTaskDTO(result))
}

func actionMoveColumn(c *gin.Context, resolve core.Resolve, action boardActionMoveColumnDTO) {
	result, err := contract.ExecStageMove(c.Request.Context(), resolve(), contract.StageMove{
		StageId:  action.ColumnId,
		Position: action.Position,
		ScopeId:  action.BoardId,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Success(c, toColumnDTO(result))
}

func handleTaskUpdate(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskId, err := httpx.GetParamInt(c, "task_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		data, err := httpx.BindPayload(c, taskUpdateDTO{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		result, err := contract.ExecWorkItemUpdate(c.Request.Context(), resolve(), contract.WorkItemUpdate{
			WorkItemId:  taskId,
			Title:       data.Title,
			Description: data.Body,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Success(c, toTaskDTO(result))
	}
}

func handleTaskAssign(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskId, err := httpx.GetParamInt(c, "task_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		identityId, err := httpx.GetParamInt(c, "identity_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		_, err = contract.ExecWorkItemAssign(c.Request.Context(), resolve(), contract.WorkItemAssign{
			WorkItemId: taskId,
			IdentityId: identityId,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Success(c, nil)
	}
}

func handleTaskUnassign(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskId, err := httpx.GetParamInt(c, "task_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		identityId, err := httpx.GetParamInt(c, "identity_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		_, err = contract.ExecWorkItemUnassign(c.Request.Context(), resolve(), contract.WorkItemUnassign{
			WorkItemId: taskId,
			IdentityId: identityId,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Success(c, nil)
	}
}

func handleTaskDelete(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskId, err := httpx.GetParamInt(c, "task_id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		_, err = contract.ExecWorkItemDelete(c.Request.Context(), resolve(), contract.WorkItemDelete{
			WorkItemId: taskId,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Success(c, true, fmt.Sprintf("Task [%d] deleted.", taskId))
	}
}
