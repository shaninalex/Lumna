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

export function fromErrorResponse(resp: unknown): Error[] {
    if (!resp || typeof resp !== 'object') {
        return [
            {
                code: 'NETWORK_ERROR',
                message: typeof resp === 'string' && resp ? resp : 'An unexpected error occurred.',
            },
        ];
    }

    const httpResp = resp as Partial<HttpErrorResponse>;
    const responseData =
        httpResp.error && typeof httpResp.error === 'object'
            ? (httpResp.error as Partial<APIResponse<unknown>>)
            : undefined;

    if (Array.isArray(responseData?.errors) && responseData.errors.length > 0) {
        return responseData.errors;
    }

    return [
        {
            code: httpResp.status ? `HTTP_${httpResp.status}` : 'NETWORK_ERROR',
            message:
                httpResp.status === 0
                    ? 'Unable to reach the server. Please try again.'
                    : httpResp.message || 'An unexpected error occurred.',
        },
    ];
}
