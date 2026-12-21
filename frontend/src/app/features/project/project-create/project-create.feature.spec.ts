import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Action, provideStore, Store } from '@ngrx/store';
import { Actions } from '@ngrx/effects';
import { Subject } from 'rxjs';
import { AppRoutes } from '@core';
import { actionProject } from '@entities/project';
import { actionWorkspace, workspaceReducer } from '@entities/workspace';
import { ProjectCreateFeature } from './project-create.feature';

describe('ProjectCreateFeature', () => {
    let store: Store;
    let actions$: Subject<Action>;

    beforeEach(async () => {
        actions$ = new Subject<Action>();

        await TestBed.configureTestingModule({
            imports: [ProjectCreateFeature],
            providers: [
                provideRouter([]),
                provideStore({
                    workspace: workspaceReducer,
                }),
                { provide: Actions, useValue: new Actions(actions$) },
                {
                    provide: AppRoutes,
                    useValue: { projectDetail: (id: number) => ['/projects', id] },
                },
            ],
        }).compileComponents();

        store = TestBed.inject(Store);
    });

    it('updates workspaceId reactively via signal update without mutating in place', async () => {
        const fixture = TestBed.createComponent(ProjectCreateFeature);
        await fixture.whenStable();

        const component = fixture.componentInstance;
        const initialModel = component.pFormModel();
        component.pForm.title().value.set('Roadmap');
        await fixture.whenStable();

        store.dispatch(
            actionWorkspace.setList({
                list: [
                    {
                        id: 42,
                        title: 'Main',
                        active: true,
                        ownerEmail: 'alice@example.com',
                        createdAt: new Date('2026-01-01T00:00:00Z'),
                    },
                ],
            }),
        );
        store.dispatch(actionWorkspace.setCurrent({ id: 42 }));
        await fixture.whenStable();

        expect(initialModel.workspaceId).toBe(0);
        expect(component.pFormModel()).toEqual({ title: 'Roadmap', workspaceId: 42 });

        const dispatchSpy = vi.spyOn(store, 'dispatch');
        component.onSubmit(new Event('submit'));
        expect(dispatchSpy).toHaveBeenCalledWith(
            actionProject.create({
                payload: { title: 'Roadmap', workspaceId: 42 },
            }),
        );
    });
});
