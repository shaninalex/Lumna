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

    it('replaces the list on setList with updated and current members', () => {
        const alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'member' });
        const bob = makeMember({ id: 2, identityId: 20, workspaceId: 1, email: 'bob@example.com', fullName: 'Bob' });

        let state = memberReducer(undefined, actionMember.setList({ members: [alice, bob] }));
        expect(selectors.selectAll(state)).toEqual([alice, bob]);

        const alicePromoted = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'admin' });
        state = memberReducer(state, actionMember.setList({ members: [alicePromoted] }));

        expect(selectors.selectAll(state)).toEqual([alicePromoted]);
    });

    it('replaces members when switching workspaces', () => {
        const ws1Alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'admin' });
        const ws2Alice = makeMember({ id: 2, identityId: 10, workspaceId: 2, role: 'member' });

        let state = memberReducer(undefined, actionMember.setList({ members: [ws1Alice] }));
        state = memberReducer(state, actionMember.setList({ members: [ws2Alice] }));

        expect(selectors.selectAll(state)).toEqual([ws2Alice]);
    });

    it('removes the specified membership on removeMemberSuccess', () => {
        const alice = makeMember({ id: 1, identityId: 10, workspaceId: 1, role: 'admin' });
        const bob = makeMember({ id: 2, identityId: 20, workspaceId: 1, email: 'bob@example.com', fullName: 'Bob' });

        let state = memberReducer(undefined, actionMember.setList({ members: [alice, bob] }));
        state = memberReducer(state, actionMember.removeMemberSuccess({ workspaceId: 1, memberId: 2 }));

        expect(selectors.selectAll(state)).toEqual([alice]);
    });
});
