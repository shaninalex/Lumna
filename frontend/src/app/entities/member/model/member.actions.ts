import { createActionGroup, props } from '@ngrx/store';
import { Member } from './member.model';
import type { Error } from '@shared/models';

export const actionMember = createActionGroup({
    source: 'Member',
    events: {
        getList: props<{ workspaceId: number }>(),
        setList: props<{ workspaceId: number; members: Member[] }>(),

        removeMember: props<{ workspaceId: number; memberId: number }>(),
        removeMemberFailed: props<{ errors: Error[] }>(),
        removeMemberSuccess: props<{ workspaceId: number; memberId: number }>(),
    },
});
