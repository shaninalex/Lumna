import {
    Component,
    computed,
    DestroyRef,
    effect,
    inject,
    input,
    OnDestroy,
    signal,
    WritableSignal,
} from '@angular/core';
import { Store } from '@ngrx/store';
import { TimeAgoPipe } from '@shared/utils';
import { AppRoutes } from '@core';
import { filter, tap } from 'rxjs';
import { form, FormField, required } from '@angular/forms/signals';
import { DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { actionTask, selectTasks, TaskEditModel } from '@entities/task';
import { selectBoard } from '@entities/board';
import {
    NgxEditorComponent,
    NgxEditorMenuComponent,
    Editor,
    Toolbar,
    toDoc,
    toHTML,
} from 'ngx-editor';
import { FormsModule } from '@angular/forms';
import { MatButton } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInput } from '@angular/material/input';
import { MatListModule } from '@angular/material/list';
import { defaultToolbar, SpinnerComponent } from '@shared/ui';
import { Actions, ofType } from '@ngrx/effects';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';

@Component({
    selector: 'lu-task-detail-view',
    imports: [
        TimeAgoPipe,
        DatePipe,
        RouterLink,
        FormField,
        NgxEditorComponent,
        NgxEditorMenuComponent,
        FormsModule,
        SpinnerComponent,
        MatButton,
        MatCardModule,
        MatFormFieldModule,
        MatInput,
        MatListModule,
    ],
    templateUrl: './task-detail-view.html',
})
export class TaskDetailView implements OnDestroy {
    readonly appRoutes = inject(AppRoutes);
    private readonly actions$ = inject(Actions);
    private readonly destroyRef = inject(DestroyRef);
    private readonly store = inject(Store);

    taskId = input.required<number>();

    private readonly taskEntities = this.store.selectSignal(selectTasks.entities);
    private readonly boardEntities = this.store.selectSignal(selectBoard.entities);

    readonly task = computed(() => this.taskEntities()[this.taskId()]);
    readonly board = computed(() => {
        const task = this.task();
        return task ? this.boardEntities()[task.boardId] : undefined;
    });

    taskEditFormModel: WritableSignal<TaskEditModel> = signal<TaskEditModel>({
        taskId: 0,
        title: '',
        body: '',
    });
    taskEditForm = form(this.taskEditFormModel, (schemaPath) => {
        required(schemaPath.taskId, { message: 'Task ID is required' });
        required(schemaPath.title, { message: 'Title is required' });
    });

    readonly editor = new Editor();
    readonly toolbar: Toolbar = defaultToolbar;
    readonly html = signal<Record<string, unknown> | string>('');
    readonly loading = signal(false);

    private initializedTaskId: number | null = null;

    constructor() {
        effect(() => {
            const task = this.task();
            if (!task) {
                this.initializedTaskId = null;
                return;
            }
            if (this.initializedTaskId === task.id) {
                return;
            }
            this.initializedTaskId = task.id;
            this.taskEditFormModel.set({
                taskId: task.id,
                title: task.title,
                body: task.body ?? '',
            });
            this.html.set(toDoc(task.body || '', this.editor.schema));
        });

        this.actions$
            .pipe(
                ofType(actionTask.updateTask),
                filter(({ data }) => data.taskId === this.taskId()),
                tap(() => this.loading.set(true)),
                takeUntilDestroyed(this.destroyRef),
            )
            .subscribe();

        this.actions$
            .pipe(
                ofType(actionTask.setTask),
                filter(({ task }) => task.id === this.taskId()),
                tap(() => this.loading.set(false)),
                takeUntilDestroyed(this.destroyRef),
            )
            .subscribe();

        this.actions$
            .pipe(
                ofType(actionTask.updateFailed),
                tap(() => this.loading.set(false)),
                takeUntilDestroyed(this.destroyRef),
            )
            .subscribe();
    }

    ngOnDestroy(): void {
        this.editor.destroy();
    }

    onBodyChange(content: Record<string, unknown> | string): void {
        const renderedHtml =
            typeof content === 'string' ? content : toHTML(content, this.editor.schema);
        this.taskEditForm.body().value.set(renderedHtml);
    }

    submit(event: Event): void {
        event.preventDefault();
        const _data = this.taskEditFormModel();
        this.store.dispatch(
            actionTask.updateTask({
                data: {
                    taskId: _data.taskId,
                    title: _data.title.trim(),
                    body: _data.body.trim(),
                },
            }),
        );
    }
}
