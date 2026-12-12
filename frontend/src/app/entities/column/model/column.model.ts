export interface ColumnModel {
    id: number;
    title: string;
    meta: ColumnMeta;
    boardId: number;
    position: string;
    createdAt: Date;
    updateAt: Date;
}

export interface ColumnPayloadModel {
    title: string;
    order: string;
    boardId: number;
}

export interface ColumnMeta {
    color: string;
    icon: string;
    expanded: boolean;
}

export interface ColumnDeleteModel {
    id: number;
    withTasks: boolean;
}

export interface ColumnDeleteResponseModel {
    id: number;
    tasks: number[];
}
