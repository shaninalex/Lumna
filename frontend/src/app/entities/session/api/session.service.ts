import { inject, Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import type { Observable } from 'rxjs';
import { map } from 'rxjs';
import type { APIResponse } from '@shared/models';
import type { ActiveSession } from '../model/session.model';
import type { ActiveSessionDTO } from './session.dto';
import { toActiveSession, toActiveSessions } from './session.dto';

@Injectable()
export class ActiveSessionService {
    private http = inject(HttpClient);

    list(): Observable<ActiveSession[]> {
        return this.http
            .get<APIResponse<ActiveSessionDTO[]>>(`/api/v1/sessions`, { withCredentials: true })
            .pipe(map((response) => toActiveSessions(response.data)));
    }

    revoke(sessionId: number): Observable<ActiveSession> {
        return this.http
            .post<APIResponse<ActiveSessionDTO>>(
                `/api/v1/sessions/${sessionId}/revoke`,
                null,
                { withCredentials: true },
            )
            .pipe(map((response) => toActiveSession(response.data)));
    }

    revokeOthers(): Observable<{ revoked: number }> {
        return this.http
            .post<APIResponse<{ revoked: number }>>(
                `/api/v1/sessions/revoke-others`,
                null,
                { withCredentials: true },
            )
            .pipe(map((response) => response.data));
    }
}
