import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { KanbanApi } from './api.service';

describe('KanbanApi', () => {
    let api: KanbanApi;
    let httpMock: HttpTestingController;

    beforeEach(() => {
        TestBed.configureTestingModule({
            providers: [provideHttpClient(), provideHttpClientTesting(), KanbanApi],
        });
        api = TestBed.inject(KanbanApi);
        httpMock = TestBed.inject(HttpTestingController);
    });

    afterEach(() => {
        httpMock.verify();
    });

    it('maps KanbanMoveColumn to snake_case DTO payload', () => {
        let receivedId: number | undefined;

        api.SetColumns({ boardId: 3, columnId: 4, position: 'a0V' }).subscribe((col) => {
            receivedId = col.id;
        });

        const req = httpMock.expectOne('/api/v1/tasks/move');
        expect(req.request.method).toBe('POST');
        expect(req.request.body).toEqual({
            action: 'move_column',
            data: { board_id: 3, column_id: 4, position: 'a0V' },
        });
        req.flush({
            status: true,
            messages: [],
            errors: [],
            data: {
                id: 4,
                title: 'Todo',
                meta: {},
                board_id: 3,
                position: 'a0V',
                created_at: '2026-01-01T00:00:00Z',
                updated_at: '2026-01-01T00:00:00Z',
            },
        });

        expect(receivedId).toBe(4);
    });

    it('maps KanbanMoveTask to snake_case DTO payload', () => {
        let receivedPosition: string | undefined;

        api.TaskAction('move_task', { boardId: 3, taskId: 5, position: 'a0V' }).subscribe((task) => {
            receivedPosition = task.position;
        });

        const req = httpMock.expectOne('/api/v1/tasks/move');
        expect(req.request.body).toEqual({
            action: 'move_task',
            data: { board_id: 3, task_id: 5, position: 'a0V' },
        });
        req.flush({
            status: true,
            messages: [],
            errors: [],
            data: {
                id: 5,
                title: 'Task',
                body: '',
                completed: false,
                meta: '',
                project_id: 1,
                board_id: 3,
                column_id: 4,
                position: 'a0V',
                owner_id: 1,
                assignees: [],
                created_at: '2026-01-01T00:00:00Z',
            },
        });

        expect(receivedPosition).toBe('a0V');
    });

    it('maps KanbanTransferTask to snake_case DTO payload', () => {
        let receivedColumnId: number | undefined;

        api.TaskAction('change_stage', {
            taskId: 5,
            boardId: 3,
            columnId: 9,
            position: 'a1',
        }).subscribe((task) => {
            receivedColumnId = task.columnId;
        });

        const req = httpMock.expectOne('/api/v1/tasks/move');
        expect(req.request.body).toEqual({
            action: 'change_stage',
            data: { task_id: 5, board_id: 3, column_id: 9, position: 'a1' },
        });
        req.flush({
            status: true,
            messages: [],
            errors: [],
            data: {
                id: 5,
                title: 'Task',
                body: '',
                completed: false,
                meta: '',
                project_id: 1,
                board_id: 3,
                column_id: 9,
                position: 'a1',
                owner_id: 1,
                assignees: [],
                created_at: '2026-01-01T00:00:00Z',
            },
        });

        expect(receivedColumnId).toBe(9);
    });
});
