import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { ProjectApi } from '../api/project.service';
import { actionProject } from './project.actions';
import { ProjectEffects } from './project.effects';
import type { ProjectModel } from './project.model';

function makeProject(overrides: Partial<ProjectModel> = {}): ProjectModel {
    return {
        id: 1,
        title: 'Lumna',
        workspaceId: 10,
        ownerId: 1,
        meta: '',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        updatedAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('ProjectEffects', () => {
    let actions$: Subject<Action>;
    let effects: ProjectEffects;
    let getProjectsSpy: ReturnType<typeof vi.fn>;
    let createProjectSpy: ReturnType<typeof vi.fn>;
    let patchSpy: ReturnType<typeof vi.fn>;
    let deleteProjectSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        getProjectsSpy = vi.fn();
        createProjectSpy = vi.fn();
        patchSpy = vi.fn();
        deleteProjectSpy = vi.fn();

        TestBed.configureTestingModule({
            providers: [
                ProjectEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: ProjectApi,
                    useValue: {
                        GetProjects: getProjectsSpy,
                        CreateProject: createProjectSpy,
                        Patch: patchSpy,
                        DeleteProject: deleteProjectSpy,
                    },
                },
            ],
        });

        effects = TestBed.inject(ProjectEffects);
    });

    it('switches to latest workspace on getList and recovers from HTTP errors', () => {
        const first = new Subject<ProjectModel[]>();
        const second = new Subject<ProjectModel[]>();
        const emitted: Action[] = [];

        getProjectsSpy
            .mockReturnValueOnce(first.asObservable())
            .mockReturnValueOnce(second.asObservable());

        const sub = effects.get_projects_list$.subscribe((a) => emitted.push(a));

        actions$.next(actionProject.getList({ workspaceId: 1 }));
        actions$.next(actionProject.getList({ workspaceId: 2 }));

        first.next([makeProject({ id: 1, workspaceId: 1 })]);
        first.complete();
        second.next([makeProject({ id: 2, workspaceId: 2 })]);
        second.complete();

        expect(emitted).toEqual([
            actionProject.setList({ projects: [makeProject({ id: 2, workspaceId: 2 })] }),
        ]);

        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'PROJECT_LIST_ERR', message: 'Failed to load projects' }] },
        });
        const project = makeProject({ id: 3, workspaceId: 3 });
        getProjectsSpy
            .mockReturnValueOnce(throwError(() => httpError))
            .mockReturnValueOnce(of([project]));

        actions$.next(actionProject.getList({ workspaceId: 3 }));
        actions$.next(actionProject.getList({ workspaceId: 3 }));

        expect(emitted.slice(1)).toEqual([
            actionProject.getListFailed({
                errors: [{ code: 'PROJECT_LIST_ERR', message: 'Failed to load projects' }],
            }),
            actionProject.setList({ projects: [project] }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches createFailed on error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const created = makeProject({ id: 2, title: 'Next' });
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'PROJECT_CREATE_ERR', message: 'Invalid title' }] },
        });

        createProjectSpy
            .mockReturnValueOnce(throwError(() => httpError))
            .mockReturnValueOnce(of(created));

        const sub = effects.create_project$.subscribe((a) => emitted.push(a));

        actions$.next(actionProject.create({ payload: { title: '', workspaceId: 10 } }));
        actions$.next(actionProject.create({ payload: { title: 'Next', workspaceId: 10 } }));

        expect(emitted).toEqual([
            actionProject.createFailed({
                errors: [{ code: 'PROJECT_CREATE_ERR', message: 'Invalid title' }],
            }),
            actionProject.createSuccessful({ project: created }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches patchFailed on error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const updated = makeProject({ id: 1, title: 'Renamed' });
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'PROJECT_PATCH_ERR', message: 'Update failed' }] },
        });

        patchSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(updated));

        const sub = effects.update_project$.subscribe((a) => emitted.push(a));

        actions$.next(actionProject.patch({ id: 1, data: { title: '', workspaceId: 10 } }));
        actions$.next(actionProject.patch({ id: 1, data: { title: 'Renamed', workspaceId: 10 } }));

        expect(emitted).toEqual([
            actionProject.patchFailed({
                errors: [{ code: 'PROJECT_PATCH_ERR', message: 'Update failed' }],
            }),
            actionProject.patchSuccessful({ data: updated }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches deleteFailed (not patchFailed) on delete error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'PROJECT_DELETE_ERR', message: 'Delete failed' }] },
        });

        deleteProjectSpy
            .mockReturnValueOnce(throwError(() => httpError))
            .mockReturnValueOnce(of(undefined));

        const sub = effects.remove_project$.subscribe((a) => emitted.push(a));

        actions$.next(actionProject.delete({ projectId: 1 }));
        actions$.next(actionProject.delete({ projectId: 2 }));

        expect(emitted).toEqual([
            actionProject.deleteFailed({
                errors: [{ code: 'PROJECT_DELETE_ERR', message: 'Delete failed' }],
            }),
            actionProject.deleteSuccessful({ projectId: 2 }),
        ]);

        sub.unsubscribe();
    });
});
