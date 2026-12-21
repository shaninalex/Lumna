import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { ColumnModel } from '@entities/column';
import { TaskModel } from '@entities/task';
import { APIResponse } from '@shared/models';
import { map, Observable } from 'rxjs';
import type { KanbanMoveColumn, KanbanMoveTask, KanbanTransferTask } from '../model';
import { ColumnModelDTO, toColumnModel } from '@entities/column/api/column.dto';
import { TaskModelDTO, toTaskModel } from '@entities/task/api/task.dto';
import type { KanbanMoveColumnDTO, KanbanMoveTaskDTO, KanbanTransferTaskDTO } from './kanban.dto';
import { toKanbanMoveColumnDTO, toKanbanMoveTaskDTO, toKanbanTransferTaskDTO } from './kanban.dto';

interface BoardAction {
    action: 'move_column' | 'move_task' | 'change_stage';
    data: KanbanMoveColumnDTO | KanbanMoveTaskDTO | KanbanTransferTaskDTO;
}

@Injectable()
export class KanbanApi {
    private http = inject(HttpClient);

    SetColumns(data: KanbanMoveColumn): Observable<ColumnModel> {
        const payload: BoardAction = {
            action: 'move_column',
            data: toKanbanMoveColumnDTO(data),
        };
        return this.http
            .post<APIResponse<ColumnModelDTO>>(`/api/v1/tasks/move`, payload, { withCredentials: true })
            .pipe(map((response) => toColumnModel(response.data)));
    }

    TaskAction(action: 'move_task', data: KanbanMoveTask): Observable<TaskModel>;
    TaskAction(action: 'change_stage', data: KanbanTransferTask): Observable<TaskModel>;
    TaskAction(
        action: 'move_task' | 'change_stage',
        data: KanbanMoveTask | KanbanTransferTask,
    ): Observable<TaskModel> {
        const payload: BoardAction =
            action === 'move_task'
                ? { action, data: toKanbanMoveTaskDTO(data as KanbanMoveTask) }
                : { action, data: toKanbanTransferTaskDTO(data as KanbanTransferTask) };
        return this.http
            .post<APIResponse<TaskModelDTO>>(`/api/v1/tasks/move`, payload, { withCredentials: true })
            .pipe(map((response) => toTaskModel(response.data)));
    }
}
