import { inject, Injectable, OnDestroy, signal } from '@angular/core';
import type { ColumnModel } from '@entities/column';
import { actionsColumns, selectColumns } from '@entities/column';
import type { TaskModel } from '@entities/task';
import { actionTask, selectTasks } from '@entities/task';
import { Actions, ofType } from '@ngrx/effects';
import { Store } from '@ngrx/store';
import type { Observable } from 'rxjs';
import { BehaviorSubject, combineLatest, filter, Subscription, switchMap, tap } from 'rxjs';
import type { KanbanCard, KanbanColumn, KanbanMoveColumn, KanbanMoveTask, KanbanTransferTask } from '../model/kanban.models';
import { toObservable } from '@angular/core/rxjs-interop';
import { CdkDragDrop, moveItemInArray, transferArrayItem } from '@angular/cdk/drag-drop';
import { compareRanks, generateKeyBetween } from '@shared/utils';
import { actionKanban } from '../model';

interface PendingTaskMove {
    kind: 'move' | 'transfer';
    boardId: number;
    taskId: number;
    position: string;
    columnId?: number;
}

@Injectable()
export class KanbanService implements OnDestroy {
    private store = inject(Store);
    private actions$ = inject(Actions);
    private boardId = signal<number | undefined>(undefined);
    private sub = new Subscription();
    private data: BehaviorSubject<KanbanColumn[]> = new BehaviorSubject<KanbanColumn[]>([]);
    private lastColumns: ColumnModel[] = [];
    private lastTasks: TaskModel[] = [];
    private pendingTaskMoves: PendingTaskMove[] = [];
    private pendingColumnMoves: KanbanMoveColumn[] = [];
    private boardId$ = toObservable(this.boardId).pipe(
        filter((id): id is number => id !== undefined),
    );

    constructor() {
        this.sub.add(
            this.boardId$
                .pipe(
                    switchMap((id) =>
                        combineLatest([
                            this.store.select(selectColumns.byListId(id)),
                            this.store.select(selectTasks.byBoardId(id)),
                        ]),
                    ),
                    tap(([columns, tasks]) => {
                        this.lastColumns = columns;
                        this.lastTasks = tasks;
                        this.rebuild();
                    }),
                )
                .subscribe(),
        );

        this.sub.add(
            this.actions$
                .pipe(
                    ofType(actionTask.setTask),
                    tap(({ task }) => {
                        const idx = this.pendingTaskMoves.findIndex(
                            (op) =>
                                op.taskId === task.id &&
                                op.position === task.position &&
                                (op.kind !== 'transfer' || op.columnId === task.columnId),
                        );
                        if (idx !== -1) {
                            this.pendingTaskMoves.splice(idx, 1);
                            this.rebuild();
                        }
                    }),
                )
                .subscribe(),
        );

        this.sub.add(
            this.actions$
                .pipe(
                    ofType(actionKanban.moveTaskFailed, actionKanban.transferTaskFailed),
                    tap(({ event }) => {
                        const idx = this.pendingTaskMoves.findIndex(
                            (op) =>
                                op.taskId === event.taskId &&
                                op.boardId === event.boardId &&
                                op.position === event.position,
                        );
                        if (idx !== -1) {
                            this.pendingTaskMoves.splice(idx, 1);
                        }
                        this.rebuild();
                    }),
                )
                .subscribe(),
        );

        this.sub.add(
            this.actions$
                .pipe(
                    ofType(actionsColumns.loadByBoardIdSuccess),
                    tap(({ columns }) => {
                        let changed = false;
                        for (const col of columns) {
                            const idx = this.pendingColumnMoves.findIndex(
                                (op) => op.columnId === col.id && op.position === col.position,
                            );
                            if (idx !== -1) {
                                this.pendingColumnMoves.splice(idx, 1);
                                changed = true;
                            }
                        }
                        if (changed) {
                            this.rebuild();
                        }
                    }),
                )
                .subscribe(),
        );

        this.sub.add(
            this.actions$
                .pipe(
                    ofType(actionsColumns.reorderFailed),
                    tap(() => {
                        if (this.pendingColumnMoves.length > 0) {
                            this.pendingColumnMoves.shift();
                        }
                        this.rebuild();
                    }),
                )
                .subscribe(),
        );
    }

    public get cardsCount(): number {
        let tasks = 0;
        this.data.getValue().forEach((value) => (tasks += value.tasks.length));
        return tasks;
    }

    ngOnDestroy(): void {
        this.sub.unsubscribe();
    }

    // Moving columns
    public dropColumn(event: CdkDragDrop<KanbanColumn[]>, boardId: number): void {
        if (event.previousIndex === event.currentIndex) {
            return;
        }
        const columns = [...this.data.getValue()];
        moveItemInArray(columns, event.previousIndex, event.currentIndex);
        const position = this.calculatePosition(columns, event.currentIndex);
        const moveEvent: KanbanMoveColumn = {
            boardId,
            columnId: event.item.data.id,
            position,
        };
        this.pendingColumnMoves.push(moveEvent);
        this.rebuild();
        this.store.dispatch(actionKanban.dropColumn({ event: moveEvent }));
    }

    public moveTask(event: CdkDragDrop<KanbanCard[]>, _column: KanbanColumn, boardId: number): void {
        if (event.previousIndex === event.currentIndex) {
            return;
        }
        const tasks = [...event.container.data];
        moveItemInArray(tasks, event.previousIndex, event.currentIndex);
        const position = this.calculatePosition(tasks, event.currentIndex);
        const task: KanbanCard = event.item.data;
        const moveEvent: KanbanMoveTask = {
            boardId,
            taskId: task.id,
            position,
        };
        this.pendingTaskMoves.push({
            kind: 'move',
            boardId,
            taskId: task.id,
            position,
        });
        this.rebuild();
        this.store.dispatch(actionKanban.moveTask({ event: moveEvent }));
    }

    // moving tasks between columns
    public transferTask(event: CdkDragDrop<KanbanCard[]>, column: KanbanColumn, boardId: number): void {
        const card: KanbanCard = event.item.data;
        const prevTasks = [...event.previousContainer.data];
        const nextTasks = [...event.container.data];
        transferArrayItem(prevTasks, nextTasks, event.previousIndex, event.currentIndex);
        const position = this.calculatePosition(nextTasks, event.currentIndex);
        const transferEvent: KanbanTransferTask = {
            taskId: card.id,
            boardId,
            columnId: column.id,
            position,
        };
        this.pendingTaskMoves.push({
            kind: 'transfer',
            boardId,
            taskId: card.id,
            columnId: column.id,
            position,
        });
        this.rebuild();
        this.store.dispatch(actionKanban.transferTask({ event: transferEvent }));
    }

    public setBoardId(boardId: number) {
        this.boardId.set(boardId);
    }

    public boardData(): Observable<KanbanColumn[]> {
        return this.data.asObservable();
    }

    public getColumnsLength(): number {
        return this.data.getValue().length;
    }

    public nextColumnPosition(): string {
        const columns = this.data.getValue();
        const last = columns[columns.length - 1]?.position;
        return generateKeyBetween(last, null);
    }

    private rebuild(): void {
        const boardId = this.boardId();
        const columns = this.lastColumns
            .map((col) => {
                let updated = col;
                for (const op of this.pendingColumnMoves) {
                    if (op.boardId === boardId && op.columnId === col.id) {
                        updated = { ...updated, position: op.position };
                    }
                }
                return updated;
            })
            .sort((a, b) => compareRanks(a.position, b.position));

        const tasks = this.lastTasks.map((task) => {
            let updated = task;
            for (const op of this.pendingTaskMoves) {
                if (op.boardId === boardId && op.taskId === task.id) {
                    updated =
                        op.kind === 'transfer' && op.columnId !== undefined
                            ? { ...updated, columnId: op.columnId, position: op.position }
                            : { ...updated, position: op.position };
                }
            }
            return updated;
        });

        const kolumns: KanbanColumn[] = columns.map((col) => ({
            ...col,
            tasks: tasks
                .filter((t) => t.columnId === col.id)
                .sort((a, b) => compareRanks(a.position, b.position)),
        }));

        this.data.next(kolumns);
    }

    private calculatePosition<T extends { position: string }>(items: T[], index: number): string {
        const prev = items[index - 1]?.position;
        const next = items[index + 1]?.position;
        return generateKeyBetween(prev, next);
    }
}
