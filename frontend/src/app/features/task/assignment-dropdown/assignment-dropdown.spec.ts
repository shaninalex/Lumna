import { TestBed } from '@angular/core/testing';
import { provideStore, Store } from '@ngrx/store';
import { actionMember, Member, memberReducer } from '@entities/member';
import { actionTask, TaskModel } from '@entities/task';
import { actionWorkspace, workspaceReducer } from '@entities/workspace';
import { AssignmentDropdown } from './assignment-dropdown';

function makeMember(overrides: Partial<Member> = {}): Member {
    return {
        id: 1,
        identityId: 10,
        workspaceId: 1,
        email: 'alice@example.com',
        fullName: 'Alice',
        role: 'member',
        dateJoined: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

function makeTask(overrides: Partial<TaskModel> = {}): TaskModel {
    return {
        id: 100,
        title: 'Task',
        body: '',
        completed: false,
        meta: '',
        projectId: 10,
        boardId: 1,
        columnId: 1,
        position: 'a0',
        ownerId: 1,
        assignees: [],
        createdAt: new Date('2026-01-01T00:00:00Z'),
        ...overrides,
    };
}

describe('AssignmentDropdown', () => {
    let store: Store;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [AssignmentDropdown],
            providers: [
                provideStore({
                    member: memberReducer,
                    workspace: workspaceReducer,
                }),
            ],
        }).compileComponents();

        store = TestBed.inject(Store);
    });

    it('only lists members belonging to the current workspace', () => {
        const ws1Alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, fullName: 'Alice' });
        const ws2Bob = makeMember({ id: 2, identityId: 20, workspaceId: 2, fullName: 'Bob' });
        store.dispatch(actionMember.setList({ members: [ws1Alice, ws2Bob] }));

        const fixture = TestBed.createComponent(AssignmentDropdown);
        fixture.componentInstance.task = makeTask();

        expect(fixture.componentInstance.members()).toEqual([]);

        store.dispatch(actionWorkspace.setCurrent({ id: 1 }));
        expect(fixture.componentInstance.members()).toEqual([ws1Alice]);

        store.dispatch(actionWorkspace.setCurrent({ id: 2 }));
        expect(fixture.componentInstance.members()).toEqual([ws2Bob]);
    });

    it('dispatches assignTask for unassigned members and unassignTask for assigned members', () => {
        const dispatchSpy = vi.spyOn(store, 'dispatch');
        const fixture = TestBed.createComponent(AssignmentDropdown);
        fixture.componentInstance.task = makeTask({ id: 5, assignees: [10] });

        fixture.componentInstance.assign(5, 20);
        expect(dispatchSpy).toHaveBeenCalledWith(
            actionTask.assignTask({ action: { taskId: 5, identityId: 20 } }),
        );

        fixture.componentInstance.assign(5, 10);
        expect(dispatchSpy).toHaveBeenCalledWith(
            actionTask.unassignTask({ action: { taskId: 5, identityId: 10 } }),
        );
    });
});
