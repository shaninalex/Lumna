import type { HttpErrorResponse } from "@angular/common/http";

export interface APIResponse<T> {
    messages: string[];
    status: boolean;
    data: T;
    errors: Error[];
}

export interface Error {
    // detailed message to display in ui
    message: string;

    // additional information:
    // - detailed instructions for user
    // - additional error objects
    // - helpers
    meta?: unknown;

    // code - uppercase underscored error code
    code: string;

    // id of the request in the server log
    request_id?: string;
}

export function fromErrorResponse(resp: HttpErrorResponse): Error[] {
    const responseData: APIResponse<unknown> = resp.error;

    return responseData.errors;
}
