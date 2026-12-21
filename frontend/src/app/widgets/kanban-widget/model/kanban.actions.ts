import { createActionGroup, props } from '@ngrx/store';
import type { Error } from '@shared/models';
import type { KanbanMoveColumn, KanbanMoveTask, KanbanTransferTask } from './kanban.models';

export const actionKanban = createActionGroup({
    source: 'Kanban',
    events: {
        dropColumn: props<{ event: KanbanMoveColumn }>(),
        moveTask: props<{ event: KanbanMoveTask }>(),
        moveTaskFailed: props<{ event: KanbanMoveTask; errors: Error[] }>(),
        transferTask: props<{ event: KanbanTransferTask }>(),
        transferTaskFailed: props<{ event: KanbanTransferTask; errors: Error[] }>(),
    },
});
