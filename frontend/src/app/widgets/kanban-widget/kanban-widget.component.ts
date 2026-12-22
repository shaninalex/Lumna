import { AsyncPipe } from '@angular/common';
import {
    Component,
    effect,
    inject,
    input,
} from '@angular/core';
import { toObservable } from '@angular/core/rxjs-interop';
import { Store } from '@ngrx/store';
import { actionsColumns, ColumnMenuDropdownComponent } from '@entities/column';
import { switchMap, type Observable } from 'rxjs';
import { generateKeyBetween, TimeAgoPipe } from '@shared/utils';
import { selectBoard, type BoardModel } from '@entities/board';
import { TaskCardComponent, actionTask, AddTaskBtnComponent, AddTaskPlusBtnComponent } from '@entities/task';

import type { CdkDragDrop } from '@angular/cdk/drag-drop';
import { CdkDrag, CdkDragHandle, CdkDropList, CdkDropListGroup } from '@angular/cdk/drag-drop';
import type { KanbanCard, KanbanColumn } from './model/kanban.models';
import { KanbanService } from './service';
import { AppRoutes } from '@core';
import { AssignmentDropdown, TaskColumnForm } from '@features/task';
import { ColumnDeletePromptComponent, NewColumnFormComponent } from '@features/stage';
import { selectProjects } from '@entities/project';
import { MatIconButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';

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
export class KanbanBoardWidget {
    readonly appRoutes = inject(AppRoutes);
    boardId = input.required<number>();
    private store = inject(Store);
    projectId = this.store.selectSignal(selectProjects.currentProjectId);
    private kanban = inject(KanbanService);
    board$: Observable<BoardModel | null> = toObservable(this.boardId).pipe(
        switchMap((boardId) => this.store.select(selectBoard.byId(boardId))),
    );
    kolumns$: Observable<KanbanColumn[]> = this.kanban.boardData();

    constructor() {
        effect(() => {
            const boardId = this.boardId();
            this.kanban.setBoardId(boardId);
            this.store.dispatch(actionTask.getList({ query: { boardId } }));
            this.store.dispatch(actionsColumns.loadByBoardId({ boardId }));
        });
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
