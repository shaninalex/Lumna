export interface TaskModel {
    id: number;
    title: string;
    body: string;
    completed: boolean;
    meta: string;
    projectId: number;
    boardId: number;
    columnId: number;
    position: string;
    ownerId: number;
    assignees: number[];
    dueTo?: Date;
    createdAt: Date;
    updatedAt?: Date;
}

export interface TaskCreateModel {
    title: string;
    body: string;
    projectId: number;
    position: string;
    columnId: number;
    boardId: number;
    dueTo?: Date;
}

export const taskCreateModelDefault: Readonly<TaskCreateModel> = Object.freeze({
    title: '',
    body: '',
    projectId: 0,
    position: '',
    columnId: 0,
    boardId: 0,
});

export interface TaskListQueryModel {
    boardId: number;
}

export interface TaskEditModel {
    taskId: number;
    title: string;
    body: string;
}

export interface TaskAssignModel {
    taskId: number;
    identityId: number;
}
