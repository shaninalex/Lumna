import { AsyncPipe } from '@angular/common';
import type { OnInit } from '@angular/core';
import {
    Component,
    DestroyRef,
    effect,
    inject,
    input,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Actions, ofType } from '@ngrx/effects';
import { Store } from '@ngrx/store';
import { actionsColumns, ColumnMenuDropdownComponent } from '@entities/column';
import { filter, tap, type Observable } from 'rxjs';
import { generateKeyBetween, TimeAgoPipe } from '@shared/utils';
import type { Error } from '@shared/models';
import { selectBoard, type BoardModel } from '@entities/board';
import { TaskCardComponent, actionTask, AddTaskBtnComponent, AddTaskPlusBtnComponent } from '@entities/task';

import type { CdkDragDrop } from '@angular/cdk/drag-drop';
import { CdkDrag, CdkDragHandle, CdkDropList, CdkDropListGroup } from '@angular/cdk/drag-drop';
import type { KanbanCard, KanbanColumn } from './model/kanban.models';
import { actionKanban } from './model/kanban.actions';
import { KanbanService } from './service';
import { AppRoutes } from '@core';
import { AssignmentDropdown, TaskColumnForm } from '@features/task';
import { ColumnDeletePromptComponent, NewColumnFormComponent } from '@features/stage';
import { selectProjects } from '@entities/project';
import { MatIconButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatSnackBar } from '@angular/material/snack-bar';

@Component({
    selector: 'lu-kanban-board-feature',
    imports: [
        TaskColumnForm,
        AddTaskBtnComponent,
        AddTaskPlusBtnComponent,
        CdkDropListGroup,
        CdkDropList,
        CdkDrag,
        CdkDragHandle,
        AsyncPipe,
        NewColumnFormComponent,
        TimeAgoPipe,
        TaskCardComponent,
        AssignmentDropdown,
        ColumnMenuDropdownComponent,
        ColumnDeletePromptComponent,
        MatIconButton,
        MatIcon,
    ],
    templateUrl: './kanban-widget.component.html',
    styleUrl: './kanban-widget.component.scss',
    providers: [KanbanService],
})
export class KanbanBoardWidget implements OnInit {
    readonly appRoutes = inject(AppRoutes);
    boardId = input.required<number>();
    board$: Observable<BoardModel>;
    private store = inject(Store);
    projectId = this.store.selectSignal(selectProjects.currentProjectId);
    private actions$ = inject(Actions);
    private destroyRef = inject(DestroyRef);
    private kanban = inject(KanbanService);
    private snackBar = inject(MatSnackBar);
    kolumns$: Observable<KanbanColumn[]> = this.kanban.boardData();

    constructor() {
        effect(() => {
            this.kanban.setBoardId(this.boardId());
        });
    }

    ngOnInit() {
        const _q = { boardId: this.boardId() };
        this.store.dispatch(actionTask.getList({ query: _q }));
        this.store.dispatch(actionsColumns.loadByBoardId(_q));
        this.board$ = this.store
            .select(selectBoard.byId(_q.boardId))
            .pipe(filter((board) => board !== null));

        this.actions$
            .pipe(
                ofType(
                    actionKanban.moveTaskFailed,
                    actionKanban.transferTaskFailed,
                    actionsColumns.reorderFailed,
                ),
                takeUntilDestroyed(this.destroyRef),
                tap(({ errors }) => this.showError(errors)),
            )
            .subscribe();
    }

    private showError(errors: Error[]): void {
        const message =
            errors
                .map((e) => e.message)
                .filter(Boolean)
                .join('. ') || 'Failed to save changes.';
        this.snackBar.open(message, 'Dismiss', { duration: 5000 });
    }

    dropColumn(event: CdkDragDrop<KanbanColumn[]>): void {
        this.kanban.dropColumn(event, this.boardId());
    }

    dropTask(event: CdkDragDrop<KanbanCard[]>, column: KanbanColumn): void {
        const isSameList = event.previousContainer === event.container;

        if (isSameList) {
            this.kanban.moveTask(event, column, this.boardId());
        } else {
            this.kanban.transferTask(event, column, this.boardId());
        }
    }

    public columnsAmount(): number {
        return this.kanban.getColumnsLength();
    }

    public nextColumnPosition(): string {
        return this.kanban.nextColumnPosition();
    }

    public nextTaskPositionTop(tasks: KanbanCard[]): string {
        return generateKeyBetween(null, tasks[0]?.position);
    }

    public nextTaskPositionBottom(tasks: KanbanCard[]): string {
        return generateKeyBetween(tasks[tasks.length - 1]?.position, null);
    }

    public cardsAmount(): number {
        return this.kanban.cardsCount;
    }
}
