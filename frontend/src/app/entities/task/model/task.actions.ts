import { createActionGroup, props } from '@ngrx/store';
import { TaskAssignModel, TaskCreateModel, TaskEditModel, TaskListQueryModel, TaskModel } from './task.model';
import type { Error } from '@shared/models';

export const actionTask = createActionGroup({
    source: 'Task',
    events: {
        getList: props<{ query: TaskListQueryModel }>(),
        getListSuccess: props<{ tasks: TaskModel[] }>(),
        getListFailed: props<{ errors: Error[] }>(),
        create: props<{ data: TaskCreateModel }>(),
        createFailed: props<{ errors: Error[] }>(),
        createSuccess: props<{ task: TaskModel }>(),
        setTask: props<{ task: TaskModel }>(),
        updateTask: props<{ data: TaskEditModel }>(),
        updateFailed: props<{ errors: Error[] }>(),
        assignTask: props<{ action: TaskAssignModel }>(),
        assignTaskSuccess: props<{ action: TaskAssignModel }>(),
        assignTaskFailed: props<{ errors: Error[] }>(),
        unassignTask: props<{ action: TaskAssignModel }>(),
        unassignTaskSuccess: props<{ action: TaskAssignModel }>(),
        unassignTaskFailed: props<{ errors: Error[] }>(),
        deleteTask: props<{ taskId: number }>(),
        deleteTaskSuccess: props<{ taskId: number }>(),
        deleteTaskFailed: props<{ errors: Error[] }>(),
        deleteTaskBatch: props<{ tasks: number[] }>(),
    },
});
