import type {
    ApiError,
    CalculateRequest,
    CalculateResponse,
    PackSizesResponse,
} from './types';

export class ApiClientError extends Error {
    readonly status: number;

    constructor(message: string, status: number) {
        super(message);
        this.name = 'ApiClientError';
        this.status = status;
    }
}

async function request<T>(
    path: string,
    init?: RequestInit,
): Promise<T> {
    const response = await fetch(path, {
        ...init,
        headers: {
            'Content-Type': 'application/json',
            ...(init?.headers ?? {}),
        },
    });

    if (!response.ok) {
        let message = `request failed with status ${response.status}`;
        try {
            const body = (await response.json()) as ApiError;
            if (body.error) message = body.error;
        } catch {
            // тело не JSON или пустое — оставим дефолтное сообщение
        }
        throw new ApiClientError(message, response.status);
    }

    return (await response.json()) as T;
}

export function getPackSizes(): Promise<PackSizesResponse> {
    return request<PackSizesResponse>('/api/v1/pack-sizes');
}

export function updatePackSizes(sizes: number[]): Promise<PackSizesResponse> {
    return request<PackSizesResponse>('/api/v1/pack-sizes', {
        method: 'PUT',
        body: JSON.stringify({ sizes }),
    });
}

export function calculate(order: number): Promise<CalculateResponse> {
    const body: CalculateRequest = { order };
    return request<CalculateResponse>('/api/v1/calculate', {
        method: 'POST',
        body: JSON.stringify(body),
    });
}