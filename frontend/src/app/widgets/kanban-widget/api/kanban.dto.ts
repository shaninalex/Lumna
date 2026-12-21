import type { KanbanMoveColumn, KanbanMoveTask, KanbanTransferTask } from '../model/kanban.models';

export interface KanbanMoveColumnDTO {
    board_id: number;
    column_id: number;
    position: string;
}

export interface KanbanMoveTaskDTO {
    task_id: number;
    board_id: number;
    position: string;
}

export interface KanbanTransferTaskDTO {
    task_id: number;
    board_id: number;
    column_id: number;
    position: string;
}

export function toKanbanMoveColumnDTO(m: KanbanMoveColumn): KanbanMoveColumnDTO {
    return {
        board_id: m.boardId,
        column_id: m.columnId,
        position: m.position,
    };
}

export function toKanbanMoveTaskDTO(m: KanbanMoveTask): KanbanMoveTaskDTO {
    return {
        task_id: m.taskId,
        board_id: m.boardId,
        position: m.position,
    };
}

export function toKanbanTransferTaskDTO(m: KanbanTransferTask): KanbanTransferTaskDTO {
    return {
        task_id: m.taskId,
        board_id: m.boardId,
        column_id: m.columnId,
        position: m.position,
    };
}
