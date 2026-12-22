import { TestBed } from '@angular/core/testing';
import { HttpErrorResponse } from '@angular/common/http';
import { Router } from '@angular/router';
import { Action } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { of, Subject, throwError } from 'rxjs';
import { WorkspaceApi } from '../api';
import { actionWorkspace } from './workspace.actions';
import { WorkspaceEffects } from './workspace.effects';
import type { WorkspaceModel } from './workspace.model';

function makeWorkspace(overrides: Partial<WorkspaceModel> = {}): WorkspaceModel {
    return {
        id: 1,
        title: 'Acme',
        active: true,
        ownerEmail: 'owner@example.com',
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('WorkspaceEffects', () => {
    let actions$: Subject<Action>;
    let effects: WorkspaceEffects;
    let listSpy: ReturnType<typeof vi.fn>;
    let createSpy: ReturnType<typeof vi.fn>;
    let removeSpy: ReturnType<typeof vi.fn>;
    let navigateSpy: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        actions$ = new Subject<Action>();
        listSpy = vi.fn();
        createSpy = vi.fn();
        removeSpy = vi.fn();
        navigateSpy = vi.fn().mockResolvedValue(true);

        TestBed.configureTestingModule({
            providers: [
                WorkspaceEffects,
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: WorkspaceApi,
                    useValue: {
                        List: listSpy,
                        Create: createSpy,
                        remove: removeSpy,
                    },
                },
                {
                    provide: Router,
                    useValue: { navigate: navigateSpy },
                },
            ],
        });

        effects = TestBed.inject(WorkspaceEffects);
    });

    it('dispatches getListFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const workspace = makeWorkspace();
        const httpError = new HttpErrorResponse({
            status: 500,
            error: { errors: [{ code: 'WSP_LIST_ERR', message: 'Failed to load workspaces' }] },
        });

        listSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of([workspace]));

        const sub = effects.workspace_list$.subscribe((a) => emitted.push(a));

        actions$.next(actionWorkspace.getList());
        actions$.next(actionWorkspace.getList());

        expect(emitted).toEqual([
            actionWorkspace.getListFailed({
                errors: [{ code: 'WSP_LIST_ERR', message: 'Failed to load workspaces' }],
            }),
            actionWorkspace.setList({ list: [workspace] }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches createFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const workspace = makeWorkspace({ id: 2, title: 'Beta' });
        const httpError = new HttpErrorResponse({
            status: 400,
            error: { errors: [{ code: 'WSP_CREATE_ERR', message: 'Duplicate title' }] },
        });

        createSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(workspace));

        const sub = effects.workspace_create$.subscribe((a) => emitted.push(a));

        actions$.next(
            actionWorkspace.create({ data: { title: 'Acme', email: 'owner@example.com' } }),
        );
        actions$.next(
            actionWorkspace.create({ data: { title: 'Beta', email: 'owner@example.com' } }),
        );

        expect(emitted).toEqual([
            actionWorkspace.createFailed({
                errors: [{ code: 'WSP_CREATE_ERR', message: 'Duplicate title' }],
            }),
            actionWorkspace.created({ data: workspace }),
        ]);

        sub.unsubscribe();
    });

    it('dispatches removeFailed on HTTP error and keeps working afterwards', () => {
        const emitted: Action[] = [];
        const httpError = new HttpErrorResponse({
            status: 403,
            error: { errors: [{ code: 'WSP_REMOVE_ERR', message: 'Forbidden' }] },
        });

        removeSpy.mockReturnValueOnce(throwError(() => httpError)).mockReturnValueOnce(of(undefined));

        const sub = effects.remove$.subscribe((a) => emitted.push(a));

        actions$.next(actionWorkspace.remove({ id: 1 }));
        actions$.next(actionWorkspace.remove({ id: 2 }));

        expect(emitted).toEqual([
            actionWorkspace.removeFailed({
                errors: [{ code: 'WSP_REMOVE_ERR', message: 'Forbidden' }],
            }),
            actionWorkspace.removeSuccess({ id: 2 }),
        ]);

        sub.unsubscribe();
    });
});
