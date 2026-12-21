import { actionMember } from './member.actions';
import { Member } from './member.model';
import { memberAdapter, memberReducer } from './member.store';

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

describe('memberReducer', () => {
    const selectors = memberAdapter.getSelectors();

    it('keeps memberships for the same identity across multiple workspaces', () => {
        const ws1Alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'admin' });
        const ws2Alice = makeMember({ id: 2, identityId: 10, workspaceId: 2, role: 'member' });

        let state = memberReducer(undefined, actionMember.setList({ workspaceId: 1, members: [ws1Alice] }));
        state = memberReducer(state, actionMember.setList({ workspaceId: 2, members: [ws2Alice] }));

        const all = selectors.selectAll(state);
        expect(all).toHaveLength(2);
        expect(all.filter((m) => m.workspaceId === 1)).toEqual([ws1Alice]);
        expect(all.filter((m) => m.workspaceId === 2)).toEqual([ws2Alice]);
    });

    it('replaces only the target workspace members on setList', () => {
        const ws1Alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'member' });
        const ws1Bob = makeMember({ id: 2, identityId: 20, workspaceId: 1, email: 'bob@example.com', fullName: 'Bob' });
        const ws2Alice = makeMember({ id: 3, identityId: 10, workspaceId: 2, role: 'admin' });

        let state = memberReducer(undefined, actionMember.setList({ workspaceId: 1, members: [ws1Alice, ws1Bob] }));
        state = memberReducer(state, actionMember.setList({ workspaceId: 2, members: [ws2Alice] }));

        const ws1AlicePromoted = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'admin' });
        state = memberReducer(state, actionMember.setList({ workspaceId: 1, members: [ws1AlicePromoted] }));

        const all = selectors.selectAll(state);
        expect(all).toHaveLength(2);
        expect(all.filter((m) => m.workspaceId === 1)).toEqual([ws1AlicePromoted]);
        expect(all.filter((m) => m.workspaceId === 2)).toEqual([ws2Alice]);
    });

    it('removes only the specified membership on removeMemberSuccess', () => {
        const ws1Alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'admin' });
        const ws2Alice = makeMember({ id: 2, identityId: 10, workspaceId: 2, role: 'member' });

        let state = memberReducer(undefined, actionMember.setList({ workspaceId: 1, members: [ws1Alice] }));
        state = memberReducer(state, actionMember.setList({ workspaceId: 2, members: [ws2Alice] }));
        state = memberReducer(state, actionMember.removeMemberSuccess({ workspaceId: 2, memberId: 2 }));

        const all = selectors.selectAll(state);
        expect(all).toEqual([ws1Alice]);
    });
});
