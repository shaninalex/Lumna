import {
    Component,
    DestroyRef,
    ElementRef,
    HostListener,
    inject,
    input,
    OnInit,
    signal,
    WritableSignal,
} from '@angular/core';
import { Actions, ofType } from '@ngrx/effects';
import { actionUI } from '@core/store/ui';
import { tap } from 'rxjs';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { actionTask, TaskCreateModel, taskCreateModelDefault } from '@entities/task';
import { disabled, form, FormField } from '@angular/forms/signals';
import { Store } from '@ngrx/store';
import { MatIconButton } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIcon } from '@angular/material/icon';
import { MatInput } from '@angular/material/input';

@Component({
    imports: [FormField, MatIconButton, MatFormFieldModule, MatIcon, MatInput],
    selector: 'lu-task-column-form',
    styleUrl: './task-column-form.scss',
    templateUrl: './task-column-form.html',
})
export class TaskColumnForm implements OnInit {
    position = input.required<string>();
    columnId = input.required<number>();

    boardId = input.required<number>();
    taskCount = input.required<number>();
    projectId = input<number | null>();
    nextPosition = input.required<string>();

    visible = signal(false);
    submitting = signal(false);
    taskEditFormModel: WritableSignal<TaskCreateModel> = signal<TaskCreateModel>({
        ...taskCreateModelDefault,
    });
    taskEditForm = form(this.taskEditFormModel, (schemaPath) => {
        disabled(schemaPath.title, { when: () => this.submitting() });
    });
    private actions$ = inject(Actions);
    private destroyRef = inject(DestroyRef);
    private elementRef = inject(ElementRef);
    private store = inject(Store);

    submit(event: Event) {
        event.preventDefault();
        const pr = this.projectId();
        const current = this.taskEditFormModel();
        if (this.submitting() || !pr || !current.title.trim()) {
            return;
        }
        const data: TaskCreateModel = {
            ...current,
            position: this.nextPosition(),
            projectId: pr,
            columnId: this.columnId(),
            boardId: this.boardId(),
        };
        this.submitting.set(true);
        this.store.dispatch(actionTask.create({ data }));
    }

    ngOnInit() {
        this.actions$
            .pipe(
                ofType(actionUI.taskColumnForm),
                takeUntilDestroyed(this.destroyRef),
                tap((action) => {
                    const isTarget =
                        this.position() === action.position && this.columnId() === action.columnId;
                    this.visible.set(isTarget);
                    if (isTarget) {
                        this.taskEditForm().reset();
                        this.taskEditFormModel.set({ ...taskCreateModelDefault });
                    }
                }),
            )
            .subscribe();

        this.actions$
            .pipe(
                ofType(actionTask.createSuccess),
                takeUntilDestroyed(this.destroyRef),
                tap(() => {
                    if (!this.submitting()) {
                        return;
                    }
                    this.submitting.set(false);
                    this.taskEditForm().reset();
                    this.taskEditFormModel.set({ ...taskCreateModelDefault });
                }),
            )
            .subscribe();

        this.actions$
            .pipe(
                ofType(actionTask.createFailed),
                takeUntilDestroyed(this.destroyRef),
                tap(() => {
                    if (!this.submitting()) {
                        return;
                    }
                    this.submitting.set(false);
                }),
            )
            .subscribe();
    }

    @HostListener('document:click', ['$event'])
    onDocumentClick(event: MouseEvent) {
        if (this.visible() && !this.elementRef.nativeElement.contains(event.target)) {
            this.visible.set(false);
        }
    }
}
