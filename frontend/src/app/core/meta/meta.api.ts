import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { map } from 'rxjs';
import type { APIResponse } from '@shared/models';
import type { BuildMeta, BuildMetaDto } from './meta.model';

@Injectable({
    providedIn: 'root',
})
export class MetaApi {
    private readonly http = inject(HttpClient);

    get(): Observable<BuildMeta> {
        return this.http.get<APIResponse<BuildMetaDto>>('/api/v1/meta').pipe(
            map((response) => ({
                version: response.data.version,
                commit: response.data.commit,
                buildDate: response.data.build_date,
            })),
        );
    }
}
