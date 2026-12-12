import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { map } from 'rxjs';
import type { UserModel } from '../model/user.model';
import type { APIResponse } from '@shared/models';
import { HttpClient } from '@angular/common/http';
import { toUserModel, UserModelDTO } from './user.dto';

@Injectable()
export class UserApi {
    http = inject(HttpClient);

    me(): Observable<UserModel> {
        return this.http
            .get<APIResponse<UserModelDTO>>(`/api/v1/user/me`, {withCredentials: true})
            .pipe(map((response) => toUserModel(response.data)));
    }

    changePassword(data: { current_password: string; password: string; password_confirm: string }): Observable<void> {
        return this.http
            .post<APIResponse<void>>(`/api/v1/user/change-password`, data, {withCredentials: true})
            .pipe(map((response) => response.data));
    }

    update(data: { email: string, full_name: string }): Observable<UserModel> {
        return this.http
            .patch<APIResponse<UserModelDTO>>(`/api/v1/user`, data, {withCredentials: true})
            .pipe(map((response) => toUserModel(response.data)));
    }

    delete(data?: { current_password?: string }): Observable<null> {
        return this.http
            .post<APIResponse<null>>(`/api/v1/user/delete-account`, data ?? null, {withCredentials: true})
            .pipe(map((response) => response.data));
    }
}
