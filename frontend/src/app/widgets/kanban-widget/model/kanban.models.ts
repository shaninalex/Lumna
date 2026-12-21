import type { ColumnModel } from '@entities/column';
import type { TaskModel } from '@entities/task';

export type KanbanColumn = ColumnModel & { tasks: KanbanCard[] };

export type KanbanCard = TaskModel; // & { column: number; position: number };

export interface KanbanMoveTask {
    taskId: number;
    position: string;
    boardId: number;
}

export interface KanbanTransferTask {
    taskId: number;
    boardId: number;
    columnId: number;
    position: string;
}

export interface KanbanMoveColumn {
    boardId: number;
    columnId: number;
    position: string;
}
